package retry_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/iamkanishka/checkout-go/internal/retry"
)

func TestRetryable(t *testing.T) {
	cases := []struct {
		status int
		want   bool
	}{
		{200, false}, {400, false}, {401, false}, {403, false},
		{404, false}, {409, false}, {422, false},
		{429, true}, {500, true}, {502, true}, {503, true}, {504, true},
	}
	for _, tc := range cases {
		if got := retry.Retryable(tc.status); got != tc.want {
			t.Errorf("Retryable(%d) = %v want %v", tc.status, got, tc.want)
		}
	}
}

func TestRetryable_HTTPConstants(t *testing.T) {
	if !retry.Retryable(http.StatusTooManyRequests) {
		t.Error("429 should be retryable")
	}
	if !retry.Retryable(http.StatusInternalServerError) {
		t.Error("500 should be retryable")
	}
	if retry.Retryable(http.StatusConflict) {
		t.Error("409 should NOT be retryable")
	}
}

func TestDelay_NeverExceedsMax(t *testing.T) {
	cfg := retry.Config{MaxAttempts: 10, BaseDelay: 500 * time.Millisecond, MaxDelay: 5 * time.Second}
	for attempt := 0; attempt < 20; attempt++ {
		for trial := 0; trial < 50; trial++ {
			d := retry.Delay(attempt, cfg)
			if d < 0 {
				t.Errorf("attempt %d: negative delay %v", attempt, d)
			}
			if d > cfg.MaxDelay {
				t.Errorf("attempt %d: delay %v exceeds MaxDelay %v", attempt, d, cfg.MaxDelay)
			}
		}
	}
}

func TestDelay_JitterVariance(t *testing.T) {
	cfg := retry.Default()
	seen := make(map[time.Duration]bool, 100)
	for i := 0; i < 100; i++ {
		seen[retry.Delay(3, cfg)] = true
	}
	if len(seen) < 2 {
		t.Error("expected jitter to produce varied delays across 100 calls")
	}
}

func TestDefault_SensibleValues(t *testing.T) {
	cfg := retry.Default()
	if cfg.MaxAttempts != 4 {
		t.Errorf("MaxAttempts = %d want 4", cfg.MaxAttempts)
	}
	if cfg.BaseDelay != 500*time.Millisecond {
		t.Errorf("BaseDelay = %v want 500ms", cfg.BaseDelay)
	}
	if cfg.MaxDelay != 30*time.Second {
		t.Errorf("MaxDelay = %v want 30s", cfg.MaxDelay)
	}
}
