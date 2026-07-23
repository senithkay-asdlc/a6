package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// EmailClient sends transactional emails via the email provider SDK.
// The API key and from address are injected by OpenChoreo via env vars.
type EmailClient struct {
	apiKey      string
	fromAddress string
	baseURL     string
	client      *http.Client
}

// newEmailClient constructs an EmailClient from env vars.
func newEmailClient() *EmailClient {
	return &EmailClient{
		apiKey:      getEnv("EMAIL_PROVIDER_API_KEY", ""),
		fromAddress: getEnv("EMAIL_FROM_ADDRESS", "orders@ceramics-store.example"),
		baseURL:     getEnv("EMAIL_PROVIDER_URL", "https://api.email-provider.example"),
		client:      &http.Client{},
	}
}

// emailSendRequest is the request body for the email provider's send endpoint.
type emailSendRequest struct {
	From    emailAddress   `json:"from"`
	To      []emailAddress `json:"to"`
	Subject string         `json:"subject"`
	HTML    string         `json:"html"`
	Text    string         `json:"text"`
}

type emailAddress struct {
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
}

// SendOrderConfirmation sends an order confirmation email to the customer.
func (c *EmailClient) SendOrderConfirmation(toEmail string, order *Order) error {
	subject := fmt.Sprintf("Order confirmation — #%s", order.ID[:8])
	text := buildConfirmationText(order)
	html := buildConfirmationHTML(order)

	reqBody := emailSendRequest{
		From:    emailAddress{Email: c.fromAddress, Name: "Ceramics Store"},
		To:      []emailAddress{{Email: toEmail}},
		Subject: subject,
		HTML:    html,
		Text:    text,
	}
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("marshal email request: %w", err)
	}

	req, err := http.NewRequest("POST", c.baseURL+"/v1/emails/send", bytes.NewReader(bodyBytes))
	if err != nil {
		return fmt.Errorf("build email request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("email provider request failed: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read email response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return fmt.Errorf("email provider error (status %d): %s", resp.StatusCode, string(respBytes))
	}
	return nil
}

// buildConfirmationText renders a plain-text order confirmation.
func buildConfirmationText(order *Order) string {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "Thank you for your order!\n\n")
	fmt.Fprintf(&buf, "Order #: %s\n", order.ID)
	fmt.Fprintf(&buf, "Status:  %s\n\n", order.Status)
	fmt.Fprintf(&buf, "Items:\n")
	for _, item := range order.Items {
		fmt.Fprintf(&buf, "  - %s x%d @ $%.2f\n", item.ProductName, item.Quantity, item.UnitPrice)
	}
	fmt.Fprintf(&buf, "\nSubtotal: $%.2f\n", order.Subtotal)
	fmt.Fprintf(&buf, "Tax:      $%.2f\n", order.Tax)
	fmt.Fprintf(&buf, "Shipping: $%.2f\n", order.Shipping)
	fmt.Fprintf(&buf, "Total:    $%.2f\n", order.Total)
	return buf.String()
}

// buildConfirmationHTML renders an HTML order confirmation.
func buildConfirmationHTML(order *Order) string {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "<h1>Thank you for your order!</h1>")
	fmt.Fprintf(&buf, "<p>Order #: <strong>%s</strong></p>", order.ID)
	fmt.Fprintf(&buf, "<p>Status: %s</p>", order.Status)
	fmt.Fprintf(&buf, "<table><tr><th>Product</th><th>Qty</th><th>Price</th></tr>")
	for _, item := range order.Items {
		fmt.Fprintf(&buf, "<tr><td>%s</td><td>%d</td><td>$%.2f</td></tr>",
			item.ProductName, item.Quantity, item.UnitPrice)
	}
	fmt.Fprintf(&buf, "</table>")
	fmt.Fprintf(&buf, "<p>Subtotal: $%.2f<br>Tax: $%.2f<br>Shipping: $%.2f<br><strong>Total: $%.2f</strong></p>",
		order.Subtotal, order.Tax, order.Shipping, order.Total)
	return buf.String()
}
