package main

import (
	"database/sql"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// getOrCreateCart returns the cart for the given owner (creating one if needed).
func (h *Handler) getOrCreateCart(ownerID string) (*Cart, error) {
	var cartID string
	err := h.db.QueryRow(
		`INSERT INTO carts (owner_id) VALUES ($1)
		 ON CONFLICT (owner_id) DO UPDATE SET updated_at = NOW()
		 RETURNING id`, ownerID,
	).Scan(&cartID)
	if err != nil {
		return nil, err
	}
	return h.loadCart(cartID)
}

// loadCart loads a cart and its items from the DB, computing totals.
func (h *Handler) loadCart(cartID string) (*Cart, error) {
	rows, err := h.db.Query(`
		SELECT ci.id, ci.product_id, p.name, ci.quantity, ci.unit_price_snapshot
		FROM cart_items ci
		JOIN products p ON p.id = ci.product_id
		WHERE ci.cart_id = $1
	`, cartID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cart := &Cart{
		ID:    cartID,
		Items: make([]CartItem, 0),
	}
	for rows.Next() {
		var item CartItem
		if err := rows.Scan(
			&item.ID, &item.ProductID, &item.ProductName,
			&item.Quantity, &item.UnitPrice,
		); err != nil {
			return nil, err
		}
		item.Subtotal = item.UnitPrice * float64(item.Quantity)
		cart.Items = append(cart.Items, item)
		cart.Subtotal += item.Subtotal
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Compute tax (8%) and flat shipping estimate ($10 flat, free over $100)
	cart.Tax = roundTwo(cart.Subtotal * 0.08)
	if cart.Subtotal >= 100 {
		cart.ShippingEstimate = 0
	} else {
		cart.ShippingEstimate = 10.00
	}
	cart.Total = roundTwo(cart.Subtotal + cart.Tax + cart.ShippingEstimate)
	return cart, nil
}

// getCart handles GET /cart.
func (h *Handler) getCart(w http.ResponseWriter, r *http.Request) {
	ownerID := cartOwnerID(r)
	if ownerID == "" {
		// Return an empty cart for callers with no identity
		writeJSON(w, http.StatusOK, &Cart{Items: make([]CartItem, 0)})
		return
	}
	cart, err := h.getOrCreateCart(ownerID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, cart)
}

// addCartItem handles POST /cart/items.
func (h *Handler) addCartItem(w http.ResponseWriter, r *http.Request) {
	ownerID := cartOwnerID(r)
	if ownerID == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "X-User-Id or X-Cart-Session-Id header required")
		return
	}

	var inp CartItemInput
	if err := decodeJSON(r, &inp); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Invalid JSON body")
		return
	}
	if inp.ProductID == "" || inp.Quantity < 1 {
		writeError(w, http.StatusBadRequest, "validation_error", "productId and quantity >= 1 are required")
		return
	}
	if _, err := uuid.Parse(inp.ProductID); err != nil {
		writeError(w, http.StatusNotFound, "not_found", "Product not found")
		return
	}

	// Validate product exists and has enough stock
	var price float64
	var stock int
	err := h.db.QueryRow(
		"SELECT price, stock_quantity FROM products WHERE id = $1", inp.ProductID,
	).Scan(&price, &stock)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "not_found", "Product not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if stock < inp.Quantity {
		writeError(w, http.StatusBadRequest, "insufficient_stock", "Requested quantity exceeds available stock")
		return
	}

	cart, err := h.getOrCreateCart(ownerID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	// Upsert cart item (add to existing quantity if already present)
	_, err = h.db.Exec(`
		INSERT INTO cart_items (cart_id, product_id, quantity, unit_price_snapshot)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (cart_id, product_id)
		DO UPDATE SET quantity = cart_items.quantity + $3,
		              unit_price_snapshot = $4
	`, cart.ID, inp.ProductID, inp.Quantity, price)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	updated, err := h.loadCart(cart.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

// updateCartItem handles PUT /cart/items/{itemId}.
func (h *Handler) updateCartItem(w http.ResponseWriter, r *http.Request) {
	ownerID := cartOwnerID(r)
	if ownerID == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "X-User-Id or X-Cart-Session-Id header required")
		return
	}

	itemID := chi.URLParam(r, "itemId")
	if _, err := uuid.Parse(itemID); err != nil {
		writeError(w, http.StatusNotFound, "not_found", "Cart item not found")
		return
	}

	var inp UpdateCartItemInput
	if err := decodeJSON(r, &inp); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Invalid JSON body")
		return
	}
	if inp.Quantity < 1 {
		writeError(w, http.StatusBadRequest, "validation_error", "quantity must be >= 1")
		return
	}

	// Look up the item to find its product and cart
	var cartID, productID string
	err := h.db.QueryRow(`
		SELECT ci.cart_id, ci.product_id FROM cart_items ci
		JOIN carts c ON c.id = ci.cart_id
		WHERE ci.id = $1 AND c.owner_id = $2
	`, itemID, ownerID).Scan(&cartID, &productID)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "not_found", "Cart item not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	// Check stock
	var stock int
	if err := h.db.QueryRow("SELECT stock_quantity FROM products WHERE id = $1", productID).Scan(&stock); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if stock < inp.Quantity {
		writeError(w, http.StatusBadRequest, "insufficient_stock", "Requested quantity exceeds available stock")
		return
	}

	if _, err := h.db.Exec("UPDATE cart_items SET quantity = $1 WHERE id = $2", inp.Quantity, itemID); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	h.db.Exec("UPDATE carts SET updated_at = NOW() WHERE id = $1", cartID) //nolint:errcheck

	updated, err := h.loadCart(cartID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

// removeCartItem handles DELETE /cart/items/{itemId}.
func (h *Handler) removeCartItem(w http.ResponseWriter, r *http.Request) {
	ownerID := cartOwnerID(r)
	if ownerID == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "X-User-Id or X-Cart-Session-Id header required")
		return
	}

	itemID := chi.URLParam(r, "itemId")
	if _, err := uuid.Parse(itemID); err != nil {
		writeError(w, http.StatusNotFound, "not_found", "Cart item not found")
		return
	}

	// Find the cart that owns this item and belongs to this owner
	var cartID string
	err := h.db.QueryRow(`
		SELECT ci.cart_id FROM cart_items ci
		JOIN carts c ON c.id = ci.cart_id
		WHERE ci.id = $1 AND c.owner_id = $2
	`, itemID, ownerID).Scan(&cartID)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "not_found", "Cart item not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	if _, err := h.db.Exec("DELETE FROM cart_items WHERE id = $1", itemID); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	h.db.Exec("UPDATE carts SET updated_at = NOW() WHERE id = $1", cartID) //nolint:errcheck

	updated, err := h.loadCart(cartID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

// roundTwo rounds a float to two decimal places.
func roundTwo(v float64) float64 {
	return float64(int(v*100+0.5)) / 100
}
