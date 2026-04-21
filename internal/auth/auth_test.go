package auth_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/iamkanishka/checkout-go/internal/auth"
)

func newTS(t *testing.T, srv *httptest.Server) *auth.TokenSource {
	t.Helper()
	return auth.New("ack_test", "secret", srv.URL+"/connect/token", srv.Client(), slog.Default())
}

func TestTokenSource_FetchesToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok_abc", "expires_in": 3600})
	}))
	t.Cleanup(srv.Close)

	tok, err := newTS(t, srv).Token(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tok != "tok_abc" {
		t.Errorf("got %q want tok_abc", tok)
	}
}

func TestTokenSource_CachesToken(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok_cached", "expires_in": 3600})
	}))
	t.Cleanup(srv.Close)

	ts := newTS(t, srv)
	for i := 0; i < 10; i++ {
		if _, err := ts.Token(context.Background()); err != nil {
			t.Fatalf("call %d: %v", i, err)
		}
	}
	if calls != 1 {
		t.Errorf("expected 1 HTTP call (caching), got %d", calls)
	}
}

func TestTokenSource_Invalidate(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok_fresh", "expires_in": 3600})
	}))
	t.Cleanup(srv.Close)

	ts := newTS(t, srv)
	_, _ = ts.Token(context.Background())
	ts.Invalidate()
	_, _ = ts.Token(context.Background())
	if calls != 2 {
		t.Errorf("expected 2 calls after invalidation, got %d", calls)
	}
}

func TestTokenSource_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
	}))
	t.Cleanup(srv.Close)

	_, err := newTS(t, srv).Token(context.Background())
	if err == nil {
		t.Fatal("expected error on 500 response")
	}
}

func TestTokenSource_ContextCancellation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
	}))
	t.Cleanup(srv.Close)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()
	_, err := newTS(t, srv).Token(ctx)
	if err == nil {
		t.Fatal("expected context error")
	}
}
