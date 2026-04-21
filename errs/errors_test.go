package errs_test

import (
	"strings"
	"testing"

	"github.com/iamkanishka/checkout-go/errs"
)

func TestParse_DecodesBody(t *testing.T) {
	body := []byte(`{"error_type":"request_invalid","error_codes":["amount_invalid"],"message":"bad amount"}`)
	e := errs.Parse(422, "req_123", "idem_key", body)
	if e.StatusCode != 422 {
		t.Errorf("StatusCode = %d want 422", e.StatusCode)
	}
	if e.RequestID != "req_123" {
		t.Errorf("RequestID = %q want req_123", e.RequestID)
	}
	if e.ErrorType != "request_invalid" {
		t.Errorf("ErrorType = %q want request_invalid", e.ErrorType)
	}
	if len(e.ErrorCodes) != 1 || e.ErrorCodes[0] != "amount_invalid" {
		t.Errorf("ErrorCodes = %v", e.ErrorCodes)
	}
	if e.Message != "bad amount" {
		t.Errorf("Message = %q want bad amount", e.Message)
	}
}

func TestParse_NonJSONBody(t *testing.T) {
	e := errs.Parse(500, "", "", []byte("server error"))
	if e.StatusCode != 500 {
		t.Errorf("StatusCode = %d want 500", e.StatusCode)
	}
	if len(e.ErrorCodes) != 0 {
		t.Errorf("expected empty ErrorCodes for non-JSON body, got %v", e.ErrorCodes)
	}
}

func TestAPIError_Error_ContainsKeyInfo(t *testing.T) {
	e := &errs.APIError{
		StatusCode: 404,
		RequestID:  "req_xyz",
		Message:    "Payment not found",
		ErrorCodes: []string{"payment_not_found"},
	}
	s := e.Error()
	for _, want := range []string{"404", "req_xyz", "Payment not found", "payment_not_found"} {
		if !strings.Contains(s, want) {
			t.Errorf("error string %q missing %q", s, want)
		}
	}
}

func TestAPIError_Predicates(t *testing.T) {
	cases := []struct {
		status    int
		notFound  bool
		rateLim   bool
		conflict  bool
		unauth    bool
		forbidden bool
		valErr    bool
		serverErr bool
	}{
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

func TestAPIError_RawBodyPreserved(t *testing.T) {
	raw := []byte(`{"custom":"field"}`)
	e := errs.Parse(400, "", "", raw)
	if string(e.RawBody) != string(raw) {
		t.Errorf("RawBody mismatch: got %q want %q", e.RawBody, raw)
	}
}
