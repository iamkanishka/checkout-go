// Package errs defines the error types returned by the checkout-go client.
package errs

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// APIError is returned whenever the Checkout.com API responds with a non-2xx
// HTTP status. It implements the error interface and exposes helpers for
// common status-code checks.
type APIError struct {
	// StatusCode is the HTTP response status code.
	StatusCode int

	// RequestID is the value of the Cko-Request-Id response header.
	// Always include this when raising a support ticket with Checkout.com.
	RequestID string

	// IdempotencyKey is the Cko-Idempotency-Key sent with the request.
	IdempotencyKey string

	// ErrorType is the Checkout.com error_type field, e.g. "request_invalid".
	ErrorType string

	// ErrorCodes lists the individual validation codes, e.g. ["amount_invalid"].
	ErrorCodes []string

	// Message is the human-readable error summary from the response body.
	Message string

	// RawBody is the complete, unmodified response body for debugging.
	RawBody []byte
}

// Error implements the error interface.
func (e *APIError) Error() string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "checkout: HTTP %d", e.StatusCode)
	if e.RequestID != "" {
		fmt.Fprintf(&sb, " [request_id=%s]", e.RequestID)
	}
	if e.Message != "" {
		fmt.Fprintf(&sb, ": %s", e.Message)
	}
	if len(e.ErrorCodes) > 0 {
		fmt.Fprintf(&sb, " (codes: %s)", strings.Join(e.ErrorCodes, ", "))
	}
	return sb.String()
}

// IsNotFound reports whether the error is a 404 Not Found response.
func (e *APIError) IsNotFound() bool { return e.StatusCode == http.StatusNotFound }

// IsRateLimited reports whether the error is a 429 Too Many Requests response.
func (e *APIError) IsRateLimited() bool { return e.StatusCode == http.StatusTooManyRequests }

// IsConflict reports whether the error is a 409 Conflict response.
func (e *APIError) IsConflict() bool { return e.StatusCode == http.StatusConflict }

// IsUnauthorized reports whether the error is a 401 Unauthorized response.
func (e *APIError) IsUnauthorized() bool { return e.StatusCode == http.StatusUnauthorized }

// IsForbidden reports whether the error is a 403 Forbidden response.
func (e *APIError) IsForbidden() bool { return e.StatusCode == http.StatusForbidden }

// IsValidationError reports whether the error is a 422 Unprocessable Entity response.
func (e *APIError) IsValidationError() bool { return e.StatusCode == http.StatusUnprocessableEntity }

// IsServerError reports whether the error is a 5xx server error.
func (e *APIError) IsServerError() bool { return e.StatusCode >= 500 }

type responseBody struct {
	ErrorType  string   `json:"error_type"`
	ErrorCodes []string `json:"error_codes"`
	Message    string   `json:"message"`
}

// Parse constructs an *APIError from raw HTTP response data.
func Parse(status int, requestID, idempKey string, body []byte) *APIError {
	e := &APIError{
		StatusCode:     status,
		RequestID:      requestID,
		IdempotencyKey: idempKey,
		RawBody:        body,
	}
	var rb responseBody
	if json.Unmarshal(body, &rb) == nil {
		e.ErrorType = rb.ErrorType
		e.ErrorCodes = rb.ErrorCodes
		e.Message = rb.Message
	}
	return e
}
