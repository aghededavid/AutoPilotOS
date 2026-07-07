package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/autopilot-ai/autopilot/internal/domain"
)

// ApprovalService handles human-in-the-loop approvals.
type ApprovalService struct {
	approvalRepo domain.ApprovalRepository
}

// NewApprovalService creates a new ApprovalService.
func NewApprovalService(approvalRepo domain.ApprovalRepository) *ApprovalService {
	return &ApprovalService{
		approvalRepo: approvalRepo,
	}
}

// CreateApproval creates a new approval request.
func (s *ApprovalService) CreateApproval(ctx context.Context, approval *domain.Approval) error {
	approval.Status = domain.ApprovalStatusPending
	return s.approvalRepo.Create(approval)
}

// GetApproval retrieves an approval by ID.
func (s *ApprovalService) GetApproval(ctx context.Context, id uuid.UUID) (*domain.Approval, error) {
	return s.approvalRepo.GetByID(id)
}

// Approve approves a pending request.
func (s *ApprovalService) Approve(ctx context.Context, id, userID uuid.UUID, note string) error {
	approval, err := s.approvalRepo.GetByID(id)
	if err != nil {
		return err
	}

	approval.Status = domain.ApprovalStatusApproved
	approval.ReviewedBy = &userID
	approval.ReviewNote = note
	
	// Set reviewed_at using DB triggers or explicit NOW() in repo

	return s.approvalRepo.Update(approval)
}

// Reject rejects a pending request.
func (s *ApprovalService) Reject(ctx context.Context, id, userID uuid.UUID, note string) error {
	approval, err := s.approvalRepo.GetByID(id)
	if err != nil {
		return err
	}

	approval.Status = domain.ApprovalStatusRejected
	approval.ReviewedBy = &userID
	approval.ReviewNote = note

	return s.approvalRepo.Update(approval)
}

// ListApprovals retrieves a paginated list of approvals.
func (s *ApprovalService) ListApprovals(ctx context.Context, filter domain.ListFilter) ([]*domain.Approval, int64, error) {
	return s.approvalRepo.List(filter)
}

// ListPending retrieves all pending approvals for an organization.
func (s *ApprovalService) ListPending(ctx context.Context, orgID uuid.UUID) ([]*domain.Approval, error) {
	return s.approvalRepo.ListPending(orgID)
}
