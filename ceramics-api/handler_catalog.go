package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// listProducts handles GET /products — public, no auth required.
func (h *Handler) listProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	category := r.URL.Query().Get("category")
	sortParam := r.URL.Query().Get("sort")

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}

	orderBy := "created_at DESC"
	switch sortParam {
	case "price_asc":
		orderBy = "price ASC"
	case "price_desc":
		orderBy = "price DESC"
	case "newest":
		orderBy = "created_at DESC"
	}

	args := []interface{}{}
	argN := 1
	where := "WHERE 1=1"

	if q != "" {
		where += fmt.Sprintf(" AND (name ILIKE $%d OR description ILIKE $%d)", argN, argN)
		args = append(args, "%"+q+"%")
		argN++
	}
	if category != "" {
		where += fmt.Sprintf(" AND category = $%d", argN)
		args = append(args, category)
		argN++
	}

	var count int
	if err := h.db.QueryRow(
		fmt.Sprintf("SELECT COUNT(*) FROM products %s", where),
		args...,
	).Scan(&count); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	args = append(args, limit, offset)
	rows, err := h.db.Query(fmt.Sprintf(`
		SELECT id, name, description, price, category, materials, dimensions,
		       images, stock_quantity, created_at, updated_at
		FROM products %s
		ORDER BY %s
		LIMIT $%d OFFSET $%d
	`, where, orderBy, argN, argN+1), args...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	defer rows.Close()

	products := make([]Product, 0)
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"count":    count,
		"next":     nil,
		"previous": nil,
		"data":     products,
	})
}

// getProduct handles GET /products/{productId} — public.
func (h *Handler) getProduct(w http.ResponseWriter, r *http.Request) {
	productID := chi.URLParam(r, "productId")
	if _, err := uuid.Parse(productID); err != nil {
		writeError(w, http.StatusNotFound, "not_found", "Product not found")
		return
	}

	row := h.db.QueryRow(`
		SELECT id, name, description, price, category, materials, dimensions,
		       images, stock_quantity, created_at, updated_at
		FROM products WHERE id = $1
	`, productID)

	p, err := scanProduct(row)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "not_found", "Product not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// createProduct handles POST /products — admin only.
func (h *Handler) createProduct(w http.ResponseWriter, r *http.Request) {
	var inp ProductInput
	if err := decodeJSON(r, &inp); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Invalid JSON body")
		return
	}
	if inp.Name == "" || inp.Category == "" || inp.Price <= 0 {
		writeError(w, http.StatusBadRequest, "validation_error", "name, category, and price are required")
		return
	}
	if inp.Images == nil {
		inp.Images = []string{}
	}
	imagesJSON, _ := json.Marshal(inp.Images)

	var p Product
	var descNull, matNull, dimNull sql.NullString
	err := h.db.QueryRow(`
		INSERT INTO products (name, description, price, category, materials, dimensions, images, stock_quantity)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, name, description, price, category, materials, dimensions,
		          images, stock_quantity, created_at, updated_at
	`, inp.Name, nullString(inp.Description), inp.Price, inp.Category,
		nullString(inp.Materials), nullString(inp.Dimensions), imagesJSON, inp.StockQuantity,
	).Scan(
		&p.ID, &p.Name, &descNull, &p.Price, &p.Category,
		&matNull, &dimNull, &imagesJSON,
		&p.StockQuantity, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	p.Description = descNull.String
	p.Materials = matNull.String
	p.Dimensions = dimNull.String
	json.Unmarshal(imagesJSON, &p.Images) //nolint:errcheck
	if p.Images == nil {
		p.Images = []string{}
	}
	writeJSON(w, http.StatusCreated, p)
}

// updateProduct handles PUT /products/{productId} — admin only.
func (h *Handler) updateProduct(w http.ResponseWriter, r *http.Request) {
	productID := chi.URLParam(r, "productId")
	if _, err := uuid.Parse(productID); err != nil {
		writeError(w, http.StatusNotFound, "not_found", "Product not found")
		return
	}

	var inp ProductInput
	if err := decodeJSON(r, &inp); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Invalid JSON body")
		return
	}
	if inp.Name == "" || inp.Category == "" || inp.Price <= 0 {
		writeError(w, http.StatusBadRequest, "validation_error", "name, category, and price are required")
		return
	}
	if inp.Images == nil {
		inp.Images = []string{}
	}
	imagesJSON, _ := json.Marshal(inp.Images)

	var p Product
	var descNull, matNull, dimNull sql.NullString
	var rawImages []byte
	err := h.db.QueryRow(`
		UPDATE products SET
			name = $1, description = $2, price = $3, category = $4,
			materials = $5, dimensions = $6, images = $7,
			stock_quantity = $8, updated_at = $9
		WHERE id = $10
		RETURNING id, name, description, price, category, materials, dimensions,
		          images, stock_quantity, created_at, updated_at
	`, inp.Name, nullString(inp.Description), inp.Price, inp.Category,
		nullString(inp.Materials), nullString(inp.Dimensions), imagesJSON,
		inp.StockQuantity, time.Now(), productID,
	).Scan(
		&p.ID, &p.Name, &descNull, &p.Price, &p.Category,
		&matNull, &dimNull, &rawImages,
		&p.StockQuantity, &p.CreatedAt, &p.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "not_found", "Product not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	p.Description = descNull.String
	p.Materials = matNull.String
	p.Dimensions = dimNull.String
	json.Unmarshal(rawImages, &p.Images) //nolint:errcheck
	if p.Images == nil {
		p.Images = []string{}
	}
	writeJSON(w, http.StatusOK, p)
}

// deleteProduct handles DELETE /products/{productId} — admin only.
func (h *Handler) deleteProduct(w http.ResponseWriter, r *http.Request) {
	productID := chi.URLParam(r, "productId")
	if _, err := uuid.Parse(productID); err != nil {
		writeError(w, http.StatusNotFound, "not_found", "Product not found")
		return
	}

	res, err := h.db.Exec("DELETE FROM products WHERE id = $1", productID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		writeError(w, http.StatusNotFound, "not_found", "Product not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// scanProduct reads a product row from any sql.Scanner (row or rows).
func scanProduct(s interface {
	Scan(...interface{}) error
}) (Product, error) {
	var p Product
	var descNull, matNull, dimNull sql.NullString
	var rawImages []byte
	err := s.Scan(
		&p.ID, &p.Name, &descNull, &p.Price, &p.Category,
		&matNull, &dimNull, &rawImages,
		&p.StockQuantity, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return p, err
	}
	p.Description = descNull.String
	p.Materials = matNull.String
	p.Dimensions = dimNull.String
	json.Unmarshal(rawImages, &p.Images) //nolint:errcheck
	if p.Images == nil {
		p.Images = []string{}
	}
	return p, nil
}

// nullString converts an empty string to a SQL NULL.
func nullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}
