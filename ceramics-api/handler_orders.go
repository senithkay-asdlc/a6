package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// listOrders handles GET /orders — authenticated customers only.
func (h *Handler) listOrders(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}

	var count int
	if err := h.db.QueryRow(
		"SELECT COUNT(*) FROM orders WHERE customer_id = $1", userID,
	).Scan(&count); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	rows, err := h.db.Query(`
		SELECT id, customer_id, items, shipping_address, subtotal, tax, shipping, total,
		       status, payment_reference, created_at, updated_at
		FROM orders
		WHERE customer_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	defer rows.Close()

	orders := make([]Order, 0)
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
		orders = append(orders, o)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"count":    count,
		"next":     nil,
		"previous": nil,
		"data":     orders,
	})
}

// getOrder handles GET /orders/{orderId} — authenticated customers only.
// Returns 404 if the order does not belong to the caller.
func (h *Handler) getOrder(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	orderID := chi.URLParam(r, "orderId")
	if _, err := uuid.Parse(orderID); err != nil {
		writeError(w, http.StatusNotFound, "not_found", "Order not found")
		return
	}

	row := h.db.QueryRow(`
		SELECT id, customer_id, items, shipping_address, subtotal, tax, shipping, total,
		       status, payment_reference, created_at, updated_at
		FROM orders
		WHERE id = $1 AND customer_id = $2
	`, orderID, userID)

	o, err := scanOrder(row)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "not_found", "Order not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, o)
}

// scanOrder reads an order row from any sql.Scanner.
func scanOrder(s interface {
	Scan(...interface{}) error
}) (Order, error) {
	var o Order
	var custID sql.NullString
	var payRef sql.NullString
	var itemsJSON, addrJSON []byte
	err := s.Scan(
		&o.ID, &custID, &itemsJSON, &addrJSON,
		&o.Subtotal, &o.Tax, &o.Shipping, &o.Total,
		&o.Status, &payRef,
		&o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		return o, err
	}
	if custID.Valid {
		o.CustomerID = &custID.String
	}
	if payRef.Valid {
		o.PaymentReference = &payRef.String
	}
	json.Unmarshal(itemsJSON, &o.Items) //nolint:errcheck
	if o.Items == nil {
		o.Items = []OrderItem{}
	}
	var addr Address
	if err := json.Unmarshal(addrJSON, &addr); err == nil {
		o.ShippingAddress = &addr
	}
	return o, nil
}
