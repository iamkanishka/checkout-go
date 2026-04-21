package idempotency_test

import (
	"net/http"
	"regexp"
	"testing"

	"github.com/iamkanishka/checkout-go/internal/idempotency"
)

var uuidV4Re = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func TestRequired(t *testing.T) {
	cases := []struct {
		method string
		path   string
		want   bool
	}{
		{http.MethodPost, "/payments", true},
		{http.MethodPost, "/payments/pay_1/captures", true},
		{http.MethodPost, "/payments/pay_1/refunds", true},
		{http.MethodPost, "/payments/pay_1/voids", true},
		{http.MethodPost, "/payments/pay_1/authorizations", true},
		{http.MethodPost, "/payments/pay_1/cancellations", true},
		{http.MethodPost, "/payments/pay_1/reversals", true},
		{http.MethodPost, "/payment-contexts", true},
		{http.MethodPost, "/transfers", true},
		{http.MethodGet, "/payments", false},
		{http.MethodPost, "/customers", false},
		{http.MethodPost, "/tokens", false},
		{http.MethodDelete, "/payments/pay_1", false},
		{http.MethodPatch, "/payments/pay_1", false},
	}
	for _, tc := range cases {
		if got := idempotency.Required(tc.method, tc.path); got != tc.want {
			t.Errorf("Required(%q, %q) = %v want %v", tc.method, tc.path, got, tc.want)
		}
	}
}

func TestNewKey_ValidUUIDv4(t *testing.T) {
	for i := 0; i < 200; i++ {
		key := idempotency.NewKey("")
		if !uuidV4Re.MatchString(key) {
			t.Errorf("iteration %d: invalid UUID: %q", i, key)
		}
	}
}

func TestNewKey_WithPrefix(t *testing.T) {
	key := idempotency.NewKey("myapp")
	if !regexp.MustCompile(`^myapp-[0-9a-f]{8}-[0-9a-f]{4}-4`).MatchString(key) {
		t.Errorf("unexpected key: %q", key)
	}
}

func TestNewKey_Unique(t *testing.T) {
	seen := make(map[string]bool, 1000)
	for i := 0; i < 1000; i++ {
		k := idempotency.NewKey("")
		if seen[k] {
			t.Fatalf("duplicate key at iteration %d: %s", i, k)
		}
		seen[k] = true
	}
}
