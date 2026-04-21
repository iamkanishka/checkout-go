// Package option defines per-request options for the checkout-go client.
package option

// RequestOption is a functional option applied to a single API request.
type RequestOption func(*Request)

// Request holds per-request configuration accumulated from applied options.
type Request struct {
	// IdempotencyKey overrides the auto-generated Cko-Idempotency-Key.
	IdempotencyKey string
}

// Apply applies all opts to r in order.
func (r *Request) Apply(opts []RequestOption) {
	for _, o := range opts {
		o(r)
	}
}

// WithIdempotencyKey sets a custom Cko-Idempotency-Key for this request.
//
//	key := "order-" + orderID + "-attempt-1"
//	payment, err := c.Payments().Request(ctx, req, option.WithIdempotencyKey(key))
func WithIdempotencyKey(key string) RequestOption {
	return func(r *Request) { r.IdempotencyKey = key }
}
