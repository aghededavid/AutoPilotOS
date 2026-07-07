package domain

import (
	"time"

	"github.com/google/uuid"
)

// AuditAction categorizes the type of audited operation.
type AuditAction string

const (
	AuditActionCreate   AuditAction = "create"
	AuditActionRead     AuditAction = "read"
	AuditActionUpdate   AuditAction = "update"
	AuditActionDelete   AuditAction = "delete"
	AuditActionExecute  AuditAction = "execute"
	AuditActionApprove  AuditAction = "approve"
	AuditActionReject   AuditAction = "reject"
	AuditActionLogin    AuditAction = "login"
	AuditActionLogout   AuditAction = "logout"
	AuditActionExport   AuditAction = "export"
	AuditActionEscalate AuditAction = "escalate"
)

// AuditLog records every significant action in the system for compliance.
type AuditLog struct {
	ID             uuid.UUID   `json:"id" db:"id"`
	OrganizationID uuid.UUID   `json:"organization_id" db:"organization_id"`
	ActorID        uuid.UUID   `json:"actor_id" db:"actor_id"`
	ActorEmail     string      `json:"actor_email" db:"actor_email"`
	ActorType      string      `json:"actor_type" db:"actor_type"`
	Action         AuditAction `json:"action" db:"action"`
	Resource       string      `json:"resource" db:"resource"`
	ResourceID     string      `json:"resource_id" db:"resource_id"`
	Description    string      `json:"description" db:"description"`
	OldValue       JSONMap     `json:"old_value,omitempty" db:"old_value"`
	NewValue       JSONMap     `json:"new_value,omitempty" db:"new_value"`
	IPAddress      string      `json:"ip_address" db:"ip_address"`
	UserAgent      string      `json:"user_agent" db:"user_agent"`
	RequestID      string      `json:"request_id" db:"request_id"`
	Status         string      `json:"status" db:"status"`
	CreatedAt      time.Time   `json:"created_at" db:"created_at"`
}

// AuditLogRepository defines data access for audit logs.
type AuditLogRepository interface {
	Create(log *AuditLog) error
	List(filter ListFilter) ([]*AuditLog, int64, error)
	ListByResource(resource string, resourceID string) ([]*AuditLog, error)
	ListByActor(actorID uuid.UUID, filter ListFilter) ([]*AuditLog, int64, error)
	GetStats(orgID uuid.UUID) (map[string]interface{}, error)
}
