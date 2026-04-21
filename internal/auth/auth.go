// Package auth provides OAuth 2.0 client-credentials token management.
package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	refreshBuffer = 90 * time.Second
	minExpiry     = 2 * refreshBuffer
)

// TokenSource fetches and caches OAuth 2.0 Bearer tokens.
// It is safe for concurrent use.
type TokenSource struct {
	keyID      string
	keySecret  string
	tokenURL   string
	httpClient *http.Client
	log        *slog.Logger

	mu       sync.Mutex
	cached   *cachedToken
	inflight *inflightFetch
}

type cachedToken struct {
	value     string
	expiresAt time.Time
}

type inflightFetch struct {
	done chan struct{}
	tok  string
	err  error
}

// New creates a TokenSource.
func New(keyID, keySecret, tokenURL string, hc *http.Client, log *slog.Logger) *TokenSource {
	return &TokenSource{
		keyID:      keyID,
		keySecret:  keySecret,
		tokenURL:   tokenURL,
		httpClient: hc,
		log:        log,
	}
}

// Token returns a valid Bearer token, fetching a fresh one if necessary.
// Concurrent callers coalesce onto a single in-flight fetch.
func (ts *TokenSource) Token(ctx context.Context) (string, error) {
	ts.mu.Lock()
	if ts.cached != nil && time.Now().Before(ts.cached.expiresAt) {
		tok := ts.cached.value
		ts.mu.Unlock()
		return tok, nil
	}
	if ts.inflight != nil {
		inf := ts.inflight
		ts.mu.Unlock()
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-inf.done:
			return inf.tok, inf.err
		}
	}
	inf := &inflightFetch{done: make(chan struct{})}
	ts.inflight = inf
	ts.mu.Unlock()

	tok, expiresIn, err := ts.fetchToken(ctx)

	ts.mu.Lock()
	ts.inflight = nil
	if err == nil {
		expiry := time.Duration(expiresIn) * time.Second
		if expiry < minExpiry {
			expiry = minExpiry
		}
		ts.cached = &cachedToken{
			value:     tok,
			expiresAt: time.Now().Add(expiry - refreshBuffer),
		}
	}
	ts.mu.Unlock()

	inf.tok = tok
	inf.err = err
	close(inf.done)
	return tok, err
}

// Invalidate clears the cached token so the next call fetches a fresh one.
func (ts *TokenSource) Invalidate() {
	ts.mu.Lock()
	ts.cached = nil
	ts.mu.Unlock()
}

func (ts *TokenSource) fetchToken(ctx context.Context) (token string, expiresIn int, err error) {
	body := url.Values{"grant_type": {"client_credentials"}}.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ts.tokenURL, strings.NewReader(body))
	if err != nil {
		return "", 0, fmt.Errorf("checkout/auth: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(ts.keyID, ts.keySecret)

	resp, err := ts.httpClient.Do(req)
	if err != nil {
		return "", 0, fmt.Errorf("checkout/auth: fetch token: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err != nil {
		return "", 0, fmt.Errorf("checkout/auth: read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", 0, fmt.Errorf("checkout/auth: server returned HTTP %d: %s", resp.StatusCode, respBody)
	}

	var payload struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.Unmarshal(respBody, &payload); err != nil {
		return "", 0, fmt.Errorf("checkout/auth: decode response: %w", err)
	}
	if payload.AccessToken == "" {
		return "", 0, fmt.Errorf("checkout/auth: empty access_token in response")
	}
	ts.log.Debug("checkout/auth: token fetched", slog.Int("expires_in", payload.ExpiresIn))
	return payload.AccessToken, payload.ExpiresIn, nil
}
