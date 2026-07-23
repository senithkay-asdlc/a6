package main

import "time"

// Product is a ceramics catalog item.
type Product struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Description   string    `json:"description,omitempty"`
	Price         float64   `json:"price"`
	Category      string    `json:"category"`
	Materials     string    `json:"materials,omitempty"`
	Dimensions    string    `json:"dimensions,omitempty"`
	Images        []string  `json:"images"`
	StockQuantity int       `json:"stockQuantity"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

// ProductInput is the request body for product creation/update.
type ProductInput struct {
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	Price         float64  `json:"price"`
	Category      string   `json:"category"`
	Materials     string   `json:"materials"`
	Dimensions    string   `json:"dimensions"`
	Images        []string `json:"images"`
	StockQuantity int      `json:"stockQuantity"`
}

// CartItem is one line in a shopping cart.
type CartItem struct {
	ID          string  `json:"id"`
	ProductID   string  `json:"productId"`
	ProductName string  `json:"productName"`
	Quantity    int     `json:"quantity"`
	UnitPrice   float64 `json:"unitPrice"`
	Subtotal    float64 `json:"subtotal"`
}

// CartItemInput is the request body for adding an item to a cart.
type CartItemInput struct {
	ProductID string `json:"productId"`
	Quantity  int    `json:"quantity"`
}

// UpdateCartItemInput is the request body for updating a cart item's quantity.
type UpdateCartItemInput struct {
	Quantity int `json:"quantity"`
}

// Cart is a shopping cart with computed totals.
type Cart struct {
	ID               string     `json:"id"`
	Items            []CartItem `json:"items"`
	Subtotal         float64    `json:"subtotal"`
	Tax              float64    `json:"tax"`
	ShippingEstimate float64    `json:"shippingEstimate"`
	Total            float64    `json:"total"`
}

// AddressInput is the request body for saving an address.
type AddressInput struct {
	Line1      string `json:"line1"`
	Line2      string `json:"line2"`
	City       string `json:"city"`
	Region     string `json:"region"`
	PostalCode string `json:"postalCode"`
	Country    string `json:"country"`
	IsDefault  bool   `json:"isDefault"`
}

// Address is a saved delivery address.
type Address struct {
	ID         string `json:"id"`
	Line1      string `json:"line1"`
	Line2      string `json:"line2,omitempty"`
	City       string `json:"city"`
	Region     string `json:"region"`
	PostalCode string `json:"postalCode"`
	Country    string `json:"country"`
	IsDefault  bool   `json:"isDefault"`
}

// CheckoutPayment is the payment section of the checkout request.
type CheckoutPayment struct {
	PaymentMethodToken string `json:"paymentMethodToken"`
}

// CheckoutInput is the full checkout request body.
type CheckoutInput struct {
	ShippingAddress AddressInput    `json:"shippingAddress"`
	ContactEmail    string          `json:"contactEmail"`
	ContactPhone    string          `json:"contactPhone"`
	Payment         CheckoutPayment `json:"payment"`
}

// OrderItem is a snapshot of one line in a placed order.
type OrderItem struct {
	ProductID   string  `json:"productId"`
	ProductName string  `json:"productName"`
	Quantity    int     `json:"quantity"`
	UnitPrice   float64 `json:"unitPrice"`
}

// Order is a placed order record.
type Order struct {
	ID               string     `json:"id"`
	CustomerID       *string    `json:"customerId"`
	Items            []OrderItem `json:"items"`
	ShippingAddress  *Address   `json:"shippingAddress,omitempty"`
	Subtotal         float64    `json:"subtotal"`
	Tax              float64    `json:"tax"`
	Shipping         float64    `json:"shipping"`
	Total            float64    `json:"total"`
	Status           string     `json:"status"`
	PaymentReference *string    `json:"paymentReference,omitempty"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
}

// UpdateOrderStatusInput is the request body for admin status updates.
type UpdateOrderStatusInput struct {
	Status string `json:"status"`
}
