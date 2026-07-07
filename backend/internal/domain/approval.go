package domain

import (
	"time"

	"github.com/google/uuid"
)

// ApprovalStatus represents the current state of an approval request.
type ApprovalStatus string

const (
	ApprovalStatusPending   ApprovalStatus = "pending"
	ApprovalStatusApproved  ApprovalStatus = "approved"
	ApprovalStatusRejected  ApprovalStatus = "rejected"
	ApprovalStatusExpired   ApprovalStatus = "expired"
	ApprovalStatusDelegated ApprovalStatus = "delegated"
	ApprovalStatusEscalated ApprovalStatus = "escalated"
)

// ApprovalPriority defines urgency levels for approvals.
type ApprovalPriority string

const (
	ApprovalPriorityLow      ApprovalPriority = "low"
	ApprovalPriorityMedium   ApprovalPriority = "medium"
	ApprovalPriorityHigh     ApprovalPriority = "high"
	ApprovalPriorityCritical ApprovalPriority = "critical"
)

// Approval represents a human-in-the-loop approval checkpoint.
type Approval struct {
	ID               uuid.UUID        `json:"id" db:"id"`
	OrganizationID   uuid.UUID        `json:"organization_id" db:"organization_id"`
	WorkflowRunID    uuid.UUID        `json:"workflow_run_id" db:"workflow_run_id"`
	TaskID           uuid.UUID        `json:"task_id" db:"task_id"`
	StepID           string           `json:"step_id" db:"step_id"`
	Title            string           `json:"title" db:"title"`
	Description      string           `json:"description" db:"description"`
	Category         string           `json:"category" db:"category"`
	Priority         ApprovalPriority `json:"priority" db:"priority"`
	Status           ApprovalStatus   `json:"status" db:"status"`
	RequestedAction  string           `json:"requested_action" db:"requested_action"`
	Context          JSONMap          `json:"context" db:"context"`
	RequiredRoles    StringArray      `json:"required_roles" db:"required_roles"`
	RequestedBy      uuid.UUID        `json:"requested_by" db:"requested_by"`
	ReviewedBy       *uuid.UUID       `json:"reviewed_by" db:"reviewed_by"`
	ReviewNote       string           `json:"review_note" db:"review_note"`
	DelegatedTo      *uuid.UUID       `json:"delegated_to" db:"delegated_to"`
	EscalatedTo      *uuid.UUID       `json:"escalated_to" db:"escalated_to"`
	ExpiresAt        *time.Time       `json:"expires_at" db:"expires_at"`
	ReviewedAt       *time.Time       `json:"reviewed_at" db:"reviewed_at"`
	CreatedAt        time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at" db:"updated_at"`
}

// ApprovalPolicy defines when approvals are required.
type ApprovalPolicy struct {
	ID             uuid.UUID   `json:"id" db:"id"`
	OrganizationID uuid.UUID   `json:"organization_id" db:"organization_id"`
	Name           string      `json:"name" db:"name"`
	Description    string      `json:"description" db:"description"`
	Resource       string      `json:"resource" db:"resource"`
	Conditions     JSONMap     `json:"conditions" db:"conditions"`
	RequiredRoles  StringArray `json:"required_roles" db:"required_roles"`
	MinApprovals   int         `json:"min_approvals" db:"min_approvals"`
	TimeoutMinutes int         `json:"timeout_minutes" db:"timeout_minutes"`
	AutoEscalate   bool        `json:"auto_escalate" db:"auto_escalate"`
	EscalateAfter  int         `json:"escalate_after_minutes" db:"escalate_after_minutes"`
	IsActive       bool        `json:"is_active" db:"is_active"`
	CreatedAt      time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time   `json:"updated_at" db:"updated_at"`
}

// ApprovalRepository defines data access for approvals.
type ApprovalRepository interface {
	Create(approval *Approval) error
	GetByID(id uuid.UUID) (*Approval, error)
	Update(approval *Approval) error
	List(filter ListFilter) ([]*Approval, int64, error)
	ListPending(orgID uuid.UUID) ([]*Approval, error)
	ListByWorkflowRun(runID uuid.UUID) ([]*Approval, error)
	GetPendingCount(orgID uuid.UUID) (int64, error)
	CreatePolicy(policy *ApprovalPolicy) error
	GetPolicyByID(id uuid.UUID) (*ApprovalPolicy, error)
	ListPolicies(orgID uuid.UUID) ([]*ApprovalPolicy, error)
	UpdatePolicy(policy *ApprovalPolicy) error
	DeletePolicy(id uuid.UUID) error
}
