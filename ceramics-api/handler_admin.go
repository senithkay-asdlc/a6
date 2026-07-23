package main

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// validStatuses is the allowed set for order status transitions.
var validStatuses = map[string]bool{
	"placed":    true,
	"paid":      true,
	"shipped":   true,
	"cancelled": true,
}

// listAllOrders handles GET /admin/orders — admin only.
func (h *Handler) listAllOrders(w http.ResponseWriter, r *http.Request) {
	statusFilter := r.URL.Query().Get("status")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}

	var (
		countQuery string
		dataQuery  string
		args       []interface{}
	)

	if statusFilter != "" {
		countQuery = "SELECT COUNT(*) FROM orders WHERE status = $1"
		dataQuery = `
			SELECT id, customer_id, items, shipping_address, subtotal, tax, shipping, total,
			       status, payment_reference, created_at, updated_at
			FROM orders WHERE status = $1
			ORDER BY created_at DESC LIMIT $2 OFFSET $3`
		args = []interface{}{statusFilter, limit, offset}
	} else {
		countQuery = "SELECT COUNT(*) FROM orders"
		dataQuery = `
			SELECT id, customer_id, items, shipping_address, subtotal, tax, shipping, total,
			       status, payment_reference, created_at, updated_at
			FROM orders
			ORDER BY created_at DESC LIMIT $1 OFFSET $2`
		args = []interface{}{limit, offset}
	}

	var count int
	var countErr error
	if statusFilter != "" {
		countErr = h.db.QueryRow(countQuery, statusFilter).Scan(&count)
	} else {
		countErr = h.db.QueryRow(countQuery).Scan(&count)
	}
	if countErr != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", countErr.Error())
		return
	}

	rows, err := h.db.Query(dataQuery, args...)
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

// updateOrderStatus handles PUT /admin/orders/{orderId}/status — admin only.
func (h *Handler) updateOrderStatus(w http.ResponseWriter, r *http.Request) {
	orderID := chi.URLParam(r, "orderId")
	if _, err := uuid.Parse(orderID); err != nil {
		writeError(w, http.StatusNotFound, "not_found", "Order not found")
		return
	}

	var inp UpdateOrderStatusInput
	if err := decodeJSON(r, &inp); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Invalid JSON body")
		return
	}
	if !validStatuses[inp.Status] {
		writeError(w, http.StatusBadRequest, "validation_error",
			"status must be one of: placed, paid, shipped, cancelled")
		return
	}

	// Update the order and return the new state
	var o Order
	var custID sql.NullString
	var payRef sql.NullString
	var itemsJSON, addrJSON []byte
	err := h.db.QueryRow(`
		UPDATE orders SET status = $1, updated_at = NOW()
		WHERE id = $2
		RETURNING id, customer_id, items, shipping_address, subtotal, tax, shipping, total,
		          status, payment_reference, created_at, updated_at
	`, inp.Status, orderID).Scan(
		&o.ID, &custID, &itemsJSON, &addrJSON,
		&o.Subtotal, &o.Tax, &o.Shipping, &o.Total,
		&o.Status, &payRef,
		&o.CreatedAt, &o.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "not_found", "Order not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if custID.Valid {
		o.CustomerID = &custID.String
	}
	if payRef.Valid {
		o.PaymentReference = &payRef.String
	}
	if err := unmarshalOrderFields(&o, itemsJSON, addrJSON); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	// Record status event (NFR-7 audit trail)
	h.db.Exec( //nolint:errcheck
		"INSERT INTO order_status_events (order_id, status) VALUES ($1, $2)",
		orderID, inp.Status,
	)

	writeJSON(w, http.StatusOK, o)
}

// unmarshalOrderFields decodes the JSONB columns of an order.
func unmarshalOrderFields(o *Order, itemsJSON, addrJSON []byte) error {
	if err := unmarshalJSON(itemsJSON, &o.Items); err != nil {
		return err
	}
	if o.Items == nil {
		o.Items = []OrderItem{}
	}
	var addr Address
	if err := unmarshalJSON(addrJSON, &addr); err == nil {
		o.ShippingAddress = &addr
	}
	return nil
}
