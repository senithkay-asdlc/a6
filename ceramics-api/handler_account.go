package main

import (
	"database/sql"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// listAddresses handles GET /account/addresses — authenticated only.
func (h *Handler) listAddresses(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)

	rows, err := h.db.Query(`
		SELECT id, line1, line2, city, region, postal_code, country, is_default
		FROM addresses
		WHERE customer_id = $1
		ORDER BY is_default DESC, id ASC
	`, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	defer rows.Close()

	addresses := make([]Address, 0)
	for rows.Next() {
		a, err := scanAddress(rows)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
		addresses = append(addresses, a)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, addresses)
}

// createAddress handles POST /account/addresses — authenticated only.
func (h *Handler) createAddress(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)

	var inp AddressInput
	if err := decodeJSON(r, &inp); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Invalid JSON body")
		return
	}
	if inp.Line1 == "" || inp.City == "" || inp.Region == "" ||
		inp.PostalCode == "" || inp.Country == "" {
		writeError(w, http.StatusBadRequest, "validation_error",
			"line1, city, region, postalCode, and country are required")
		return
	}

	// If new address is default, clear existing default
	if inp.IsDefault {
		h.db.Exec( //nolint:errcheck
			"UPDATE addresses SET is_default = FALSE WHERE customer_id = $1", userID,
		)
	}

	var a Address
	var line2 sql.NullString
	err := h.db.QueryRow(`
		INSERT INTO addresses (customer_id, line1, line2, city, region, postal_code, country, is_default)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, line1, line2, city, region, postal_code, country, is_default
	`, userID, inp.Line1, nullString(inp.Line2), inp.City, inp.Region,
		inp.PostalCode, inp.Country, inp.IsDefault,
	).Scan(&a.ID, &a.Line1, &line2, &a.City, &a.Region, &a.PostalCode, &a.Country, &a.IsDefault)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	a.Line2 = line2.String
	writeJSON(w, http.StatusCreated, a)
}

// deleteAddress handles DELETE /account/addresses/{addressId} — authenticated only.
// (Not in the OpenAPI spec but included for completeness.)
func (h *Handler) deleteAddress(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	addressID := chi.URLParam(r, "addressId")
	if _, err := uuid.Parse(addressID); err != nil {
		writeError(w, http.StatusNotFound, "not_found", "Address not found")
		return
	}

	res, err := h.db.Exec(
		"DELETE FROM addresses WHERE id = $1 AND customer_id = $2",
		addressID, userID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		writeError(w, http.StatusNotFound, "not_found", "Address not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// scanAddress reads an address row from any sql.Scanner.
func scanAddress(s interface {
	Scan(...interface{}) error
}) (Address, error) {
	var a Address
	var line2 sql.NullString
	err := s.Scan(&a.ID, &a.Line1, &line2, &a.City, &a.Region, &a.PostalCode, &a.Country, &a.IsDefault)
	if err != nil {
		return a, err
	}
	a.Line2 = line2.String
	return a, nil
}
