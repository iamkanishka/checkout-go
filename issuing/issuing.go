// Package issuing provides services for Card Issuing, Platforms, and Identity APIs.
package issuing

import (
	"context"
	"fmt"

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

// ================================================================
// Cardholders — 4 operations
// ================================================================

// CardholdersService provides access to the Cardholders API.
type CardholdersService struct{ e Executor }

// NewCardholders creates a CardholdersService.
func NewCardholders(e Executor) *CardholdersService { return &CardholdersService{e} }

// CreateCardholderRequest is the body for [CardholdersService.Create].
type CreateCardholderRequest struct {
	Type           string `json:"type"` // "individual" or "corporate"
	FirstName      string `json:"first_name,omitempty"`
	MiddleName     string `json:"middle_name,omitempty"`
	LastName       string `json:"last_name,omitempty"`
	Email          string `json:"email,omitempty"`
	PhoneNumber    any    `json:"phone_number,omitempty"`
	DateOfBirth    string `json:"date_of_birth,omitempty"`
	BillingAddress any    `json:"billing_address,omitempty"`
	Residency      string `json:"residency,omitempty"`
	Reference      string `json:"reference,omitempty"`
}

// CardholderResponse represents a cardholder record.
type CardholderResponse struct {
	ID               string `json:"id"`
	Type             string `json:"type"`
	FirstName        string `json:"first_name"`
	LastName         string `json:"last_name"`
	Email            string `json:"email"`
	Status           string `json:"status"`
	Reference        string `json:"reference"`
	CreatedDate      string `json:"created_date"`
	LastModifiedDate string `json:"last_modified_date"`
}

// UpdateCardholderRequest is the body for [CardholdersService.Update].
type UpdateCardholderRequest struct {
	FirstName      string `json:"first_name,omitempty"`
	LastName       string `json:"last_name,omitempty"`
	Email          string `json:"email,omitempty"`
	PhoneNumber    any    `json:"phone_number,omitempty"`
	BillingAddress any    `json:"billing_address,omitempty"`
}

// Create creates a new cardholder.
func (s *CardholdersService) Create(ctx context.Context, req CreateCardholderRequest, opts ...option.RequestOption) (*CardholderResponse, error) {
	var out CardholderResponse
	return &out, s.e.Post(ctx, "/issuing/cardholders", req, &out, opts...)
}

// Get retrieves a cardholder by ID.
func (s *CardholdersService) Get(ctx context.Context, id string, opts ...option.RequestOption) (*CardholderResponse, error) {
	var out CardholderResponse
	return &out, s.e.Get(ctx, "/issuing/cardholders/"+id, &out, opts...)
}

// Update updates a cardholder.
func (s *CardholdersService) Update(ctx context.Context, id string, req UpdateCardholderRequest, opts ...option.RequestOption) error {
	return s.e.Patch(ctx, "/issuing/cardholders/"+id, req, nil, opts...)
}

// ListCards returns all cards for a cardholder.
func (s *CardholdersService) ListCards(ctx context.Context, id string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/issuing/cardholders/"+id+"/cards", &out, opts...)
}

// ================================================================
// Cardholder Access Tokens — 1 operation
// ================================================================

// AccessTokensService provides access to the Cardholder Access Tokens API.
type AccessTokensService struct{ e Executor }

// NewAccessTokens creates an AccessTokensService.
func NewAccessTokens(e Executor) *AccessTokensService { return &AccessTokensService{e} }

// AccessTokenRequest is the body for [AccessTokensService.Request].
type AccessTokenRequest struct {
	Type string `json:"type,omitempty"`
}

// AccessTokenResponse represents a cardholder access token.
type AccessTokenResponse struct {
	Token     string `json:"token"`
	TokenType string `json:"token_type"`
	ExpiresOn string `json:"expires_on"`
}

// Request requests a short-lived cardholder access token.
func (s *AccessTokensService) Request(ctx context.Context, cardholderID string, req AccessTokenRequest, opts ...option.RequestOption) (*AccessTokenResponse, error) {
	var out AccessTokenResponse
	return &out, s.e.Post(ctx, "/issuing/cardholders/"+cardholderID+"/access-tokens", req, &out, opts...)
}

// ================================================================
// Cards — 13 operations
// ================================================================

// CardsService provides access to the Cards API.
type CardsService struct{ e Executor }

// NewCards creates a CardsService.
func NewCards(e Executor) *CardsService { return &CardsService{e} }

// CreateCardRequest is the body for [CardsService.Create].
type CreateCardRequest struct {
	Type                 string `json:"type"` // "virtual" or "physical"
	CardholderID         string `json:"cardholder_id"`
	CardProductID        string `json:"card_product_id"`
	Lifetime             any    `json:"lifetime,omitempty"`
	Reference            string `json:"reference,omitempty"`
	DisplayName          string `json:"display_name,omitempty"`
	ShippingInstructions any    `json:"shipping_instructions,omitempty"`
}

// CardResponse represents an issued card.
type CardResponse struct {
	ID              string `json:"id"`
	DisplayName     string `json:"display_name"`
	LastFour        string `json:"last_four"`
	ExpiryMonth     int    `json:"expiry_month"`
	ExpiryYear      int    `json:"expiry_year"`
	BillingCurrency string `json:"billing_currency"`
	IssuingCountry  string `json:"issuing_country"`
	Reference       string `json:"reference"`
	CardholderID    string `json:"cardholder_id"`
	CardProductID   string `json:"card_product_id"`
	Status          string `json:"status"`
	Type            string `json:"type"`
	CreatedDate     string `json:"created_date"`
}

// Create creates a new card.
func (s *CardsService) Create(ctx context.Context, req CreateCardRequest, opts ...option.RequestOption) (*CardResponse, error) {
	var out CardResponse
	return &out, s.e.Post(ctx, "/issuing/cards", req, &out, opts...)
}

// Get retrieves card details.
func (s *CardsService) Get(ctx context.Context, cardID string, opts ...option.RequestOption) (*CardResponse, error) {
	var out CardResponse
	return &out, s.e.Get(ctx, "/issuing/cards/"+cardID, &out, opts...)
}

// Update updates card details.
func (s *CardsService) Update(ctx context.Context, cardID string, body any, opts ...option.RequestOption) error {
	return s.e.Patch(ctx, "/issuing/cards/"+cardID, body, nil, opts...)
}

// GetCredentials retrieves card credentials (PAN, CVV).
func (s *CardsService) GetCredentials(ctx context.Context, cardID string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/issuing/cards/"+cardID+"/credentials", &out, opts...)
}

// Activate activates a card.
func (s *CardsService) Activate(ctx context.Context, cardID string, opts ...option.RequestOption) error {
	return s.e.Post(ctx, "/issuing/cards/"+cardID+"/activate", nil, nil, opts...)
}

// Suspend temporarily blocks a card.
func (s *CardsService) Suspend(ctx context.Context, cardID string, body any, opts ...option.RequestOption) error {
	return s.e.Post(ctx, "/issuing/cards/"+cardID+"/suspend", body, nil, opts...)
}

// Revoke permanently cancels a card.
func (s *CardsService) Revoke(ctx context.Context, cardID string, body any, opts ...option.RequestOption) error {
	return s.e.Post(ctx, "/issuing/cards/"+cardID+"/revoke", body, nil, opts...)
}

// Renew re-issues a card with a new expiry/CVV.
func (s *CardsService) Renew(ctx context.Context, cardID string, body any, opts ...option.RequestOption) error {
	return s.e.Post(ctx, "/issuing/cards/"+cardID+"/renew", body, nil, opts...)
}

// ScheduleRevocation schedules a future revocation date.
func (s *CardsService) ScheduleRevocation(ctx context.Context, cardID string, body any, opts ...option.RequestOption) error {
	return s.e.Post(ctx, "/issuing/cards/"+cardID+"/revoke/schedule", body, nil, opts...)
}

// DeleteScheduledRevocation removes a scheduled revocation.
func (s *CardsService) DeleteScheduledRevocation(ctx context.Context, cardID string, opts ...option.RequestOption) error {
	return s.e.Delete(ctx, "/issuing/cards/"+cardID+"/revoke/schedule", opts...)
}

// Enrol3DS enrolls a card in 3DS authentication.
func (s *CardsService) Enrol3DS(ctx context.Context, cardID string, body any, opts ...option.RequestOption) error {
	return s.e.Post(ctx, "/issuing/cards/"+cardID+"/3ds-enrollment", body, nil, opts...)
}

// Get3DSEnrollment retrieves 3DS enrollment details.
func (s *CardsService) Get3DSEnrollment(ctx context.Context, cardID string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/issuing/cards/"+cardID+"/3ds-enrollment", &out, opts...)
}

// Update3DSEnrollment updates 3DS enrollment details.
func (s *CardsService) Update3DSEnrollment(ctx context.Context, cardID string, body any, opts ...option.RequestOption) error {
	return s.e.Patch(ctx, "/issuing/cards/"+cardID+"/3ds-enrollment", body, nil, opts...)
}

// ================================================================
// Controls — 5 operations
// ================================================================

// ControlsService provides access to the Controls API.
type ControlsService struct{ e Executor }

// NewControls creates a ControlsService.
func NewControls(e Executor) *ControlsService { return &ControlsService{e} }

// ControlResponse represents a spending control.
type ControlResponse struct {
	ID          string `json:"id"`
	TargetID    string `json:"target_id"`
	ControlType string `json:"control_type"`
	Description string `json:"description"`
	CreatedDate string `json:"created_date"`
}

// Create creates a spending control.
func (s *ControlsService) Create(ctx context.Context, body any, opts ...option.RequestOption) (*ControlResponse, error) {
	var out ControlResponse
	return &out, s.e.Post(ctx, "/issuing/controls", body, &out, opts...)
}

// ListByTarget lists controls for a card or cardholder.
func (s *ControlsService) ListByTarget(ctx context.Context, targetID string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/issuing/controls?target_id="+targetID, &out, opts...)
}

// Get retrieves a control by ID.
func (s *ControlsService) Get(ctx context.Context, controlID string, opts ...option.RequestOption) (*ControlResponse, error) {
	var out ControlResponse
	return &out, s.e.Get(ctx, "/issuing/controls/"+controlID, &out, opts...)
}

// Update updates a control.
func (s *ControlsService) Update(ctx context.Context, controlID string, body any, opts ...option.RequestOption) error {
	return s.e.Put(ctx, "/issuing/controls/"+controlID, body, nil, opts...)
}

// Delete removes a control.
func (s *ControlsService) Delete(ctx context.Context, controlID string, opts ...option.RequestOption) error {
	return s.e.Delete(ctx, "/issuing/controls/"+controlID, opts...)
}

// ================================================================
// Control Profiles — 7 operations
// ================================================================

// ControlProfilesService provides access to the Control Profiles API.
type ControlProfilesService struct{ e Executor }

// NewControlProfiles creates a ControlProfilesService.
func NewControlProfiles(e Executor) *ControlProfilesService { return &ControlProfilesService{e} }

func (s *ControlProfilesService) Create(ctx context.Context, body any, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/issuing/control-profiles", body, &out, opts...)
}
func (s *ControlProfilesService) List(ctx context.Context, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/issuing/control-profiles", &out, opts...)
}
func (s *ControlProfilesService) Get(ctx context.Context, id string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/issuing/control-profiles/"+id, &out, opts...)
}
func (s *ControlProfilesService) Update(ctx context.Context, id string, body any, opts ...option.RequestOption) error {
	return s.e.Patch(ctx, "/issuing/control-profiles/"+id, body, nil, opts...)
}
func (s *ControlProfilesService) Delete(ctx context.Context, id string, opts ...option.RequestOption) error {
	return s.e.Delete(ctx, "/issuing/control-profiles/"+id, opts...)
}
func (s *ControlProfilesService) AddTarget(ctx context.Context, id string, body any, opts ...option.RequestOption) error {
	return s.e.Post(ctx, "/issuing/control-profiles/"+id+"/targets", body, nil, opts...)
}
func (s *ControlProfilesService) RemoveTarget(ctx context.Context, id string, body any, opts ...option.RequestOption) error {
	return s.e.Post(ctx, "/issuing/control-profiles/"+id+"/targets/remove", body, nil, opts...)
}

// ================================================================
// Control Groups — 4 operations
// ================================================================

// ControlGroupsService provides access to the Control Groups API.
type ControlGroupsService struct{ e Executor }

// NewControlGroups creates a ControlGroupsService.
func NewControlGroups(e Executor) *ControlGroupsService { return &ControlGroupsService{e} }

func (s *ControlGroupsService) Create(ctx context.Context, body any, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/issuing/control-groups", body, &out, opts...)
}
func (s *ControlGroupsService) ListByTarget(ctx context.Context, targetID string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/issuing/control-groups?target_id="+targetID, &out, opts...)
}
func (s *ControlGroupsService) Get(ctx context.Context, id string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/issuing/control-groups/"+id, &out, opts...)
}
func (s *ControlGroupsService) Delete(ctx context.Context, id string, opts ...option.RequestOption) error {
	return s.e.Delete(ctx, "/issuing/control-groups/"+id, opts...)
}

// ================================================================
// Issuing Transactions — 2 operations
// ================================================================

// TransactionsService provides access to the Issuing Transactions API.
type TransactionsService struct{ e Executor }

// NewTransactions creates a TransactionsService.
func NewTransactions(e Executor) *TransactionsService { return &TransactionsService{e} }

func (s *TransactionsService) List(ctx context.Context, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/issuing/transactions", &out, opts...)
}
func (s *TransactionsService) Get(ctx context.Context, id string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/issuing/transactions/"+id, &out, opts...)
}

// ================================================================
// Issuing Disputes — 4 operations
// ================================================================

// IssuingDisputesService provides access to the Issuing Disputes API.
type IssuingDisputesService struct{ e Executor }

// NewIssuingDisputes creates an IssuingDisputesService.
func NewIssuingDisputes(e Executor) *IssuingDisputesService { return &IssuingDisputesService{e} }

// IssuingDisputeResponse represents an issuing dispute.
type IssuingDisputeResponse struct {
	ID          string `json:"id"`
	Status      string `json:"status"`
	Amount      int64  `json:"amount"`
	Currency    string `json:"currency"`
	ReasonCode  string `json:"reason_code"`
	Reference   string `json:"reference"`
	CreatedDate string `json:"created_date"`
}

func (s *IssuingDisputesService) Create(ctx context.Context, body any, opts ...option.RequestOption) (*IssuingDisputeResponse, error) {
	var out IssuingDisputeResponse
	return &out, s.e.Post(ctx, "/issuing/disputes", body, &out, opts...)
}
func (s *IssuingDisputesService) Get(ctx context.Context, id string, opts ...option.RequestOption) (*IssuingDisputeResponse, error) {
	var out IssuingDisputeResponse
	return &out, s.e.Get(ctx, "/issuing/disputes/"+id, &out, opts...)
}
func (s *IssuingDisputesService) Cancel(ctx context.Context, id string, opts ...option.RequestOption) error {
	return s.e.Post(ctx, "/issuing/disputes/"+id+"/cancel", nil, nil, opts...)
}
func (s *IssuingDisputesService) Escalate(ctx context.Context, id string, opts ...option.RequestOption) error {
	return s.e.Post(ctx, "/issuing/disputes/"+id+"/escalate", nil, nil, opts...)
}

// ================================================================
// Issuing Sandbox (Card Testing) — 5 operations
// ================================================================

// SandboxService provides card testing simulation endpoints (sandbox only).
type SandboxService struct{ e Executor }

// NewSandbox creates a SandboxService.
func NewSandbox(e Executor) *SandboxService { return &SandboxService{e} }

func (s *SandboxService) SimulateAuthorization(ctx context.Context, body any, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/issuing/simulate/authorizations", body, &out, opts...)
}
func (s *SandboxService) SimulateIncrementalAuthorization(ctx context.Context, body any, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/issuing/simulate/authorizations/increment", body, &out, opts...)
}
func (s *SandboxService) SimulateClearing(ctx context.Context, body any, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/issuing/simulate/clearing", body, &out, opts...)
}
func (s *SandboxService) SimulateRefund(ctx context.Context, body any, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/issuing/simulate/refunds", body, &out, opts...)
}
func (s *SandboxService) SimulateReversal(ctx context.Context, body any, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/issuing/simulate/reversals", body, &out, opts...)
}

// ================================================================
// Platform Entities — 7 operations
// ================================================================

// PlatformEntitiesService provides access to the Platforms Entities API.
type PlatformEntitiesService struct{ e Executor }

// NewPlatformEntities creates a PlatformEntitiesService.
func NewPlatformEntities(e Executor) *PlatformEntitiesService { return &PlatformEntitiesService{e} }

// EntityResponse represents a platform sub-entity.
type EntityResponse struct {
	ID           string         `json:"id"`
	Reference    string         `json:"reference"`
	Status       string         `json:"status"`
	Capabilities map[string]any `json:"capabilities"`
}

func (s *PlatformEntitiesService) Onboard(ctx context.Context, body any, opts ...option.RequestOption) (*EntityResponse, error) {
	var out EntityResponse
	return &out, s.e.Post(ctx, "/accounts/entities", body, &out, opts...)
}
func (s *PlatformEntitiesService) Get(ctx context.Context, id string, opts ...option.RequestOption) (*EntityResponse, error) {
	var out EntityResponse
	return &out, s.e.Get(ctx, "/accounts/entities/"+id, &out, opts...)
}
func (s *PlatformEntitiesService) Update(ctx context.Context, id string, body any, opts ...option.RequestOption) (*EntityResponse, error) {
	var out EntityResponse
	return &out, s.e.Put(ctx, "/accounts/entities/"+id, body, &out, opts...)
}
func (s *PlatformEntitiesService) UploadFile(ctx context.Context, body any, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/accounts/files", body, &out, opts...)
}
func (s *PlatformEntitiesService) GetFile(ctx context.Context, fileID string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/accounts/files/"+fileID, &out, opts...)
}
func (s *PlatformEntitiesService) ListMembers(ctx context.Context, entityID string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/accounts/entities/"+entityID+"/members", &out, opts...)
}
func (s *PlatformEntitiesService) ReinviteMember(ctx context.Context, entityID, memberID string, opts ...option.RequestOption) error {
	return s.e.Put(ctx, fmt.Sprintf("/accounts/entities/%s/members/%s/reinvite", entityID, memberID), nil, nil, opts...)
}

// ================================================================
// Platform Payment Instruments — 4 operations
// ================================================================

// PlatformInstrumentsService provides access to Platform Payment Instruments.
type PlatformInstrumentsService struct{ e Executor }

// NewPlatformInstruments creates a PlatformInstrumentsService.
func NewPlatformInstruments(e Executor) *PlatformInstrumentsService {
	return &PlatformInstrumentsService{e}
}

func (s *PlatformInstrumentsService) Add(ctx context.Context, entityID string, body any, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/accounts/entities/"+entityID+"/payment-instruments", body, &out, opts...)
}
func (s *PlatformInstrumentsService) Get(ctx context.Context, entityID, instrumentID string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, fmt.Sprintf("/accounts/entities/%s/payment-instruments/%s", entityID, instrumentID), &out, opts...)
}
func (s *PlatformInstrumentsService) Update(ctx context.Context, entityID, instrumentID string, body any, opts ...option.RequestOption) error {
	return s.e.Patch(ctx, fmt.Sprintf("/accounts/entities/%s/payment-instruments/%s", entityID, instrumentID), body, nil, opts...)
}
func (s *PlatformInstrumentsService) List(ctx context.Context, entityID string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/accounts/entities/"+entityID+"/payment-instruments", &out, opts...)
}

// ================================================================
// Payout Schedules — 2 operations
// ================================================================

// PayoutSchedulesService provides access to the Payout Schedules API.
type PayoutSchedulesService struct{ e Executor }

// NewPayoutSchedules creates a PayoutSchedulesService.
func NewPayoutSchedules(e Executor) *PayoutSchedulesService { return &PayoutSchedulesService{e} }

func (s *PayoutSchedulesService) Get(ctx context.Context, entityID string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/accounts/entities/"+entityID+"/payout-schedules", &out, opts...)
}
func (s *PayoutSchedulesService) Update(ctx context.Context, entityID string, body any, opts ...option.RequestOption) error {
	return s.e.Put(ctx, "/accounts/entities/"+entityID+"/payout-schedules", body, nil, opts...)
}

// ================================================================
// Reserve Rules — 4 operations
// ================================================================

// ReserveRulesService provides access to the Reserve Rules API.
type ReserveRulesService struct{ e Executor }

// NewReserveRules creates a ReserveRulesService.
func NewReserveRules(e Executor) *ReserveRulesService { return &ReserveRulesService{e} }

func (s *ReserveRulesService) Add(ctx context.Context, entityID string, body any, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/accounts/entities/"+entityID+"/reserve-rules", body, &out, opts...)
}
func (s *ReserveRulesService) Get(ctx context.Context, entityID, ruleID string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, fmt.Sprintf("/accounts/entities/%s/reserve-rules/%s", entityID, ruleID), &out, opts...)
}
func (s *ReserveRulesService) Update(ctx context.Context, entityID, ruleID string, body any, opts ...option.RequestOption) error {
	return s.e.Put(ctx, fmt.Sprintf("/accounts/entities/%s/reserve-rules/%s", entityID, ruleID), body, nil, opts...)
}
func (s *ReserveRulesService) List(ctx context.Context, entityID string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/accounts/entities/"+entityID+"/reserve-rules", &out, opts...)
}

// ================================================================
// Identity Applicants — 4 operations
// ================================================================

// ApplicantsService provides access to the Identity Applicants API.
type ApplicantsService struct{ e Executor }

// NewApplicants creates an ApplicantsService.
func NewApplicants(e Executor) *ApplicantsService { return &ApplicantsService{e} }

// ApplicantResponse represents an identity applicant.
type ApplicantResponse struct {
	ID        string `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

func (s *ApplicantsService) Create(ctx context.Context, body any, opts ...option.RequestOption) (*ApplicantResponse, error) {
	var out ApplicantResponse
	return &out, s.e.Post(ctx, "/identity/applicants", body, &out, opts...)
}
func (s *ApplicantsService) Get(ctx context.Context, id string, opts ...option.RequestOption) (*ApplicantResponse, error) {
	var out ApplicantResponse
	return &out, s.e.Get(ctx, "/identity/applicants/"+id, &out, opts...)
}
func (s *ApplicantsService) Update(ctx context.Context, id string, body any, opts ...option.RequestOption) error {
	return s.e.Patch(ctx, "/identity/applicants/"+id, body, nil, opts...)
}
func (s *ApplicantsService) Anonymize(ctx context.Context, id string, opts ...option.RequestOption) error {
	return s.e.Post(ctx, "/identity/applicants/"+id+"/anonymize", nil, nil, opts...)
}

// ================================================================
// Identity Verification — 8 operations
// ================================================================

// VerificationService provides access to the Identity Verification API.
type VerificationService struct{ e Executor }

// NewVerification creates a VerificationService.
func NewVerification(e Executor) *VerificationService { return &VerificationService{e} }

func (s *VerificationService) CreateAndStart(ctx context.Context, body any, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/identity/verifications", body, &out, opts...)
}
func (s *VerificationService) Create(ctx context.Context, body any, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/identity/verifications/create", body, &out, opts...)
}
func (s *VerificationService) Get(ctx context.Context, id string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/identity/verifications/"+id, &out, opts...)
}
func (s *VerificationService) Anonymize(ctx context.Context, id string, opts ...option.RequestOption) error {
	return s.e.Post(ctx, "/identity/verifications/"+id+"/anonymize", nil, nil, opts...)
}
func (s *VerificationService) CreateAttempt(ctx context.Context, id string, body any, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/identity/verifications/"+id+"/attempts", body, &out, opts...)
}
func (s *VerificationService) ListAttempts(ctx context.Context, id string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/identity/verifications/"+id+"/attempts", &out, opts...)
}
func (s *VerificationService) GetAttempt(ctx context.Context, verID, attemptID string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, fmt.Sprintf("/identity/verifications/%s/attempts/%s", verID, attemptID), &out, opts...)
}
func (s *VerificationService) GetReport(ctx context.Context, id string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/identity/verifications/"+id+"/report", &out, opts...)
}

// ================================================================
// AML Screening — 2 operations
// ================================================================

// AMLService provides access to the AML Screening API.
type AMLService struct{ e Executor }

// NewAML creates an AMLService.
func NewAML(e Executor) *AMLService { return &AMLService{e} }

func (s *AMLService) Create(ctx context.Context, body any, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/identity/aml-screenings", body, &out, opts...)
}
func (s *AMLService) Get(ctx context.Context, id string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/identity/aml-screenings/"+id, &out, opts...)
}

// ================================================================
// Face Authentication — 6 operations
// ================================================================

// FaceAuthService provides access to the Face Authentication API.
type FaceAuthService struct{ e Executor }

// NewFaceAuth creates a FaceAuthService.
func NewFaceAuth(e Executor) *FaceAuthService { return &FaceAuthService{e} }

func (s *FaceAuthService) Create(ctx context.Context, body any, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/identity/face-authentications", body, &out, opts...)
}
func (s *FaceAuthService) Get(ctx context.Context, id string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/identity/face-authentications/"+id, &out, opts...)
}
func (s *FaceAuthService) Anonymize(ctx context.Context, id string, opts ...option.RequestOption) error {
	return s.e.Post(ctx, "/identity/face-authentications/"+id+"/anonymize", nil, nil, opts...)
}
func (s *FaceAuthService) CreateAttempt(ctx context.Context, id string, body any, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/identity/face-authentications/"+id+"/attempts", body, &out, opts...)
}
func (s *FaceAuthService) ListAttempts(ctx context.Context, id string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/identity/face-authentications/"+id+"/attempts", &out, opts...)
}
func (s *FaceAuthService) GetAttempt(ctx context.Context, authID, attemptID string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, fmt.Sprintf("/identity/face-authentications/%s/attempts/%s", authID, attemptID), &out, opts...)
}

// ================================================================
// ID Document Verification — 7 operations
// ================================================================

// IDDocumentService provides access to the ID Document Verification API.
type IDDocumentService struct{ e Executor }

// NewIDDocuments creates an IDDocumentService.
func NewIDDocuments(e Executor) *IDDocumentService { return &IDDocumentService{e} }

func (s *IDDocumentService) Create(ctx context.Context, body any, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/identity/id-document-verifications", body, &out, opts...)
}
func (s *IDDocumentService) Get(ctx context.Context, id string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/identity/id-document-verifications/"+id, &out, opts...)
}
func (s *IDDocumentService) Anonymize(ctx context.Context, id string, opts ...option.RequestOption) error {
	return s.e.Post(ctx, "/identity/id-document-verifications/"+id+"/anonymize", nil, nil, opts...)
}
func (s *IDDocumentService) CreateAttempt(ctx context.Context, id string, body any, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/identity/id-document-verifications/"+id+"/attempts", body, &out, opts...)
}
func (s *IDDocumentService) ListAttempts(ctx context.Context, id string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/identity/id-document-verifications/"+id+"/attempts", &out, opts...)
}
func (s *IDDocumentService) GetAttempt(ctx context.Context, docID, attemptID string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, fmt.Sprintf("/identity/id-document-verifications/%s/attempts/%s", docID, attemptID), &out, opts...)
}
func (s *IDDocumentService) GetReport(ctx context.Context, id string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/identity/id-document-verifications/"+id+"/report", &out, opts...)
}
