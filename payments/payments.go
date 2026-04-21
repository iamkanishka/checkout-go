// Package payments provides services for the Checkout.com Payments API.
package payments

import (
	"context"

	"github.com/iamkanishka/checkout-go/option"
)

// Executor is the HTTP engine provided by the root checkout.Client.
type Executor interface {
	Get(ctx context.Context, path string, out any, opts ...option.RequestOption) error
	Post(ctx context.Context, path string, body, out any, opts ...option.RequestOption) error
	Put(ctx context.Context, path string, body, out any, opts ...option.RequestOption) error
	Patch(ctx context.Context, path string, body, out any, opts ...option.RequestOption) error
	Delete(ctx context.Context, path string, opts ...option.RequestOption) error
	BuildQuery(params map[string]string) string
	Itoa(n int) string
}

// ── Shared types ─────────────────────────────────────────────────────────────

// Link is a HAL-style hypermedia link.
type Link struct {
	Href string `json:"href"`
}

// Metadata is an arbitrary key-value store.
type Metadata = map[string]any

// ================================================================
// Payments service
// ================================================================

// Service provides access to the Payments API (11 operations).
type Service struct{ e Executor }

// New creates a Service.
func New(e Executor) *Service { return &Service{e} }

// Request is the body for [Service.Request].
type Request struct {
	Source              any      `json:"source,omitempty"`
	Destination         any      `json:"destination,omitempty"`
	Amount              int64    `json:"amount,omitempty"`
	Currency            string   `json:"currency"`
	Reference           string   `json:"reference,omitempty"`
	PaymentType         string   `json:"payment_type,omitempty"`
	Capture             *bool    `json:"capture,omitempty"`
	CaptureOn           string   `json:"capture_on,omitempty"`
	Customer            any      `json:"customer,omitempty"`
	BillingDescriptor   any      `json:"billing_descriptor,omitempty"`
	Shipping            any      `json:"shipping,omitempty"`
	ThreeDS             any      `json:"3ds,omitempty"`
	Risk                any      `json:"risk,omitempty"`
	Marketplace         any      `json:"marketplace,omitempty"`
	ProcessingChannelID string   `json:"processing_channel_id,omitempty"`
	MerchantInitiated   bool     `json:"merchant_initiated,omitempty"`
	Metadata            Metadata `json:"metadata,omitempty"`
	Description         string   `json:"description,omitempty"`
}

// ListParams are query parameters for [Service.List].
type ListParams struct {
	Reference string
	Limit     int
	Skip      int
}

// CaptureRequest is the body for [Service.Capture].
type CaptureRequest struct {
	Amount      int64    `json:"amount,omitempty"`
	Reference   string   `json:"reference,omitempty"`
	Description string   `json:"description,omitempty"`
	Metadata    Metadata `json:"metadata,omitempty"`
}

// RefundRequest is the body for [Service.Refund].
type RefundRequest struct {
	Amount      int64    `json:"amount,omitempty"`
	Reference   string   `json:"reference,omitempty"`
	Description string   `json:"description,omitempty"`
	Metadata    Metadata `json:"metadata,omitempty"`
}

// VoidRequest is the body for [Service.Void].
type VoidRequest struct {
	Reference string   `json:"reference,omitempty"`
	Metadata  Metadata `json:"metadata,omitempty"`
}

// ReverseRequest is the body for [Service.Reverse].
type ReverseRequest struct {
	Reference string   `json:"reference,omitempty"`
	Metadata  Metadata `json:"metadata,omitempty"`
}

// IncrementAuthRequest is the body for [Service.IncrementAuthorization].
type IncrementAuthRequest struct {
	Amount    int64    `json:"amount"`
	Reference string   `json:"reference,omitempty"`
	Metadata  Metadata `json:"metadata,omitempty"`
}

// SearchRequest is the body for [Service.Search].
type SearchRequest struct {
	Reference string `json:"reference,omitempty"`
	Limit     int    `json:"limit,omitempty"`
	Skip      int    `json:"skip,omitempty"`
}

// Response is returned for successful payment requests and lookups.
type Response struct {
	ID              string          `json:"id"`
	ActionID        string          `json:"action_id"`
	Amount          int64           `json:"amount"`
	Currency        string          `json:"currency"`
	Approved        bool            `json:"approved"`
	Status          string          `json:"status"`
	AuthCode        string          `json:"auth_code"`
	ResponseCode    string          `json:"response_code"`
	ResponseSummary string          `json:"response_summary"`
	Reference       string          `json:"reference"`
	Customer        map[string]any  `json:"customer"`
	Source          map[string]any  `json:"source"`
	Balances        map[string]any  `json:"balances"`
	ThreeDS         map[string]any  `json:"3ds"`
	Risk            map[string]any  `json:"risk"`
	ProcessedOn     string          `json:"processed_on"`
	ExpiresOn       string          `json:"expires_on"`
	Scheme          string          `json:"scheme"`
	Metadata        Metadata        `json:"metadata"`
	Links           map[string]Link `json:"_links"`
}

// ListResponse is the response for [Service.List] and [Service.Search].
type ListResponse struct {
	TotalCount int        `json:"total_count"`
	Data       []Response `json:"data"`
}

// Action represents a single action taken on a payment.
type Action struct {
	ID              string   `json:"id"`
	Type            string   `json:"type"`
	ProcessedOn     string   `json:"processed_on"`
	Amount          int64    `json:"amount"`
	Approved        bool     `json:"approved"`
	AuthCode        string   `json:"auth_code"`
	ResponseCode    string   `json:"response_code"`
	ResponseSummary string   `json:"response_summary"`
	Reference       string   `json:"reference"`
	Metadata        Metadata `json:"metadata"`
}

// ActionResponse is returned for capture/refund/void/reverse operations.
type ActionResponse struct {
	ActionID  string          `json:"action_id"`
	Reference string          `json:"reference"`
	Links     map[string]Link `json:"_links"`
}

// Request initiates a payment or payout.
func (s *Service) Request(ctx context.Context, req Request, opts ...option.RequestOption) (*Response, error) {
	var out Response
	return &out, s.e.Post(ctx, "/payments", req, &out, opts...)
}

// List returns payments matching params.Reference.
func (s *Service) List(ctx context.Context, params ListParams, opts ...option.RequestOption) (*ListResponse, error) {
	q := s.e.BuildQuery(map[string]string{
		"reference": params.Reference,
		"limit":     s.e.Itoa(params.Limit),
		"skip":      s.e.Itoa(params.Skip),
	})
	var out ListResponse
	return &out, s.e.Get(ctx, "/payments"+q, &out, opts...)
}

// Get returns full details of a payment by ID.
func (s *Service) Get(ctx context.Context, paymentID string, opts ...option.RequestOption) (*Response, error) {
	var out Response
	return &out, s.e.Get(ctx, "/payments/"+paymentID, &out, opts...)
}

// GetActions returns all actions taken on a payment.
func (s *Service) GetActions(ctx context.Context, paymentID string, opts ...option.RequestOption) ([]Action, error) {
	var out []Action
	return out, s.e.Get(ctx, "/payments/"+paymentID+"/actions", &out, opts...)
}

// IncrementAuthorization increases an existing authorized amount.
func (s *Service) IncrementAuthorization(ctx context.Context, paymentID string, req IncrementAuthRequest, opts ...option.RequestOption) (*ActionResponse, error) {
	var out ActionResponse
	return &out, s.e.Post(ctx, "/payments/"+paymentID+"/authorizations", req, &out, opts...)
}

// CancelRetry cancels a scheduled payment retry.
func (s *Service) CancelRetry(ctx context.Context, paymentID string, opts ...option.RequestOption) (*ActionResponse, error) {
	var out ActionResponse
	return &out, s.e.Post(ctx, "/payments/"+paymentID+"/cancellations", nil, &out, opts...)
}

// Capture captures an authorized payment.
func (s *Service) Capture(ctx context.Context, paymentID string, req CaptureRequest, opts ...option.RequestOption) (*ActionResponse, error) {
	var out ActionResponse
	return &out, s.e.Post(ctx, "/payments/"+paymentID+"/captures", req, &out, opts...)
}

// Refund refunds a captured payment.
func (s *Service) Refund(ctx context.Context, paymentID string, req RefundRequest, opts ...option.RequestOption) (*ActionResponse, error) {
	var out ActionResponse
	return &out, s.e.Post(ctx, "/payments/"+paymentID+"/refunds", req, &out, opts...)
}

// Reverse reverses a payment.
func (s *Service) Reverse(ctx context.Context, paymentID string, req ReverseRequest, opts ...option.RequestOption) (*ActionResponse, error) {
	var out ActionResponse
	return &out, s.e.Post(ctx, "/payments/"+paymentID+"/reversals", req, &out, opts...)
}

// Void voids an uncaptured payment authorization.
func (s *Service) Void(ctx context.Context, paymentID string, req VoidRequest, opts ...option.RequestOption) (*ActionResponse, error) {
	var out ActionResponse
	return &out, s.e.Post(ctx, "/payments/"+paymentID+"/voids", req, &out, opts...)
}

// Search searches payments using structured filters.
func (s *Service) Search(ctx context.Context, req SearchRequest, opts ...option.RequestOption) (*ListResponse, error) {
	var out ListResponse
	return &out, s.e.Post(ctx, "/payments/search", req, &out, opts...)
}

// ================================================================
// Flow
// ================================================================

// FlowService provides access to the Flow hosted-payment-sessions API.
type FlowService struct{ e Executor }

// NewFlow creates a FlowService.
func NewFlow(e Executor) *FlowService { return &FlowService{e} }

// SessionRequest is the body for [FlowService.CreateSession].
type SessionRequest struct {
	Amount              int64    `json:"amount"`
	Currency            string   `json:"currency"`
	Reference           string   `json:"reference,omitempty"`
	SuccessURL          string   `json:"success_url,omitempty"`
	FailureURL          string   `json:"failure_url,omitempty"`
	ProcessingChannelID string   `json:"processing_channel_id,omitempty"`
	Metadata            Metadata `json:"metadata,omitempty"`
}

// SessionResponse is returned for Flow session operations.
type SessionResponse struct {
	ID     string          `json:"id"`
	Status string          `json:"status"`
	Links  map[string]Link `json:"_links"`
}

// CreateSession creates a new Flow payment session.
func (s *FlowService) CreateSession(ctx context.Context, req SessionRequest, opts ...option.RequestOption) (*SessionResponse, error) {
	var out SessionResponse
	return &out, s.e.Post(ctx, "/payment-sessions", req, &out, opts...)
}

// SubmitSession submits an existing Flow payment session.
func (s *FlowService) SubmitSession(ctx context.Context, sessionID string, body any, opts ...option.RequestOption) (*SessionResponse, error) {
	var out SessionResponse
	return &out, s.e.Post(ctx, "/payment-sessions/"+sessionID+"/submit", body, &out, opts...)
}

// CreateAndSubmit creates and immediately submits a Flow session.
func (s *FlowService) CreateAndSubmit(ctx context.Context, req SessionRequest, opts ...option.RequestOption) (*SessionResponse, error) {
	var out SessionResponse
	return &out, s.e.Post(ctx, "/payment-sessions/collect", req, &out, opts...)
}

// ================================================================
// Payment Links
// ================================================================

// LinksService provides access to the Payment Links API.
type LinksService struct{ e Executor }

// NewLinks creates a LinksService.
func NewLinks(e Executor) *LinksService { return &LinksService{e} }

// CreateLinkRequest is the body for [LinksService.Create].
type CreateLinkRequest struct {
	Amount    int64    `json:"amount"`
	Currency  string   `json:"currency"`
	Reference string   `json:"reference,omitempty"`
	ExpiresOn string   `json:"expires_on,omitempty"`
	Metadata  Metadata `json:"metadata,omitempty"`
}

// LinkResponse represents a payment link.
type LinkResponse struct {
	ID        string          `json:"id"`
	ExpiresOn string          `json:"expires_on"`
	Links     map[string]Link `json:"_links"`
}

// Create creates a new payment link.
func (s *LinksService) Create(ctx context.Context, req CreateLinkRequest, opts ...option.RequestOption) (*LinkResponse, error) {
	var out LinkResponse
	return &out, s.e.Post(ctx, "/payment-links", req, &out, opts...)
}

// Get retrieves a payment link by ID.
func (s *LinksService) Get(ctx context.Context, linkID string, opts ...option.RequestOption) (*LinkResponse, error) {
	var out LinkResponse
	return &out, s.e.Get(ctx, "/payment-links/"+linkID, &out, opts...)
}

// ================================================================
// Hosted Payments Page
// ================================================================

// HostedService provides access to the Hosted Payments Page API.
type HostedService struct{ e Executor }

// NewHosted creates a HostedService.
func NewHosted(e Executor) *HostedService { return &HostedService{e} }

// HostedRequest is the body for [HostedService.Create].
type HostedRequest struct {
	Amount     int64    `json:"amount"`
	Currency   string   `json:"currency"`
	Reference  string   `json:"reference,omitempty"`
	SuccessURL string   `json:"success_url,omitempty"`
	FailureURL string   `json:"failure_url,omitempty"`
	CancelURL  string   `json:"cancel_url,omitempty"`
	Metadata   Metadata `json:"metadata,omitempty"`
}

// HostedResponse represents a hosted payments session.
type HostedResponse struct {
	ID    string          `json:"id"`
	Links map[string]Link `json:"_links"`
}

// Create creates a Hosted Payments Page session.
func (s *HostedService) Create(ctx context.Context, req HostedRequest, opts ...option.RequestOption) (*HostedResponse, error) {
	var out HostedResponse
	return &out, s.e.Post(ctx, "/hosted-payments", req, &out, opts...)
}

// Get retrieves a hosted payments session by ID.
func (s *HostedService) Get(ctx context.Context, pageID string, opts ...option.RequestOption) (*HostedResponse, error) {
	var out HostedResponse
	return &out, s.e.Get(ctx, "/hosted-payments/"+pageID, &out, opts...)
}

// ================================================================
// Payment Contexts
// ================================================================

// ContextsService provides access to the Payment Contexts API.
type ContextsService struct{ e Executor }

// NewContexts creates a ContextsService.
func NewContexts(e Executor) *ContextsService { return &ContextsService{e} }

// ContextRequest is the body for [ContextsService.Request].
type ContextRequest struct {
	Source              any    `json:"source,omitempty"`
	Amount              int64  `json:"amount,omitempty"`
	Currency            string `json:"currency"`
	ProcessingChannelID string `json:"processing_channel_id,omitempty"`
}

// ContextResponse represents a payment context.
type ContextResponse struct {
	ID              string          `json:"id"`
	PartnerMetadata map[string]any  `json:"partner_metadata"`
	Links           map[string]Link `json:"_links"`
}

// Request creates a new payment context.
func (s *ContextsService) Request(ctx context.Context, req ContextRequest, opts ...option.RequestOption) (*ContextResponse, error) {
	var out ContextResponse
	return &out, s.e.Post(ctx, "/payment-contexts", req, &out, opts...)
}

// Get retrieves a payment context by ID.
func (s *ContextsService) Get(ctx context.Context, contextID string, opts ...option.RequestOption) (*ContextResponse, error) {
	var out ContextResponse
	return &out, s.e.Get(ctx, "/payment-contexts/"+contextID, &out, opts...)
}

// ================================================================
// Payment Setups
// ================================================================

// SetupsService provides access to the Payment Setups API.
type SetupsService struct{ e Executor }

// NewSetups creates a SetupsService.
func NewSetups(e Executor) *SetupsService { return &SetupsService{e} }

// SetupResponse represents a payment setup.
type SetupResponse struct {
	ID     string          `json:"id"`
	Status string          `json:"status"`
	Links  map[string]Link `json:"_links"`
}

// Create creates a payment setup.
func (s *SetupsService) Create(ctx context.Context, body any, opts ...option.RequestOption) (*SetupResponse, error) {
	var out SetupResponse
	return &out, s.e.Post(ctx, "/payment-setups", body, &out, opts...)
}

// Update updates a payment setup.
func (s *SetupsService) Update(ctx context.Context, setupID string, body any, opts ...option.RequestOption) (*SetupResponse, error) {
	var out SetupResponse
	return &out, s.e.Put(ctx, "/payment-setups/"+setupID, body, &out, opts...)
}

// Get retrieves a payment setup.
func (s *SetupsService) Get(ctx context.Context, setupID string, opts ...option.RequestOption) (*SetupResponse, error) {
	var out SetupResponse
	return &out, s.e.Get(ctx, "/payment-setups/"+setupID, &out, opts...)
}

// Confirm confirms a payment setup.
func (s *SetupsService) Confirm(ctx context.Context, setupID string, body any, opts ...option.RequestOption) (*SetupResponse, error) {
	var out SetupResponse
	return &out, s.e.Post(ctx, "/payment-setups/"+setupID+"/confirm", body, &out, opts...)
}

// ================================================================
// Payment Methods
// ================================================================

// MethodsService provides access to the Payment Methods API.
type MethodsService struct{ e Executor }

// NewMethods creates a MethodsService.
func NewMethods(e Executor) *MethodsService { return &MethodsService{e} }

// List returns the available payment methods.
func (s *MethodsService) List(ctx context.Context, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/payment-methods", &out, opts...)
}
