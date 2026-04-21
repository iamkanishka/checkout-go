// Package vault provides services for the Checkout.com vault and ancillary APIs.
package vault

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

// Link is a HAL-style hypermedia link.
type Link struct {
	Href string `json:"href"`
}

// ================================================================
// Tokens
// ================================================================

// TokensService provides access to the Tokens API.
type TokensService struct{ e Executor }

// NewTokens creates a TokensService.
func NewTokens(e Executor) *TokensService { return &TokensService{e} }

// TokenRequest is the body for [TokensService.Create].
type TokenRequest struct {
	Type        string `json:"type"`
	Number      string `json:"number,omitempty"`
	ExpiryMonth int    `json:"expiry_month,omitempty"`
	ExpiryYear  int    `json:"expiry_year,omitempty"`
	CVV         string `json:"cvv,omitempty"`
	Name        string `json:"name,omitempty"`
}

// TokenResponse is returned from [TokensService.Create].
type TokenResponse struct {
	Type        string `json:"type"`
	Token       string `json:"token"`
	ExpiresOn   string `json:"expires_on"`
	ExpiryMonth int    `json:"expiry_month"`
	ExpiryYear  int    `json:"expiry_year"`
	Scheme      string `json:"scheme"`
	Last4       string `json:"last4"`
	BIN         string `json:"bin"`
	Name        string `json:"name"`
}

// Create tokenizes card data.
func (s *TokensService) Create(ctx context.Context, req TokenRequest, opts ...option.RequestOption) (*TokenResponse, error) {
	var out TokenResponse
	return &out, s.e.Post(ctx, "/tokens", req, &out, opts...)
}

// ================================================================
// Instruments
// ================================================================

// InstrumentsService provides access to the Instruments (payment vault) API.
type InstrumentsService struct{ e Executor }

// NewInstruments creates an InstrumentsService.
func NewInstruments(e Executor) *InstrumentsService { return &InstrumentsService{e} }

// CreateInstrumentRequest is the body for [InstrumentsService.Create].
type CreateInstrumentRequest struct {
	Type     string `json:"type"`
	Token    string `json:"token,omitempty"`
	Customer any    `json:"customer,omitempty"`
}

// InstrumentResponse represents a vaulted payment instrument.
type InstrumentResponse struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	Fingerprint string `json:"fingerprint"`
	Scheme      string `json:"scheme"`
	Last4       string `json:"last4"`
	BIN         string `json:"bin"`
	ExpiryMonth int    `json:"expiry_month"`
	ExpiryYear  int    `json:"expiry_year"`
}

// UpdateInstrumentRequest is the body for [InstrumentsService.Update].
type UpdateInstrumentRequest struct {
	ExpiryMonth int    `json:"expiry_month,omitempty"`
	ExpiryYear  int    `json:"expiry_year,omitempty"`
	Name        string `json:"name,omitempty"`
}

// Create vaults a new payment instrument.
func (s *InstrumentsService) Create(ctx context.Context, req CreateInstrumentRequest, opts ...option.RequestOption) (*InstrumentResponse, error) {
	var out InstrumentResponse
	return &out, s.e.Post(ctx, "/instruments", req, &out, opts...)
}

// Get retrieves an instrument by ID.
func (s *InstrumentsService) Get(ctx context.Context, id string, opts ...option.RequestOption) (*InstrumentResponse, error) {
	var out InstrumentResponse
	return &out, s.e.Get(ctx, "/instruments/"+id, &out, opts...)
}

// Update updates an instrument.
func (s *InstrumentsService) Update(ctx context.Context, id string, req UpdateInstrumentRequest, opts ...option.RequestOption) (*InstrumentResponse, error) {
	var out InstrumentResponse
	return &out, s.e.Patch(ctx, "/instruments/"+id, req, &out, opts...)
}

// Delete deletes an instrument from the vault.
func (s *InstrumentsService) Delete(ctx context.Context, id string, opts ...option.RequestOption) error {
	return s.e.Delete(ctx, "/instruments/"+id, opts...)
}

// GetBankAccountFieldFormatting retrieves bank account field requirements.
func (s *InstrumentsService) GetBankAccountFieldFormatting(ctx context.Context, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/validation/bank-accounts", &out, opts...)
}

// ================================================================
// Customers
// ================================================================

// CustomersService provides access to the Customers API.
type CustomersService struct{ e Executor }

// NewCustomers creates a CustomersService.
func NewCustomers(e Executor) *CustomersService { return &CustomersService{e} }

// CreateCustomerRequest is the body for [CustomersService.Create].
type CreateCustomerRequest struct {
	Email string `json:"email,omitempty"`
	Name  string `json:"name,omitempty"`
	Phone any    `json:"phone,omitempty"`
}

// CustomerResponse represents a customer record.
type CustomerResponse struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

// UpdateCustomerRequest is the body for [CustomersService.Update].
type UpdateCustomerRequest struct {
	Email string `json:"email,omitempty"`
	Name  string `json:"name,omitempty"`
	Phone any    `json:"phone,omitempty"`
}

// Create creates a new customer.
func (s *CustomersService) Create(ctx context.Context, req CreateCustomerRequest, opts ...option.RequestOption) (*CustomerResponse, error) {
	var out CustomerResponse
	return &out, s.e.Post(ctx, "/customers", req, &out, opts...)
}

// Get retrieves a customer by ID or email.
func (s *CustomersService) Get(ctx context.Context, id string, opts ...option.RequestOption) (*CustomerResponse, error) {
	var out CustomerResponse
	return &out, s.e.Get(ctx, "/customers/"+id, &out, opts...)
}

// Update updates a customer.
func (s *CustomersService) Update(ctx context.Context, id string, req UpdateCustomerRequest, opts ...option.RequestOption) error {
	return s.e.Patch(ctx, "/customers/"+id, req, nil, opts...)
}

// Delete deletes a customer.
func (s *CustomersService) Delete(ctx context.Context, id string, opts ...option.RequestOption) error {
	return s.e.Delete(ctx, "/customers/"+id, opts...)
}

// ================================================================
// Transfers
// ================================================================

// TransfersService provides access to the Transfers API.
type TransfersService struct{ e Executor }

// NewTransfers creates a TransfersService.
func NewTransfers(e Executor) *TransfersService { return &TransfersService{e} }

// TransferRequest is the body for [TransfersService.Create].
type TransferRequest struct {
	TransferType string `json:"transfer_type"`
	Source       any    `json:"source,omitempty"`
	Destination  any    `json:"destination,omitempty"`
	Amount       int64  `json:"amount"`
	Currency     string `json:"currency"`
	Reference    string `json:"reference,omitempty"`
}

// TransferResponse represents a fund transfer.
type TransferResponse struct {
	ID        string `json:"id"`
	Status    string `json:"status"`
	Reference string `json:"reference"`
}

// Create initiates a fund transfer. A Cko-Idempotency-Key is injected automatically.
func (s *TransfersService) Create(ctx context.Context, req TransferRequest, opts ...option.RequestOption) (*TransferResponse, error) {
	var out TransferResponse
	return &out, s.e.Post(ctx, "/transfers", req, &out, opts...)
}

// Get retrieves a transfer by ID.
func (s *TransfersService) Get(ctx context.Context, id string, opts ...option.RequestOption) (*TransferResponse, error) {
	var out TransferResponse
	return &out, s.e.Get(ctx, "/transfers/"+id, &out, opts...)
}

// ================================================================
// Balances
// ================================================================

// BalancesService provides access to the Balances API.
type BalancesService struct{ e Executor }

// NewBalances creates a BalancesService.
func NewBalances(e Executor) *BalancesService { return &BalancesService{e} }

// BalanceEntry is a single currency balance.
type BalanceEntry struct {
	Descriptor string `json:"descriptor"`
	Holding    int64  `json:"holding"`
	Payable    int64  `json:"payable"`
	Currency   string `json:"currency"`
}

// BalancesResponse is the response for [BalancesService.Get].
type BalancesResponse struct {
	Data []BalanceEntry `json:"data"`
}

// Get retrieves entity balances.
func (s *BalancesService) Get(ctx context.Context, entityID string, opts ...option.RequestOption) (*BalancesResponse, error) {
	var out BalancesResponse
	return &out, s.e.Get(ctx, "/balances/"+entityID, &out, opts...)
}

// ================================================================
// Forex
// ================================================================

// ForexService provides access to the FX Rates API.
type ForexService struct{ e Executor }

// NewForex creates a ForexService.
func NewForex(e Executor) *ForexService { return &ForexService{e} }

// GetFXRatesParams are query parameters for [ForexService.GetRates].
type GetFXRatesParams struct {
	Product             string
	Source              string
	CurrencyPairs       string
	ProcessingChannelID string
}

// FXRate is a single exchange rate.
type FXRate struct {
	CurrencyPair string  `json:"currency_pair"`
	ExchangeRate float64 `json:"exchange_rate"`
}

// FXRatesResponse is the response for [ForexService.GetRates].
type FXRatesResponse struct {
	Product              string   `json:"product"`
	Source               string   `json:"source"`
	Rates                []FXRate `json:"rates"`
	InvalidCurrencyPairs []string `json:"invalid_currency_pairs"`
}

// GetRates retrieves indicative FX rates.
func (s *ForexService) GetRates(ctx context.Context, params GetFXRatesParams, opts ...option.RequestOption) (*FXRatesResponse, error) {
	q := s.e.BuildQuery(map[string]string{
		"product":               params.Product,
		"source":                params.Source,
		"currency_pairs":        params.CurrencyPairs,
		"processing_channel_id": params.ProcessingChannelID,
	})
	var out FXRatesResponse
	return &out, s.e.Get(ctx, "/forex/rates"+q, &out, opts...)
}

// ================================================================
// Card Metadata
// ================================================================

// CardMetadataService provides access to the Card Metadata API.
type CardMetadataService struct{ e Executor }

// NewCardMetadata creates a CardMetadataService.
func NewCardMetadata(e Executor) *CardMetadataService { return &CardMetadataService{e} }

// CardMetadataRequest is the body for [CardMetadataService.Get].
type CardMetadataRequest struct {
	Source any    `json:"source"`
	Format string `json:"format,omitempty"`
}

// CardMetadataResponse holds BIN-level card metadata.
type CardMetadataResponse struct {
	BIN               string `json:"bin"`
	Scheme            string `json:"scheme"`
	SchemeLocal       string `json:"scheme_local"`
	CardType          string `json:"card_type"`
	CardCategory      string `json:"card_category"`
	Issuer            string `json:"issuer"`
	IssuerCountry     string `json:"issuer_country"`
	IssuerCountryName string `json:"issuer_country_name"`
	ProductID         string `json:"product_id"`
	ProductType       string `json:"product_type"`
}

// Get retrieves BIN-level card metadata.
func (s *CardMetadataService) Get(ctx context.Context, req CardMetadataRequest, opts ...option.RequestOption) (*CardMetadataResponse, error) {
	var out CardMetadataResponse
	return &out, s.e.Post(ctx, "/metadata/card", req, &out, opts...)
}

// ================================================================
// Network Tokens
// ================================================================

// NetworkTokensService provides access to the Network Tokens API.
type NetworkTokensService struct{ e Executor }

// NewNetworkTokens creates a NetworkTokensService.
func NewNetworkTokens(e Executor) *NetworkTokensService { return &NetworkTokensService{e} }

// NetworkTokenResponse represents a network token.
type NetworkTokenResponse struct {
	TokenID     string `json:"token_id"`
	TokenStatus string `json:"token_status"`
	ExpiresOn   string `json:"expires_on"`
}

// CryptogramResponse is returned from [NetworkTokensService.RequestCryptogram].
type CryptogramResponse struct {
	TokenID    string `json:"token_id"`
	Cryptogram string `json:"cryptogram"`
	ExpiresOn  string `json:"expires_on"`
}

// Provision provisions a new network token.
func (s *NetworkTokensService) Provision(ctx context.Context, body any, opts ...option.RequestOption) (*NetworkTokenResponse, error) {
	var out NetworkTokenResponse
	return &out, s.e.Post(ctx, "/network-tokens", body, &out, opts...)
}

// Get retrieves a network token.
func (s *NetworkTokensService) Get(ctx context.Context, id string, opts ...option.RequestOption) (*NetworkTokenResponse, error) {
	var out NetworkTokenResponse
	return &out, s.e.Get(ctx, "/network-tokens/"+id, &out, opts...)
}

// RequestCryptogram requests a cryptogram for a network token.
func (s *NetworkTokensService) RequestCryptogram(ctx context.Context, id string, body any, opts ...option.RequestOption) (*CryptogramResponse, error) {
	var out CryptogramResponse
	return &out, s.e.Post(ctx, "/network-tokens/"+id+"/cryptogram", body, &out, opts...)
}

// Delete permanently deletes a network token.
func (s *NetworkTokensService) Delete(ctx context.Context, id string, opts ...option.RequestOption) error {
	return s.e.Patch(ctx, "/network-tokens/"+id, map[string]string{"status": "deleted"}, nil, opts...)
}

// ================================================================
// Account Updater
// ================================================================

// AccountUpdaterService provides access to the Standalone Account Updater API.
type AccountUpdaterService struct{ e Executor }

// NewAccountUpdater creates an AccountUpdaterService.
func NewAccountUpdater(e Executor) *AccountUpdaterService { return &AccountUpdaterService{e} }

// GetUpdatedCredentials retrieves updated card credentials.
func (s *AccountUpdaterService) GetUpdatedCredentials(ctx context.Context, body any, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/account-updater/card-credentials", body, &out, opts...)
}

// ================================================================
// Apple Pay
// ================================================================

// ApplePayService provides access to the Apple Pay setup API.
type ApplePayService struct{ e Executor }

// NewApplePay creates an ApplePayService.
func NewApplePay(e Executor) *ApplePayService { return &ApplePayService{e} }

// GenerateCSR generates a Certificate Signing Request for Apple Pay.
func (s *ApplePayService) GenerateCSR(ctx context.Context, body any, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/applepay/certificates/signingrequests", body, &out, opts...)
}

// UploadCertificate uploads an Apple Pay payment processing certificate.
func (s *ApplePayService) UploadCertificate(ctx context.Context, body any, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/applepay/certificates", body, &out, opts...)
}

// EnrollDomain enrolls a merchant domain with the Apple Pay service.
func (s *ApplePayService) EnrollDomain(ctx context.Context, body any, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/applepay/domains", body, &out, opts...)
}

// ================================================================
// Google Pay
// ================================================================

// GooglePayService provides access to the Google Pay setup API.
type GooglePayService struct{ e Executor }

// NewGooglePay creates a GooglePayService.
func NewGooglePay(e Executor) *GooglePayService { return &GooglePayService{e} }

// EnrollEntity enrolls an entity with Google Pay.
func (s *GooglePayService) EnrollEntity(ctx context.Context, body any, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/google-pay/merchants", body, &out, opts...)
}

// RegisterDomain registers a web domain for an enrolled entity.
func (s *GooglePayService) RegisterDomain(ctx context.Context, entityID string, body any, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/google-pay/merchants/"+entityID+"/domains", body, &out, opts...)
}

// GetRegisteredDomains returns all registered domains for an entity.
func (s *GooglePayService) GetRegisteredDomains(ctx context.Context, entityID string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/google-pay/merchants/"+entityID+"/domains", &out, opts...)
}

// GetEnrollmentState retrieves the Google Pay enrollment state.
func (s *GooglePayService) GetEnrollmentState(ctx context.Context, entityID string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/google-pay/merchants/"+entityID, &out, opts...)
}

// ================================================================
// Forward API
// ================================================================

// ForwardService provides access to the Forward API and vault secrets.
type ForwardService struct{ e Executor }

// NewForward creates a ForwardService.
func NewForward(e Executor) *ForwardService { return &ForwardService{e} }

// ForwardRequest is the body for [ForwardService.SendRequest].
type ForwardRequest struct {
	Destination map[string]any `json:"destination"`
	Reference   string         `json:"reference,omitempty"`
	Body        string         `json:"body,omitempty"`
}

// SendRequest forwards an API request to a third-party URL.
func (s *ForwardService) SendRequest(ctx context.Context, req ForwardRequest, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/forward", req, &out, opts...)
}

// GetRequest retrieves a past forward request by ID.
func (s *ForwardService) GetRequest(ctx context.Context, id string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/forward/"+id, &out, opts...)
}

// CreateSecret stores a named secret in the vault.
func (s *ForwardService) CreateSecret(ctx context.Context, body any, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/forward/secrets", body, &out, opts...)
}

// ListSecrets lists all secrets (metadata only).
func (s *ForwardService) ListSecrets(ctx context.Context, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/forward/secrets", &out, opts...)
}

// UpdateSecret updates a secret's value.
func (s *ForwardService) UpdateSecret(ctx context.Context, id string, body any, opts ...option.RequestOption) error {
	return s.e.Patch(ctx, "/forward/secrets/"+id, body, nil, opts...)
}

// DeleteSecret permanently deletes a secret.
func (s *ForwardService) DeleteSecret(ctx context.Context, id string, opts ...option.RequestOption) error {
	return s.e.Delete(ctx, "/forward/secrets/"+id, opts...)
}

// ================================================================
// Compliance Requests
// ================================================================

// ComplianceService provides access to the Compliance Requests API.
type ComplianceService struct{ e Executor }

// NewCompliance creates a ComplianceService.
func NewCompliance(e Executor) *ComplianceService { return &ComplianceService{e} }

// ComplianceRequest represents a compliance request.
type ComplianceRequest struct {
	ID          string `json:"id"`
	Status      string `json:"status"`
	RequiredBy  string `json:"required_by"`
	Type        string `json:"type"`
	Description string `json:"description"`
}

// Get retrieves a compliance request by ID.
func (s *ComplianceService) Get(ctx context.Context, id string, opts ...option.RequestOption) (*ComplianceRequest, error) {
	var out ComplianceRequest
	return &out, s.e.Get(ctx, "/compliance/requests/"+id, &out, opts...)
}

// Respond submits a response to a compliance request.
func (s *ComplianceService) Respond(ctx context.Context, id string, body any, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/compliance/requests/"+id+"/responses", body, &out, opts...)
}

// ================================================================
// Agentic Commerce
// ================================================================

// AgenticCommerceService provides access to the Agentic Commerce Protocol API.
type AgenticCommerceService struct{ e Executor }

// NewAgenticCommerce creates an AgenticCommerceService.
func NewAgenticCommerce(e Executor) *AgenticCommerceService { return &AgenticCommerceService{e} }

// DelegatedTokenRequest is the body for [AgenticCommerceService.CreateDelegatedToken].
type DelegatedTokenRequest struct {
	Principal   map[string]any `json:"principal"`
	Agent       map[string]any `json:"agent"`
	Constraints map[string]any `json:"constraints"`
}

// DelegatedTokenResponse is returned from [AgenticCommerceService.CreateDelegatedToken].
type DelegatedTokenResponse struct {
	Token     string `json:"token"`
	ExpiresOn string `json:"expires_on"`
}

// CreateDelegatedToken issues a spending-constrained token for an AI agent.
func (s *AgenticCommerceService) CreateDelegatedToken(ctx context.Context, req DelegatedTokenRequest, opts ...option.RequestOption) (*DelegatedTokenResponse, error) {
	var out DelegatedTokenResponse
	return &out, s.e.Post(ctx, "/agentic-commerce/delegated-payment-tokens", req, &out, opts...)
}

// ================================================================
// Sessions (Standalone 3DS)
// ================================================================

// SessionsService provides access to the Standalone 3DS Sessions API.
type SessionsService struct{ e Executor }

// NewSessions creates a SessionsService.
func NewSessions(e Executor) *SessionsService { return &SessionsService{e} }

// ThreeDSSessionResponse represents a 3DS session.
type ThreeDSSessionResponse struct {
	ID            string   `json:"id"`
	SessionSecret string   `json:"session_secret"`
	Status        string   `json:"status"`
	NextActions   []string `json:"next_actions"`
}

// Create requests a new standalone 3DS session.
func (s *SessionsService) Create(ctx context.Context, body any, opts ...option.RequestOption) (*ThreeDSSessionResponse, error) {
	var out ThreeDSSessionResponse
	return &out, s.e.Post(ctx, "/sessions", body, &out, opts...)
}

// Get retrieves a 3DS session by ID.
func (s *SessionsService) Get(ctx context.Context, id string, opts ...option.RequestOption) (*ThreeDSSessionResponse, error) {
	var out ThreeDSSessionResponse
	return &out, s.e.Get(ctx, "/sessions/"+id, &out, opts...)
}

// Update updates a 3DS session.
func (s *SessionsService) Update(ctx context.Context, id string, body any, opts ...option.RequestOption) (*ThreeDSSessionResponse, error) {
	var out ThreeDSSessionResponse
	return &out, s.e.Put(ctx, "/sessions/"+id, body, &out, opts...)
}

// Complete completes a 3DS session.
func (s *SessionsService) Complete(ctx context.Context, id string, opts ...option.RequestOption) error {
	return s.e.Post(ctx, "/sessions/"+id+"/complete", nil, nil, opts...)
}

// Update3DSMethodCompletion updates the 3DS Method completion indicator.
func (s *SessionsService) Update3DSMethodCompletion(ctx context.Context, id string, body any, opts ...option.RequestOption) error {
	return s.e.Put(ctx, "/sessions/"+id+"/3ds-method-completion", body, nil, opts...)
}

// ================================================================
// Reports
// ================================================================

// ReportsService provides access to the Reports API.
type ReportsService struct{ e Executor }

// NewReports creates a ReportsService.
func NewReports(e Executor) *ReportsService { return &ReportsService{e} }

// Report represents a financial report.
type Report struct {
	ID          string           `json:"id"`
	CreatedOn   string           `json:"created_on"`
	Type        string           `json:"type"`
	Description string           `json:"description"`
	From        string           `json:"from"`
	To          string           `json:"to"`
	Files       []map[string]any `json:"files"`
}

// ReportListResponse is the response for [ReportsService.List].
type ReportListResponse struct {
	Count int      `json:"count"`
	Data  []Report `json:"data"`
}

// List returns all available reports.
func (s *ReportsService) List(ctx context.Context, opts ...option.RequestOption) (*ReportListResponse, error) {
	var out ReportListResponse
	return &out, s.e.Get(ctx, "/reporting/reports", &out, opts...)
}

// Get retrieves report metadata by ID.
func (s *ReportsService) Get(ctx context.Context, id string, opts ...option.RequestOption) (*Report, error) {
	var out Report
	return &out, s.e.Get(ctx, "/reporting/reports/"+id, &out, opts...)
}

// GetFile downloads a specific report file.
func (s *ReportsService) GetFile(ctx context.Context, reportID, fileID string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, fmt.Sprintf("/reporting/reports/%s/files/%s", reportID, fileID), &out, opts...)
}

// ================================================================
// Financial Actions
// ================================================================

// FinancialActionsService provides access to the Financial Actions API.
type FinancialActionsService struct{ e Executor }

// NewFinancialActions creates a FinancialActionsService.
func NewFinancialActions(e Executor) *FinancialActionsService { return &FinancialActionsService{e} }

// FinancialActionsParams are query parameters for [FinancialActionsService.List].
type FinancialActionsParams struct {
	From, To, EntityID, ActionID string
	Limit, Skip                  int
}

// List retrieves financial actions.
func (s *FinancialActionsService) List(ctx context.Context, params FinancialActionsParams, opts ...option.RequestOption) (map[string]any, error) {
	q := s.e.BuildQuery(map[string]string{
		"from": params.From, "to": params.To,
		"entity_id": params.EntityID, "action_id": params.ActionID,
		"limit": s.e.Itoa(params.Limit), "skip": s.e.Itoa(params.Skip),
	})
	var out map[string]any
	return out, s.e.Get(ctx, "/reporting/statements"+q, &out, opts...)
}
