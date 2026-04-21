package checkout_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	checkout "github.com/iamkanishka/checkout-go"
	"github.com/iamkanishka/checkout-go/errs"
	issuingpkg "github.com/iamkanishka/checkout-go/issuing"
	"github.com/iamkanishka/checkout-go/option"
	"github.com/iamkanishka/checkout-go/payments"
	"github.com/iamkanishka/checkout-go/vault"
)

// ─── Test helpers ─────────────────────────────────────────────────────────────

// proxyTransport rewrites every request's Host to a test server.
type proxyTransport struct {
	base  string
	inner http.RoundTripper
}

func (t *proxyTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.URL.Scheme = "http"
	clone.URL.Host = strings.TrimPrefix(t.base, "http://")
	return t.inner.RoundTrip(clone)
}

// newClient returns a Client wired to srv.
func newClient(t *testing.T, srv *httptest.Server, rc ...checkout.RetryConfig) *checkout.Client {
	t.Helper()
	cfg := checkout.RetryConfig{MaxAttempts: 1}
	if len(rc) > 0 {
		cfg = rc[0]
	}
	return checkout.New(checkout.Config{
		Prefix:     "testpfx1",
		SecretKey:  "sk_sbox_test",
		HTTPClient: &http.Client{Transport: &proxyTransport{base: srv.URL, inner: http.DefaultTransport}},
		Retry:      cfg,
	})
}

// serve returns a handler that writes status + JSON body.
func serve(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}
}

// mux creates an http.ServeMux from path → handler pairs.
func mux(routes map[string]http.HandlerFunc) *http.ServeMux {
	m := http.NewServeMux()
	for path, h := range routes {
		m.HandleFunc(path, h)
	}
	return m
}

// ─── Config / New ─────────────────────────────────────────────────────────────

func TestNew_PanicOnEmptyPrefix(t *testing.T) {
	t.Parallel()
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic for empty Prefix")
		}
	}()
	checkout.New(checkout.Config{SecretKey: "sk_test"})
}

func TestNew_ReturnsNonNil(t *testing.T) {
	t.Parallel()
	if c := checkout.New(checkout.Config{Prefix: "abcd1234", SecretKey: "sk_test"}); c == nil {
		t.Fatal("got nil client")
	}
}

// ─── errs.APIError ─────────────────────────────────────────────────────────────

func TestAPIError_Predicates(t *testing.T) {
	t.Parallel()
	type tc struct {
		status                                                            int
		notFound, rateLim, conflict, unauth, forbidden, valErr, serverErr bool
	}
	cases := []tc{
		{200, false, false, false, false, false, false, false},
		{401, false, false, false, true, false, false, false},
		{403, false, false, false, false, true, false, false},
		{404, true, false, false, false, false, false, false},
		{409, false, false, true, false, false, false, false},
		{422, false, false, false, false, false, true, false},
		{429, false, true, false, false, false, false, false},
		{500, false, false, false, false, false, false, true},
		{503, false, false, false, false, false, false, true},
	}
	for _, tc := range cases {
		e := &errs.APIError{StatusCode: tc.status}
		if e.IsNotFound() != tc.notFound {
			t.Errorf("status %d IsNotFound: got %v want %v", tc.status, e.IsNotFound(), tc.notFound)
		}
		if e.IsRateLimited() != tc.rateLim {
			t.Errorf("status %d IsRateLimited: got %v want %v", tc.status, e.IsRateLimited(), tc.rateLim)
		}
		if e.IsConflict() != tc.conflict {
			t.Errorf("status %d IsConflict: got %v want %v", tc.status, e.IsConflict(), tc.conflict)
		}
		if e.IsUnauthorized() != tc.unauth {
			t.Errorf("status %d IsUnauthorized: got %v want %v", tc.status, e.IsUnauthorized(), tc.unauth)
		}
		if e.IsForbidden() != tc.forbidden {
			t.Errorf("status %d IsForbidden: got %v want %v", tc.status, e.IsForbidden(), tc.forbidden)
		}
		if e.IsValidationError() != tc.valErr {
			t.Errorf("status %d IsValidationError: got %v want %v", tc.status, e.IsValidationError(), tc.valErr)
		}
		if e.IsServerError() != tc.serverErr {
			t.Errorf("status %d IsServerError: got %v want %v", tc.status, e.IsServerError(), tc.serverErr)
		}
	}
}

func TestAPIError_ErrorString(t *testing.T) {
	t.Parallel()
	e := &errs.APIError{
		StatusCode: 422, RequestID: "req_abc",
		Message: "Validation failed", ErrorCodes: []string{"amount_invalid"},
	}
	s := e.Error()
	for _, want := range []string{"422", "req_abc", "Validation failed", "amount_invalid"} {
		if !strings.Contains(s, want) {
			t.Errorf("error string %q missing %q", s, want)
		}
	}
}

func TestAPIError_ErrorsAs(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(serve(422,
		`{"error_type":"request_invalid","error_codes":["amount_invalid"],"message":"bad"}`))
	t.Cleanup(srv.Close)

	_, err := newClient(t, srv).Payments().Request(context.Background(), payments.Request{Currency: "GBP"})
	var apiErr *errs.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 422 {
		t.Fatalf("expected *errs.APIError{422}, got %v", err)
	}
	if len(apiErr.ErrorCodes) == 0 || apiErr.ErrorCodes[0] != "amount_invalid" {
		t.Errorf("unexpected codes: %v", apiErr.ErrorCodes)
	}
}

// ─── Payments ─────────────────────────────────────────────────────────────────

func TestPayments_Request_Success(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(serve(201,
		`{"id":"pay_abc","status":"Authorized","amount":10000,"currency":"GBP"}`))
	t.Cleanup(srv.Close)

	resp, err := newClient(t, srv).Payments().Request(context.Background(), payments.Request{
		Amount: 10000, Currency: "GBP",
		Source: map[string]any{"type": "token", "token": "tok_test"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.ID != "pay_abc" || resp.Status != "Authorized" {
		t.Errorf("unexpected response: %+v", resp)
	}
}

func TestPayments_Request_AuthHeader(t *testing.T) {
	t.Parallel()
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		serve(201, `{"id":"pay_1"}`)(w, r)
	}))
	t.Cleanup(srv.Close)

	_, _ = newClient(t, srv).Payments().Request(context.Background(), payments.Request{Amount: 100, Currency: "USD"})
	if gotAuth != "Bearer sk_sbox_test" {
		t.Errorf("got auth %q want Bearer sk_sbox_test", gotAuth)
	}
}

func TestPayments_Request_AutoIdempotencyKey(t *testing.T) {
	t.Parallel()
	var gotKey string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("Cko-Idempotency-Key")
		serve(201, `{"id":"pay_1","status":"Authorized"}`)(w, r)
	}))
	t.Cleanup(srv.Close)

	_, _ = newClient(t, srv).Payments().Request(context.Background(), payments.Request{Amount: 100, Currency: "USD"})
	if gotKey == "" {
		t.Error("expected Cko-Idempotency-Key to be auto-injected")
	}
	if len(gotKey) != 36 {
		t.Errorf("expected 36-char UUID, got %q (len=%d)", gotKey, len(gotKey))
	}
}

func TestPayments_Request_CustomIdempotencyKey(t *testing.T) {
	t.Parallel()
	var gotKey string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("Cko-Idempotency-Key")
		serve(201, `{"id":"pay_1"}`)(w, r)
	}))
	t.Cleanup(srv.Close)

	_, _ = newClient(t, srv).Payments().Request(context.Background(),
		payments.Request{Amount: 100, Currency: "USD"},
		option.WithIdempotencyKey("my-key"),
	)
	if gotKey != "my-key" {
		t.Errorf("got key %q want my-key", gotKey)
	}
}

func TestPayments_Request_JSONBody(t *testing.T) {
	t.Parallel()
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&body)
		serve(201, `{"id":"pay_1"}`)(w, r)
	}))
	t.Cleanup(srv.Close)

	_, _ = newClient(t, srv).Payments().Request(context.Background(),
		payments.Request{Amount: 10000, Currency: "EUR"})
	if body["currency"] != "EUR" {
		t.Errorf("body currency %v want EUR", body["currency"])
	}
}

func TestPayments_Get(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(mux(map[string]http.HandlerFunc{
		"/payments/pay_xyz": serve(200, `{"id":"pay_xyz","status":"Captured"}`),
	}))
	t.Cleanup(srv.Close)

	resp, err := newClient(t, srv).Payments().Get(context.Background(), "pay_xyz")
	if err != nil || resp.Status != "Captured" {
		t.Errorf("unexpected: err=%v status=%s", err, resp.Status)
	}
}

func TestPayments_Get_NotFound(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(mux(map[string]http.HandlerFunc{
		"/payments/pay_miss": serve(404, `{"message":"Not found"}`),
	}))
	t.Cleanup(srv.Close)

	_, err := newClient(t, srv).Payments().Get(context.Background(), "pay_miss")
	var apiErr *errs.APIError
	if !errors.As(err, &apiErr) || !apiErr.IsNotFound() {
		t.Errorf("expected 404 APIError, got %v", err)
	}
}

func TestPayments_GetActions(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(mux(map[string]http.HandlerFunc{
		"/payments/pay_1/actions": serve(200, `[{"id":"act_1","type":"Authorization"}]`),
	}))
	t.Cleanup(srv.Close)

	actions, err := newClient(t, srv).Payments().GetActions(context.Background(), "pay_1")
	if err != nil || len(actions) != 1 || actions[0].ID != "act_1" {
		t.Errorf("unexpected: err=%v actions=%v", err, actions)
	}
}

func TestPayments_Capture(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(mux(map[string]http.HandlerFunc{
		"/payments/pay_1/captures": serve(202, `{"action_id":"act_cap_1"}`),
	}))
	t.Cleanup(srv.Close)

	resp, err := newClient(t, srv).Payments().Capture(context.Background(), "pay_1", payments.CaptureRequest{})
	if err != nil || resp.ActionID != "act_cap_1" {
		t.Errorf("unexpected: err=%v id=%s", err, resp.ActionID)
	}
}

func TestPayments_Refund(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(mux(map[string]http.HandlerFunc{
		"/payments/pay_1/refunds": serve(202, `{"action_id":"act_ref_1"}`),
	}))
	t.Cleanup(srv.Close)

	resp, err := newClient(t, srv).Payments().Refund(context.Background(), "pay_1", payments.RefundRequest{Amount: 5000})
	if err != nil || resp.ActionID != "act_ref_1" {
		t.Errorf("unexpected: err=%v id=%s", err, resp.ActionID)
	}
}

func TestPayments_Void(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(mux(map[string]http.HandlerFunc{
		"/payments/pay_1/voids": serve(202, `{"action_id":"act_void_1"}`),
	}))
	t.Cleanup(srv.Close)

	resp, err := newClient(t, srv).Payments().Void(context.Background(), "pay_1", payments.VoidRequest{})
	if err != nil || resp.ActionID != "act_void_1" {
		t.Errorf("unexpected: err=%v id=%s", err, resp.ActionID)
	}
}

func TestPayments_Reverse(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(mux(map[string]http.HandlerFunc{
		"/payments/pay_1/reversals": serve(202, `{"action_id":"act_rev_1"}`),
	}))
	t.Cleanup(srv.Close)

	resp, err := newClient(t, srv).Payments().Reverse(context.Background(), "pay_1", payments.ReverseRequest{})
	if err != nil || resp.ActionID != "act_rev_1" {
		t.Errorf("unexpected: err=%v id=%s", err, resp.ActionID)
	}
}

func TestPayments_CancelRetry(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(mux(map[string]http.HandlerFunc{
		"/payments/pay_1/cancellations": serve(202, `{"action_id":"act_can_1"}`),
	}))
	t.Cleanup(srv.Close)

	resp, err := newClient(t, srv).Payments().CancelRetry(context.Background(), "pay_1")
	if err != nil || resp.ActionID != "act_can_1" {
		t.Errorf("unexpected: err=%v id=%s", err, resp.ActionID)
	}
}

func TestPayments_IncrementAuthorization(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(mux(map[string]http.HandlerFunc{
		"/payments/pay_1/authorizations": serve(202, `{"action_id":"act_inc_1"}`),
	}))
	t.Cleanup(srv.Close)

	resp, err := newClient(t, srv).Payments().IncrementAuthorization(context.Background(), "pay_1",
		payments.IncrementAuthRequest{Amount: 5000})
	if err != nil || resp.ActionID != "act_inc_1" {
		t.Errorf("unexpected: err=%v id=%s", err, resp.ActionID)
	}
}

func TestPayments_Search(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(mux(map[string]http.HandlerFunc{
		"/payments/search": serve(200, `{"total_count":5,"data":[]}`),
	}))
	t.Cleanup(srv.Close)

	resp, err := newClient(t, srv).Payments().Search(context.Background(), payments.SearchRequest{Reference: "ORD-1"})
	if err != nil || resp.TotalCount != 5 {
		t.Errorf("unexpected: err=%v count=%d", err, resp.TotalCount)
	}
}

// ─── Transfers — idempotency auto-injection ───────────────────────────────────

func TestTransfers_Create_IdempotencyKey(t *testing.T) {
	t.Parallel()
	var gotKey string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("Cko-Idempotency-Key")
		serve(202, `{"id":"xfer_1","status":"pending"}`)(w, r)
	}))
	t.Cleanup(srv.Close)

	_, err := newClient(t, srv).Transfers().Create(context.Background(), vault.TransferRequest{
		TransferType: "commission", Amount: 1000, Currency: "GBP",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotKey == "" {
		t.Error("expected idempotency key on /transfers")
	}
}

func TestTransfers_Get(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(mux(map[string]http.HandlerFunc{
		"/transfers/xfer_1": serve(200, `{"id":"xfer_1","status":"completed"}`),
	}))
	t.Cleanup(srv.Close)

	resp, err := newClient(t, srv).Transfers().Get(context.Background(), "xfer_1")
	if err != nil || resp.ID != "xfer_1" {
		t.Errorf("unexpected: err=%v id=%s", err, resp.ID)
	}
}

// ─── Forex ───────────────────────────────────────────────────────────────────

func TestForex_GetRates(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(mux(map[string]http.HandlerFunc{
		"/forex/rates": serve(200,
			`{"product":"card_payouts","source":"visa","rates":[{"currency_pair":"GBPUSD","exchange_rate":1.27}]}`),
	}))
	t.Cleanup(srv.Close)

	resp, err := newClient(t, srv).Forex().GetRates(context.Background(), vault.GetFXRatesParams{
		Product: "card_payouts", Source: "visa", CurrencyPairs: "GBPUSD",
	})
	if err != nil || len(resp.Rates) != 1 || resp.Rates[0].CurrencyPair != "GBPUSD" {
		t.Errorf("unexpected: err=%v rates=%v", err, resp.Rates)
	}
}

// ─── Balances ─────────────────────────────────────────────────────────────────

func TestBalances_Get(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(mux(map[string]http.HandlerFunc{
		"/balances/ent_1": serve(200, `{"data":[{"currency":"GBP","holding":100000,"payable":50000}]}`),
	}))
	t.Cleanup(srv.Close)

	resp, err := newClient(t, srv).Balances().Get(context.Background(), "ent_1")
	if err != nil || len(resp.Data) != 1 || resp.Data[0].Currency != "GBP" {
		t.Errorf("unexpected: err=%v data=%v", err, resp.Data)
	}
}

// ─── Retry ───────────────────────────────────────────────────────────────────

func TestRetry_Retries429(t *testing.T) {
	t.Parallel()
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls < 3 {
			w.WriteHeader(429)
			return
		}
		serve(201, `{"id":"pay_1","status":"Authorized"}`)(w, r)
	}))
	t.Cleanup(srv.Close)

	rc := checkout.RetryConfig{MaxAttempts: 4, BaseDelay: 1 * time.Millisecond, MaxDelay: 5 * time.Millisecond}
	resp, err := newClient(t, srv, rc).Payments().Request(context.Background(), payments.Request{Amount: 100, Currency: "USD"})
	if err != nil {
		t.Fatalf("expected success: %v", err)
	}
	if resp.ID != "pay_1" || calls != 3 {
		t.Errorf("unexpected: id=%s calls=%d", resp.ID, calls)
	}
}

func TestRetry_Retries5xx(t *testing.T) {
	t.Parallel()
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.WriteHeader(503)
			return
		}
		serve(201, `{"id":"pay_1","status":"Authorized"}`)(w, r)
	}))
	t.Cleanup(srv.Close)

	rc := checkout.RetryConfig{MaxAttempts: 3, BaseDelay: 1 * time.Millisecond, MaxDelay: 5 * time.Millisecond}
	resp, err := newClient(t, srv, rc).Payments().Request(context.Background(), payments.Request{Amount: 100, Currency: "USD"})
	if err != nil || resp.ID != "pay_1" {
		t.Errorf("unexpected: err=%v id=%s", err, resp.ID)
	}
}

func TestRetry_NoRetryOn400(t *testing.T) {
	t.Parallel()
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		serve(400, `{"error_codes":["bad"]}`)(w, r)
	}))
	t.Cleanup(srv.Close)

	rc := checkout.RetryConfig{MaxAttempts: 4, BaseDelay: 1 * time.Millisecond, MaxDelay: 5 * time.Millisecond}
	_, err := newClient(t, srv, rc).Payments().Request(context.Background(), payments.Request{Amount: 100, Currency: "USD"})
	if err == nil || calls != 1 {
		t.Errorf("expected error and 1 call: err=%v calls=%d", err, calls)
	}
}

func TestRetry_NoRetryOn409(t *testing.T) {
	t.Parallel()
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		serve(409, `{"message":"conflict"}`)(w, r)
	}))
	t.Cleanup(srv.Close)

	rc := checkout.RetryConfig{MaxAttempts: 4, BaseDelay: 1 * time.Millisecond, MaxDelay: 5 * time.Millisecond}
	_, err := newClient(t, srv, rc).Payments().Request(context.Background(), payments.Request{Amount: 100, Currency: "USD"})
	if err == nil || calls != 1 {
		t.Errorf("expected error and 1 call: err=%v calls=%d", err, calls)
	}
}

// ─── Webhook ─────────────────────────────────────────────────────────────────

func sig(key, body string) string {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(body))
	return hex.EncodeToString(mac.Sum(nil))
}

func TestVerifyWebhook_Valid(t *testing.T) {
	t.Parallel()
	key := "my-signing-key"
	body := `{"id":"evt_1","type":"payment_captured"}`
	req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(body))
	req.Header.Set("Cko-Signature", sig(key, body))

	got, err := checkout.VerifyWebhook(req, key)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(got) != body {
		t.Errorf("body mismatch: got %q want %q", got, body)
	}
}

func TestVerifyWebhook_WrongSignature(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(`{}`))
	req.Header.Set("Cko-Signature", "deadbeef")
	_, err := checkout.VerifyWebhook(req, "correct-key")
	if !errors.Is(err, checkout.ErrInvalidWebhookSignature) {
		t.Errorf("expected ErrInvalidWebhookSignature, got %v", err)
	}
}

func TestVerifyWebhook_MissingHeader(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(`{}`))
	_, err := checkout.VerifyWebhook(req, "key")
	if !errors.Is(err, checkout.ErrInvalidWebhookSignature) {
		t.Errorf("expected ErrInvalidWebhookSignature, got %v", err)
	}
}

// ─── Context cancellation ────────────────────────────────────────────────────

func TestRequest_ContextTimeout(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
		serve(201, `{"id":"pay_1"}`)(w, r)
	}))
	t.Cleanup(srv.Close)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	_, err := newClient(t, srv).Payments().Request(ctx, payments.Request{Amount: 100, Currency: "USD"})
	if err == nil {
		t.Fatal("expected context deadline error")
	}
}

// ─── option package ──────────────────────────────────────────────────────────

func TestOption_WithIdempotencyKey(t *testing.T) {
	t.Parallel()
	var gotKey string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("Cko-Idempotency-Key")
		serve(201, `{"id":"pay_1"}`)(w, r)
	}))
	t.Cleanup(srv.Close)

	_, _ = newClient(t, srv).Payments().Request(context.Background(),
		payments.Request{Amount: 100, Currency: "USD"},
		option.WithIdempotencyKey("order-42"),
	)
	if gotKey != "order-42" {
		t.Errorf("got key %q want order-42", gotKey)
	}
}

// ─── IdempotencyKeyPrefix ─────────────────────────────────────────────────────

func TestIdempotencyKeyPrefix(t *testing.T) {
	t.Parallel()
	var gotKey string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("Cko-Idempotency-Key")
		serve(201, `{"id":"pay_1"}`)(w, r)
	}))
	t.Cleanup(srv.Close)

	c := checkout.New(checkout.Config{
		Prefix:               "testpfx1",
		SecretKey:            "sk_sbox_test",
		IdempotencyKeyPrefix: "myapp",
		HTTPClient:           &http.Client{Transport: &proxyTransport{base: srv.URL, inner: http.DefaultTransport}},
		Retry:                checkout.RetryConfig{MaxAttempts: 1},
	})
	_, _ = c.Payments().Request(context.Background(), payments.Request{Amount: 100, Currency: "USD"})
	if !strings.HasPrefix(gotKey, "myapp-") {
		t.Errorf("expected prefix myapp-, got %q", gotKey)
	}
}

// ─── CardMetadata ─────────────────────────────────────────────────────────────

func TestCardMetadata_Get(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(mux(map[string]http.HandlerFunc{
		"/metadata/card": serve(200, `{"bin":"424242","scheme":"Visa","card_type":"Credit"}`),
	}))
	t.Cleanup(srv.Close)

	resp, err := newClient(t, srv).CardMetadata().Get(context.Background(), vault.CardMetadataRequest{
		Source: map[string]any{"type": "card", "number": "4242424242424242"},
	})
	if err != nil || resp.BIN != "424242" {
		t.Errorf("unexpected: err=%v bin=%s", err, resp.BIN)
	}
}

// ─── Sessions ─────────────────────────────────────────────────────────────────

func TestSessions_Create(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(mux(map[string]http.HandlerFunc{
		"/sessions": serve(201, `{"id":"sid_1","status":"pending"}`),
	}))
	t.Cleanup(srv.Close)

	resp, err := newClient(t, srv).Sessions().Create(context.Background(), map[string]any{"source": map[string]any{"type": "card"}})
	if err != nil || resp.ID != "sid_1" {
		t.Errorf("unexpected: err=%v id=%s", err, resp.ID)
	}
}

// ─── Platform Entities ────────────────────────────────────────────────────────

func TestPlatformEntities_Onboard(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(mux(map[string]http.HandlerFunc{
		"/accounts/entities": serve(200, `{"id":"ent_new","status":"pending"}`),
	}))
	t.Cleanup(srv.Close)

	resp, err := newClient(t, srv).PlatformEntities().Onboard(context.Background(), map[string]any{"reference": "m-001"})
	if err != nil || resp.ID != "ent_new" {
		t.Errorf("unexpected: err=%v id=%s", err, resp.ID)
	}
}

// ─── Cardholders ─────────────────────────────────────────────────────────────

func TestCardholders_Create(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(mux(map[string]http.HandlerFunc{
		"/issuing/cardholders": serve(201, `{"id":"crh_1","type":"individual","status":"active"}`),
	}))
	t.Cleanup(srv.Close)

	resp, err := newClient(t, srv).Cardholders().Create(context.Background(),
		issuingpkg.CreateCardholderRequest{Type: "individual", FirstName: "Jane", LastName: "Smith"})
	if err != nil || resp.ID != "crh_1" {
		t.Errorf("unexpected: err=%v id=%s", err, resp.ID)
	}
}

// ─── Cards ───────────────────────────────────────────────────────────────────

func TestCards_Create(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(mux(map[string]http.HandlerFunc{
		"/issuing/cards": serve(201, `{"id":"crd_1","type":"virtual","status":"inactive"}`),
	}))
	t.Cleanup(srv.Close)

	resp, err := newClient(t, srv).Cards().Create(context.Background(),
		issuingpkg.CreateCardRequest{Type: "virtual", CardholderID: "crh_1", CardProductID: "pro_1"})
	if err != nil || resp.ID != "crd_1" {
		t.Errorf("unexpected: err=%v id=%s", err, resp.ID)
	}
}

func TestCards_Activate(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(mux(map[string]http.HandlerFunc{
		"/issuing/cards/crd_1/activate": func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				w.WriteHeader(405)
				return
			}
			w.WriteHeader(204)
		},
	}))
	t.Cleanup(srv.Close)

	if err := newClient(t, srv).Cards().Activate(context.Background(), "crd_1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// ─── Forward ─────────────────────────────────────────────────────────────────

func TestForward_CreateSecret(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(mux(map[string]http.HandlerFunc{
		"/forward/secrets": serve(201, `{"id":"sec_1"}`),
	}))
	t.Cleanup(srv.Close)

	resp, err := newClient(t, srv).Forward().CreateSecret(context.Background(), map[string]string{"key": "k", "value": "v"})
	if err != nil || resp["id"] != "sec_1" {
		t.Errorf("unexpected: err=%v resp=%v", err, resp)
	}
}

// ─── AgenticCommerce ─────────────────────────────────────────────────────────

func TestAgenticCommerce_CreateDelegatedToken(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(mux(map[string]http.HandlerFunc{
		"/agentic-commerce/delegated-payment-tokens": serve(201, `{"token":"dpt_abc","expires_on":"2025-12-31T23:59:59Z"}`),
	}))
	t.Cleanup(srv.Close)

	resp, err := newClient(t, srv).AgenticCommerce().CreateDelegatedToken(context.Background(),
		vault.DelegatedTokenRequest{
			Principal:   map[string]any{"type": "customer"},
			Agent:       map[string]any{"name": "bot"},
			Constraints: map[string]any{"max_amount": 5000, "currency": "GBP"},
		})
	if err != nil || resp.Token != "dpt_abc" {
		t.Errorf("unexpected: err=%v token=%s", err, resp.Token)
	}
}
