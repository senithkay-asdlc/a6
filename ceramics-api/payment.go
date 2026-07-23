package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// PaymentClient calls the payment provider API to authorize and capture
// payment for an order. The API key and base URL are injected by OpenChoreo
// via the PAYMENT_PROVIDER_API_KEY env var.
type PaymentClient struct {
	apiKey  string
	baseURL string
	client  *http.Client
}

// newPaymentClient constructs a PaymentClient from env vars.
func newPaymentClient() *PaymentClient {
	return &PaymentClient{
		apiKey:  getEnv("PAYMENT_PROVIDER_API_KEY", ""),
		baseURL: getEnv("PAYMENT_PROVIDER_URL", "https://api.payment-provider.example"),
		client:  &http.Client{},
	}
}

// paymentAuthorizeRequest is the request body for payment authorization.
type paymentAuthorizeRequest struct {
	PaymentMethodToken string  `json:"payment_method_token"`
	Amount             int64   `json:"amount"` // amount in minor units (cents)
	Currency           string  `json:"currency"`
	Capture            bool    `json:"capture"` // authorize-and-capture in one call
}

// paymentAuthorizeResponse is the response from the payment provider.
type paymentAuthorizeResponse struct {
	ID     string `json:"id"`
	Status string `json:"status"` // "succeeded" | "failed" | "pending"
	Error  *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// AuthorizePayment authorizes and captures a payment.
// Returns the payment reference ID on success, or an error on failure.
func (c *PaymentClient) AuthorizePayment(token string, amount float64, currency string) (string, error) {
	// Convert amount to minor units (cents)
	minor := int64(amount * 100)

	reqBody := paymentAuthorizeRequest{
		PaymentMethodToken: token,
		Amount:             minor,
		Currency:           currency,
		Capture:            true,
	}
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("marshal payment request: %w", err)
	}

	req, err := http.NewRequest("POST", c.baseURL+"/v1/payments/authorize", bytes.NewReader(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("build payment request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("payment provider request failed: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read payment response: %w", err)
	}

	var payResp paymentAuthorizeResponse
	if err := json.Unmarshal(respBytes, &payResp); err != nil {
		return "", fmt.Errorf("parse payment response (status %d): %w", resp.StatusCode, err)
	}

	if resp.StatusCode >= 400 || payResp.Status == "failed" {
		msg := "payment authorization failed"
		if payResp.Error != nil {
			msg = payResp.Error.Message
		}
		return "", fmt.Errorf("%s", msg)
	}

	return payResp.ID, nil
}
