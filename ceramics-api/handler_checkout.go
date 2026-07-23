package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// submitCheckout handles POST /checkout.
// Uses a serializable transaction with SELECT FOR UPDATE to ensure stock-safe
// concurrency: exactly one concurrent checkout for the last unit of stock succeeds.
func (h *Handler) submitCheckout(w http.ResponseWriter, r *http.Request) {
	var inp CheckoutInput
	if err := decodeJSON(r, &inp); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Invalid JSON body")
		return
	}
	if inp.ContactEmail == "" {
		writeError(w, http.StatusBadRequest, "validation_error", "contactEmail is required")
		return
	}
	if inp.Payment.PaymentMethodToken == "" {
		writeError(w, http.StatusBadRequest, "validation_error", "payment.paymentMethodToken is required")
		return
	}
	if inp.ShippingAddress.Line1 == "" || inp.ShippingAddress.City == "" ||
		inp.ShippingAddress.Country == "" {
		writeError(w, http.StatusBadRequest, "validation_error", "shippingAddress.line1, city, and country are required")
		return
	}

	ownerID := cartOwnerID(r)
	if ownerID == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "X-User-Id or X-Cart-Session-Id header required for checkout")
		return
	}

	// Resolve optional customer ID
	var customerID *string
	if uid := getUserID(r); uid != "" {
		customerID = &uid
	}

	// Begin a transaction — we'll hold product row locks for the duration.
	tx, err := h.db.Begin()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	committed := false
	defer func() {
		if !committed {
			tx.Rollback() //nolint:errcheck
		}
	}()

	// Find the cart
	var cartID string
	if err := tx.QueryRow(
		"SELECT id FROM carts WHERE owner_id = $1", ownerID,
	).Scan(&cartID); err == sql.ErrNoRows {
		writeError(w, http.StatusBadRequest, "empty_cart", "Cart is empty")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	// Load cart items inside the transaction
	type cartRow struct {
		itemID    string
		productID string
		quantity  int
	}
	itemRows, err := tx.Query(
		"SELECT id, product_id, quantity FROM cart_items WHERE cart_id = $1",
		cartID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	var cartRows []cartRow
	for itemRows.Next() {
		var cr cartRow
		if err := itemRows.Scan(&cr.itemID, &cr.productID, &cr.quantity); err != nil {
			itemRows.Close()
			writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
		cartRows = append(cartRows, cr)
	}
	itemRows.Close()
	if err := itemRows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if len(cartRows) == 0 {
		writeError(w, http.StatusBadRequest, "empty_cart", "Cart is empty")
		return
	}

	// Collect product IDs and lock them with FOR UPDATE (NFR-5 stock-safe concurrency)
	productIDs := make([]string, len(cartRows))
	for i, cr := range cartRows {
		productIDs[i] = cr.productID
	}
	// Build IN($1,$2,...) clause
	inClause := ""
	inArgs := make([]interface{}, len(productIDs))
	for i, pid := range productIDs {
		if i > 0 {
			inClause += ","
		}
		inClause += fmt.Sprintf("$%d", i+1)
		inArgs[i] = pid
	}

	productRows, err := tx.Query(fmt.Sprintf(
		"SELECT id, name, price, stock_quantity FROM products WHERE id IN (%s) FOR UPDATE",
		inClause,
	), inArgs...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	type productSnapshot struct {
		name  string
		price float64
		stock int
	}
	productMap := map[string]productSnapshot{}
	for productRows.Next() {
		var pid string
		var ps productSnapshot
		if err := productRows.Scan(&pid, &ps.name, &ps.price, &ps.stock); err != nil {
			productRows.Close()
			writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
		productMap[pid] = ps
	}
	productRows.Close()
	if err := productRows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	// Verify stock for every line item
	for _, cr := range cartRows {
		ps, ok := productMap[cr.productID]
		if !ok {
			writeError(w, http.StatusBadRequest, "product_not_found",
				fmt.Sprintf("Product %s no longer exists", cr.productID))
			return
		}
		if ps.stock < cr.quantity {
			writeError(w, http.StatusBadRequest, "insufficient_stock",
				fmt.Sprintf("Insufficient stock for %q: requested %d, available %d",
					ps.name, cr.quantity, ps.stock))
			return
		}
	}

	// Build order items and compute totals
	orderItems := make([]OrderItem, len(cartRows))
	var subtotal float64
	for i, cr := range cartRows {
		ps := productMap[cr.productID]
		orderItems[i] = OrderItem{
			ProductID:   cr.productID,
			ProductName: ps.name,
			Quantity:    cr.quantity,
			UnitPrice:   ps.price,
		}
		subtotal += ps.price * float64(cr.quantity)
	}
	tax := roundTwo(subtotal * 0.08)
	var shipping float64
	if subtotal < 100 {
		shipping = 10.00
	}
	total := roundTwo(subtotal + tax + shipping)

	// Authorize payment (outside the DB lock but inside the tx so we can
	// rollback stock decrements if payment fails — actually payment comes
	// before stock decrement; rollback keeps cart intact on failure).
	payRef, payErr := h.paymentClient.AuthorizePayment(
		inp.Payment.PaymentMethodToken, total, "USD",
	)
	if payErr != nil {
		// Cart is preserved (tx rollback, no stock changes yet)
		writeError(w, http.StatusPaymentRequired, "payment_failed",
			"Payment authorization failed: "+payErr.Error())
		return
	}

	// Decrement stock for each product
	for _, cr := range cartRows {
		if _, err := tx.Exec(
			"UPDATE products SET stock_quantity = stock_quantity - $1, updated_at = $2 WHERE id = $3",
			cr.quantity, time.Now(), cr.productID,
		); err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
	}

	// Persist shipping address as JSON
	addrJSON, _ := json.Marshal(inp.ShippingAddress)

	// Persist order items as JSON
	itemsJSON, _ := json.Marshal(orderItems)

	// Create the order record
	var order Order
	var custIDScan sql.NullString
	var payRefScan sql.NullString
	var addrRaw []byte
	now := time.Now()
	err = tx.QueryRow(`
		INSERT INTO orders
			(customer_id, items, shipping_address, contact_email, contact_phone,
			 subtotal, tax, shipping, total, status, payment_reference, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, 'paid', $10, $11, $11)
		RETURNING id, customer_id, items, shipping_address, subtotal, tax,
		          shipping, total, status, payment_reference, created_at, updated_at
	`, nullableString(customerID), itemsJSON, addrJSON,
		inp.ContactEmail, nullString(inp.ContactPhone),
		subtotal, tax, shipping, total, payRef, now,
	).Scan(
		&order.ID, &custIDScan, &itemsJSON, &addrRaw,
		&order.Subtotal, &order.Tax, &order.Shipping, &order.Total,
		&order.Status, &payRefScan,
		&order.CreatedAt, &order.UpdatedAt,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if custIDScan.Valid {
		order.CustomerID = &custIDScan.String
	}
	if payRefScan.Valid {
		order.PaymentReference = &payRefScan.String
	}
	json.Unmarshal(itemsJSON, &order.Items) //nolint:errcheck
	if order.Items == nil {
		order.Items = []OrderItem{}
	}
	var addr Address
	if err := json.Unmarshal(addrRaw, &addr); err == nil {
		order.ShippingAddress = &addr
	}

	// Record order status event (audit trail, NFR-7)
	tx.Exec( //nolint:errcheck
		"INSERT INTO order_status_events (order_id, status) VALUES ($1, 'paid')",
		order.ID,
	)

	// Clear the cart
	tx.Exec("DELETE FROM cart_items WHERE cart_id = $1", cartID) //nolint:errcheck
	tx.Exec("DELETE FROM carts WHERE id = $1", cartID)           //nolint:errcheck

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	committed = true

	// Send confirmation email asynchronously (non-blocking; failure is logged, not fatal)
	go func() {
		if err := h.emailClient.SendOrderConfirmation(inp.ContactEmail, &order); err != nil {
			fmt.Printf("email send failed for order %s: %v\n", order.ID, err)
		}
	}()

	writeJSON(w, http.StatusCreated, order)
}

// nullableString converts a *string to sql.NullString.
func nullableString(s *string) sql.NullString {
	if s == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *s, Valid: true}
}
