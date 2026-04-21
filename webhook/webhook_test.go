package webhook_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iamkanishka/checkout-go/webhook"
)

func sig(key, body string) string {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(body))
	return hex.EncodeToString(mac.Sum(nil))
}

func TestVerify_Valid(t *testing.T) {
	key := "my-signing-key"
	body := `{"id":"evt_1","type":"payment_captured"}`
	req := httptest.NewRequest("POST", "/", strings.NewReader(body))
	req.Header.Set("Cko-Signature", sig(key, body))

	got, err := webhook.Verify(req, key)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(got) != body {
		t.Errorf("body mismatch: got %q want %q", got, body)
	}
}

func TestVerify_WrongSignature(t *testing.T) {
	req := httptest.NewRequest("POST", "/", strings.NewReader(`{}`))
	req.Header.Set("Cko-Signature", "deadbeef")
	_, err := webhook.Verify(req, "correct-key")
	if !errors.Is(err, webhook.ErrInvalidSignature) {
		t.Errorf("expected ErrInvalidSignature, got %v", err)
	}
}

func TestVerify_MissingHeader(t *testing.T) {
	req := httptest.NewRequest("POST", "/", strings.NewReader(`{}`))
	_, err := webhook.Verify(req, "key")
	if !errors.Is(err, webhook.ErrInvalidSignature) {
		t.Errorf("expected ErrInvalidSignature, got %v", err)
	}
}

func TestVerify_EmptyBody(t *testing.T) {
	key := "k"
	body := ""
	req := httptest.NewRequest("POST", "/", strings.NewReader(body))
	req.Header.Set("Cko-Signature", sig(key, body))
	got, err := webhook.Verify(req, key)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected empty body, got %q", got)
	}
}
