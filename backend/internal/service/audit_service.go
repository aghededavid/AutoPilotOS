package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/autopilot-ai/autopilot/internal/domain"
)

// AuditService handles writing audit logs.
type AuditService struct {
	auditRepo domain.AuditLogRepository
}

// NewAuditService creates a new AuditService.
func NewAuditService(auditRepo domain.AuditLogRepository) *AuditService {
	return &AuditService{
		auditRepo: auditRepo,
	}
}

// Log records a new audit event.
func (s *AuditService) Log(ctx context.Context, log *domain.AuditLog) error {
	// Simple validation
	if log.OrganizationID == uuid.Nil {
		return fmt.Errorf("organization_id is required")
	}
	if log.Action == "" {
		return fmt.Errorf("action is required")
	}
	if log.Resource == "" {
		return fmt.Errorf("resource is required")
	}

	return s.auditRepo.Create(log)
}

// List retrieves paginated audit logs.
func (s *AuditService) List(ctx context.Context, filter domain.ListFilter) ([]*domain.AuditLog, int64, error) {
	return s.auditRepo.List(filter)
}
