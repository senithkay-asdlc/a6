package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
)

func main() {
	db, err := initDB()
	if err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}
	defer db.Close()

	paymentClient := newPaymentClient()
	emailClient := newEmailClient()

	h := &Handler{
		db:            db,
		paymentClient: paymentClient,
		emailClient:   emailClient,
	}

	r := chi.NewRouter()
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.RequestID)

	// Liveness probe (go skill)
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"}) //nolint:errcheck
	})

	// Catalog — public (no auth required)
	r.Get("/products", h.listProducts)
	r.Get("/products/{productId}", h.getProduct)

	// Catalog admin — admin role required
	r.Post("/products", h.requireAdmin(h.createProduct))
	r.Put("/products/{productId}", h.requireAdmin(h.updateProduct))
	r.Delete("/products/{productId}", h.requireAdmin(h.deleteProduct))

	// Cart — supports anonymous (X-Cart-Session-Id) and authenticated
	r.Get("/cart", h.getCart)
	r.Post("/cart/items", h.addCartItem)
	r.Put("/cart/items/{itemId}", h.updateCartItem)
	r.Delete("/cart/items/{itemId}", h.removeCartItem)

	// Checkout — anonymous or authenticated
	r.Post("/checkout", h.submitCheckout)

	// Orders — authenticated only
	r.Get("/orders", h.requireAuth(h.listOrders))
	r.Get("/orders/{orderId}", h.requireAuth(h.getOrder))

	// Account — authenticated only
	r.Get("/account/addresses", h.requireAuth(h.listAddresses))
	r.Post("/account/addresses", h.requireAuth(h.createAddress))

	// Admin orders — admin role required
	r.Get("/admin/orders", h.requireAdmin(h.listAllOrders))
	r.Put("/admin/orders/{orderId}/status", h.requireAdmin(h.updateOrderStatus))

	port := getEnv("PORT", "8080")
	log.Printf("ceramics-api listening on :%s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

// Handler holds shared service dependencies.
type Handler struct {
	db            *DB
	paymentClient *PaymentClient
	emailClient   *EmailClient
}

// getEnv returns the env var value or a default.
func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// getUserID extracts the gateway-injected caller identity.
func getUserID(r *http.Request) string {
	return strings.TrimSpace(r.Header.Get("X-User-Id"))
}

// getUserGroups splits the gateway-injected X-User-Groups header.
func getUserGroups(r *http.Request) []string {
	raw := r.Header.Get("X-User-Groups")
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// isAdmin checks whether the caller holds the administrator group.
func isAdmin(r *http.Request) bool {
	for _, g := range getUserGroups(r) {
		if strings.EqualFold(g, "administrator") {
			return true
		}
	}
	return false
}

// cartOwnerID returns "user:<id>" for authenticated callers or "session:<id>"
// for anonymous shoppers (X-Cart-Session-Id header).
func cartOwnerID(r *http.Request) string {
	if uid := getUserID(r); uid != "" {
		return "user:" + uid
	}
	sess := strings.TrimSpace(r.Header.Get("X-Cart-Session-Id"))
	if sess != "" {
		return "session:" + sess
	}
	return ""
}

// requireAuth wraps a handler to reject unauthenticated callers with 401.
func (h *Handler) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if getUserID(r) == "" {
			writeError(w, http.StatusUnauthorized, "unauthorized", "Authentication required")
			return
		}
		next(w, r)
	}
}

// requireAdmin wraps a handler to reject unauthenticated callers (401) and
// non-administrators (403), per api-management spec.
func (h *Handler) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if getUserID(r) == "" {
			writeError(w, http.StatusUnauthorized, "unauthorized", "Authentication required")
			return
		}
		if !isAdmin(r) {
			writeError(w, http.StatusForbidden, "forbidden", "Administrator role required")
			return
		}
		next(w, r)
	}
}

// writeError writes a JSON error response matching the OpenAPI Error schema.
func writeError(w http.ResponseWriter, status int, msg, desc string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]interface{}{ //nolint:errcheck
		"code":        status,
		"message":     msg,
		"description": desc,
	})
}

// writeJSON writes any value as a JSON response.
func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v) //nolint:errcheck
}

// decodeJSON decodes the request body as JSON into v.
func decodeJSON(r *http.Request, v interface{}) error {
	return json.NewDecoder(r.Body).Decode(v)
}
