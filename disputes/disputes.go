// Package disputes provides services for the Checkout.com Disputes and Workflows APIs.
package disputes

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
// Disputes — 12 operations
// ================================================================

// Service provides access to the Disputes API.
type Service struct{ e Executor }

// New creates a Service.
func New(e Executor) *Service { return &Service{e} }

// ListParams are query parameters for [Service.List].
type ListParams struct {
	Limit     int
	Skip      int
	From      string
	To        string
	Statuses  string // comma-separated
	PaymentID string
	Reference string
}

// Dispute represents a dispute (chargeback) record.
type Dispute struct {
	ID                string         `json:"id"`
	Category          string         `json:"category"`
	Status            string         `json:"status"`
	Amount            int64          `json:"amount"`
	Currency          string         `json:"currency"`
	PaymentID         string         `json:"payment_id"`
	Reference         string         `json:"reference"`
	ReasonCode        string         `json:"reason_code"`
	ReasonDescription string         `json:"reason_description"`
	ReceivedOn        string         `json:"received_on"`
	LastUpdate        string         `json:"last_update"`
	Evidence          map[string]any `json:"evidence"`
}

// ListResponse is the response for [Service.List].
type ListResponse struct {
	TotalCount int       `json:"total_count"`
	Data       []Dispute `json:"data"`
}

// EvidenceRequest is the body for [Service.ProvideEvidence].
type EvidenceRequest struct {
	ProofOfDeliveryOrServiceFile   string `json:"proof_of_delivery_or_service_file,omitempty"`
	ProofOfDeliveryOrServiceText   string `json:"proof_of_delivery_or_service_text,omitempty"`
	InvoiceOrReceiptFile           string `json:"invoice_or_receipt_file,omitempty"`
	InvoiceOrReceiptText           string `json:"invoice_or_receipt_text,omitempty"`
	CustomerCommunicationFile      string `json:"customer_communication_file,omitempty"`
	CustomerCommunicationText      string `json:"customer_communication_text,omitempty"`
	RefundOrCancellationPolicyFile string `json:"refund_or_cancellation_policy_file,omitempty"`
	RefundOrCancellationPolicyText string `json:"refund_or_cancellation_policy_text,omitempty"`
	AdditionalEvidenceFile         string `json:"additional_evidence_file,omitempty"`
	AdditionalEvidenceText         string `json:"additional_evidence_text,omitempty"`
}

// List returns disputes with optional filters.
func (s *Service) List(ctx context.Context, params ListParams, opts ...option.RequestOption) (*ListResponse, error) {
	q := s.e.BuildQuery(map[string]string{
		"limit":      s.e.Itoa(params.Limit),
		"skip":       s.e.Itoa(params.Skip),
		"from":       params.From,
		"to":         params.To,
		"statuses":   params.Statuses,
		"payment_id": params.PaymentID,
		"reference":  params.Reference,
	})
	var out ListResponse
	return &out, s.e.Get(ctx, "/disputes"+q, &out, opts...)
}

// Get retrieves a dispute by ID.
func (s *Service) Get(ctx context.Context, disputeID string, opts ...option.RequestOption) (*Dispute, error) {
	var out Dispute
	return &out, s.e.Get(ctx, "/disputes/"+disputeID, &out, opts...)
}

// Accept accepts (concedes) a dispute without contesting it.
func (s *Service) Accept(ctx context.Context, disputeID string, opts ...option.RequestOption) error {
	return s.e.Post(ctx, "/disputes/"+disputeID+"/accept", nil, nil, opts...)
}

// ProvideEvidence saves dispute evidence fields.
func (s *Service) ProvideEvidence(ctx context.Context, disputeID string, req EvidenceRequest, opts ...option.RequestOption) error {
	return s.e.Put(ctx, "/disputes/"+disputeID+"/evidence", req, nil, opts...)
}

// GetEvidence retrieves the currently saved dispute evidence.
func (s *Service) GetEvidence(ctx context.Context, disputeID string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/disputes/"+disputeID+"/evidence", &out, opts...)
}

// SubmitEvidence submits the saved evidence to the card scheme.
func (s *Service) SubmitEvidence(ctx context.Context, disputeID string, opts ...option.RequestOption) error {
	return s.e.Post(ctx, "/disputes/"+disputeID+"/evidence/submit", nil, nil, opts...)
}

// SubmitArbitrationEvidence submits arbitration evidence after a first chargeback loss.
func (s *Service) SubmitArbitrationEvidence(ctx context.Context, disputeID string, opts ...option.RequestOption) error {
	return s.e.Post(ctx, "/disputes/"+disputeID+"/evidence/arbitration/submit", nil, nil, opts...)
}

// GetSubmittedArbitrationEvidence retrieves previously submitted arbitration evidence.
func (s *Service) GetSubmittedArbitrationEvidence(ctx context.Context, disputeID string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/disputes/"+disputeID+"/evidence/arbitration/submitted", &out, opts...)
}

// GetSubmittedEvidence retrieves previously submitted evidence.
func (s *Service) GetSubmittedEvidence(ctx context.Context, disputeID string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/disputes/"+disputeID+"/evidence/submitted", &out, opts...)
}

// GetSchemeFiles retrieves scheme-provided files for a dispute.
func (s *Service) GetSchemeFiles(ctx context.Context, disputeID string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/disputes/"+disputeID+"/schemefiles", &out, opts...)
}

// UploadFile uploads an evidence file.
func (s *Service) UploadFile(ctx context.Context, body any, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/files", body, &out, opts...)
}

// GetFile retrieves metadata for a previously uploaded file.
func (s *Service) GetFile(ctx context.Context, fileID string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/files/"+fileID, &out, opts...)
}

// ================================================================
// Workflows — 21 operations
// ================================================================

// WorkflowsService provides access to the Workflows (event notifications) API.
type WorkflowsService struct{ e Executor }

// NewWorkflows creates a WorkflowsService.
func NewWorkflows(e Executor) *WorkflowsService { return &WorkflowsService{e} }

// Workflow represents a workflow configuration.
type Workflow struct {
	ID         string           `json:"id"`
	Name       string           `json:"name"`
	Active     bool             `json:"active"`
	Conditions []map[string]any `json:"conditions"`
	Actions    []map[string]any `json:"actions"`
}

// WorkflowListResponse is the response for [WorkflowsService.List].
type WorkflowListResponse struct {
	Data []Workflow `json:"data"`
}

// CreateWorkflowRequest is the body for [WorkflowsService.Create].
type CreateWorkflowRequest struct {
	Name       string           `json:"name"`
	Active     bool             `json:"active"`
	Conditions []map[string]any `json:"conditions"`
	Actions    []map[string]any `json:"actions"`
}

// WorkflowIDResponse is returned when only a workflow ID is in the response.
type WorkflowIDResponse struct {
	ID string `json:"id"`
}

// List returns all workflows.
func (s *WorkflowsService) List(ctx context.Context, opts ...option.RequestOption) (*WorkflowListResponse, error) {
	var out WorkflowListResponse
	return &out, s.e.Get(ctx, "/workflows", &out, opts...)
}

// Create adds a new workflow.
func (s *WorkflowsService) Create(ctx context.Context, req CreateWorkflowRequest, opts ...option.RequestOption) (*WorkflowIDResponse, error) {
	var out WorkflowIDResponse
	return &out, s.e.Post(ctx, "/workflows", req, &out, opts...)
}

// Get retrieves a workflow by ID.
func (s *WorkflowsService) Get(ctx context.Context, workflowID string, opts ...option.RequestOption) (*Workflow, error) {
	var out Workflow
	return &out, s.e.Get(ctx, "/workflows/"+workflowID, &out, opts...)
}

// Patch performs a partial update on a workflow.
func (s *WorkflowsService) Patch(ctx context.Context, workflowID string, body any, opts ...option.RequestOption) error {
	return s.e.Patch(ctx, "/workflows/"+workflowID, body, nil, opts...)
}

// Delete removes a workflow.
func (s *WorkflowsService) Delete(ctx context.Context, workflowID string, opts ...option.RequestOption) error {
	return s.e.Delete(ctx, "/workflows/"+workflowID, opts...)
}

// AddAction adds an action to a workflow.
func (s *WorkflowsService) AddAction(ctx context.Context, workflowID string, body any, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/workflows/"+workflowID+"/actions", body, &out, opts...)
}

// UpdateAction updates a workflow action.
func (s *WorkflowsService) UpdateAction(ctx context.Context, workflowID, actionID string, body any, opts ...option.RequestOption) error {
	return s.e.Put(ctx, fmt.Sprintf("/workflows/%s/actions/%s", workflowID, actionID), body, nil, opts...)
}

// RemoveAction removes a workflow action.
func (s *WorkflowsService) RemoveAction(ctx context.Context, workflowID, actionID string, opts ...option.RequestOption) error {
	return s.e.Delete(ctx, fmt.Sprintf("/workflows/%s/actions/%s", workflowID, actionID), opts...)
}

// AddCondition adds a condition to a workflow.
func (s *WorkflowsService) AddCondition(ctx context.Context, workflowID string, body any, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Post(ctx, "/workflows/"+workflowID+"/conditions", body, &out, opts...)
}

// UpdateCondition updates a workflow condition.
func (s *WorkflowsService) UpdateCondition(ctx context.Context, workflowID, conditionID string, body any, opts ...option.RequestOption) error {
	return s.e.Put(ctx, fmt.Sprintf("/workflows/%s/conditions/%s", workflowID, conditionID), body, nil, opts...)
}

// RemoveCondition removes a workflow condition.
func (s *WorkflowsService) RemoveCondition(ctx context.Context, workflowID, conditionID string, opts ...option.RequestOption) error {
	return s.e.Delete(ctx, fmt.Sprintf("/workflows/%s/conditions/%s", workflowID, conditionID), opts...)
}

// Test sends a synthetic test event through a workflow.
func (s *WorkflowsService) Test(ctx context.Context, workflowID string, body any, opts ...option.RequestOption) error {
	return s.e.Post(ctx, "/workflows/"+workflowID+"/test", body, nil, opts...)
}

// GetEventTypes returns all available workflow event types.
func (s *WorkflowsService) GetEventTypes(ctx context.Context, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/workflows/event-types", &out, opts...)
}

// GetEvent retrieves a workflow event by ID.
func (s *WorkflowsService) GetEvent(ctx context.Context, eventID string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/workflows/events/"+eventID, &out, opts...)
}

// GetActionInvocations retrieves action invocations for a workflow event.
func (s *WorkflowsService) GetActionInvocations(ctx context.Context, eventID string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/workflows/events/"+eventID+"/actions", &out, opts...)
}

// GetSubjectEvents retrieves all events for a subject (e.g. a payment ID).
func (s *WorkflowsService) GetSubjectEvents(ctx context.Context, subjectID string, opts ...option.RequestOption) (map[string]any, error) {
	var out map[string]any
	return out, s.e.Get(ctx, "/workflows/subjects/"+subjectID+"/events", &out, opts...)
}

// ReflowByEvent reflows a single event through all matching workflows.
func (s *WorkflowsService) ReflowByEvent(ctx context.Context, eventID string, opts ...option.RequestOption) error {
	return s.e.Post(ctx, "/workflows/events/"+eventID+"/reflow", nil, nil, opts...)
}

// ReflowByEventAndWorkflow reflows a single event through a specific workflow.
func (s *WorkflowsService) ReflowByEventAndWorkflow(ctx context.Context, eventID, workflowID string, opts ...option.RequestOption) error {
	return s.e.Post(ctx, fmt.Sprintf("/workflows/events/%s/workflow/%s/reflow", eventID, workflowID), nil, nil, opts...)
}

// Reflow reflows multiple events in bulk.
func (s *WorkflowsService) Reflow(ctx context.Context, body any, opts ...option.RequestOption) error {
	return s.e.Post(ctx, "/workflows/events/reflow", body, nil, opts...)
}

// ReflowBySubject reflows all events for a subject.
func (s *WorkflowsService) ReflowBySubject(ctx context.Context, subjectID string, opts ...option.RequestOption) error {
	return s.e.Post(ctx, "/workflows/subjects/"+subjectID+"/reflow", nil, nil, opts...)
}

// ReflowBySubjectAndWorkflow reflows all events for a subject through a specific workflow.
func (s *WorkflowsService) ReflowBySubjectAndWorkflow(ctx context.Context, subjectID, workflowID string, opts ...option.RequestOption) error {
	return s.e.Post(ctx, fmt.Sprintf("/workflows/subjects/%s/workflow/%s/reflow", subjectID, workflowID), nil, nil, opts...)
}
