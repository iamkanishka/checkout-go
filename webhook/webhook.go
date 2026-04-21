// Package webhook provides HMAC-SHA256 signature verification for
// inbound Checkout.com webhook notifications.
package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
)

// ErrInvalidSignature is returned by [Verify] when the signature does not match.
var ErrInvalidSignature = errors.New("checkout/webhook: invalid signature")

// Event is the top-level structure of a Checkout.com webhook notification.
type Event struct {
	ID        string         `json:"id"`
	Type      string         `json:"type"`
	CreatedOn string         `json:"created_on"`
	Data      map[string]any `json:"data"`
}

// Verify verifies the HMAC-SHA256 signature of an inbound webhook.
//
// The signing key is the one you configure on the Workflows webhook action
// in the Checkout.com Dashboard.
//
// On success the raw body bytes are returned for further parsing.
// On failure [ErrInvalidSignature] is returned.
// Comparison is constant-time to prevent timing attacks.
//
//	body, err := webhook.Verify(r, os.Getenv("CKO_WEBHOOK_KEY"))
//	if errors.Is(err, webhook.ErrInvalidSignature) {
//	    http.Error(w, "forbidden", http.StatusForbidden)
//	    return
//	}
func Verify(r *http.Request, signingKey string) ([]byte, error) {
	sig := r.Header.Get("Cko-Signature")
	if sig == "" {
		return nil, ErrInvalidSignature
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 10<<20))
	if err != nil {
		return nil, err
	}
	mac := hmac.New(sha256.New, []byte(signingKey))
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(sig), []byte(expected)) {
		return nil, ErrInvalidSignature
	}
	return body, nil
}
