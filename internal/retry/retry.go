// Package retry implements full-jitter exponential backoff.
package retry

import (
	"math"
	mrand "math/rand/v2"
	"net/http"
	"time"
)

// Config controls retry behaviour.
type Config struct {
	// MaxAttempts is the total number of tries (first + retries). Default: 4.
	MaxAttempts int
	// BaseDelay is the backoff window base. Default: 500ms.
	BaseDelay time.Duration
	// MaxDelay caps the computed delay. Default: 30s.
	MaxDelay time.Duration
}

// Default returns a production-ready RetryConfig.
func Default() Config {
	return Config{MaxAttempts: 4, BaseDelay: 500 * time.Millisecond, MaxDelay: 30 * time.Second}
}

// Retryable returns true for HTTP statuses that warrant an automatic retry.
// 409 Conflict is intentionally excluded — the caller must decide.
func Retryable(status int) bool {
	return status == http.StatusTooManyRequests || status >= 500
}

// Delay computes a full-jitter exponential delay for attempt (0-indexed):
//
//	delay = rand(0, min(base × 2^attempt, maxDelay))
//
// math/rand is intentional: retry jitter does not require cryptographic
// randomness, and math/rand/v2 is faster and automatically seeded.
func Delay(attempt int, cfg Config) time.Duration {
	window := math.Min(
		float64(cfg.BaseDelay)*math.Pow(2, float64(attempt)),
		float64(cfg.MaxDelay),
	)
	return time.Duration(mrand.Float64() * window) //nolint:gosec // G404: jitter does not require crypto/rand
}
