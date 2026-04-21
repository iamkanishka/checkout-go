package option_test

import (
	"testing"

	"github.com/iamkanishka/checkout-go/option"
)

func TestWithIdempotencyKey_SetsKey(t *testing.T) {
	r := &option.Request{}
	r.Apply([]option.RequestOption{option.WithIdempotencyKey("order-42")})
	if r.IdempotencyKey != "order-42" {
		t.Errorf("got %q want order-42", r.IdempotencyKey)
	}
}

func TestApply_LastWriteWins(t *testing.T) {
	r := &option.Request{}
	r.Apply([]option.RequestOption{
		option.WithIdempotencyKey("first"),
		option.WithIdempotencyKey("second"),
	})
	if r.IdempotencyKey != "second" {
		t.Errorf("got %q want second", r.IdempotencyKey)
	}
}

func TestApply_NilOpts_IsNoop(t *testing.T) {
	r := &option.Request{}
	r.Apply(nil)
	if r.IdempotencyKey != "" {
		t.Errorf("expected empty key, got %q", r.IdempotencyKey)
	}
}
