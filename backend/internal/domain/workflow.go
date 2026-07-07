package domain

import (
	"time"

	"github.com/google/uuid"
)

// WorkflowStatus represents the current state of a workflow definition.
type WorkflowStatus string

const (
	WorkflowStatusDraft    WorkflowStatus = "draft"
	WorkflowStatusActive   WorkflowStatus = "active"
	WorkflowStatusArchived WorkflowStatus = "archived"
)

// WorkflowTriggerType defines how a workflow can be started.
type WorkflowTriggerType string

const (
	TriggerManual   WorkflowTriggerType = "manual"
	TriggerWebhook  WorkflowTriggerType = "webhook"
	TriggerSchedule WorkflowTriggerType = "schedule"
	TriggerEvent    WorkflowTriggerType = "event"
	TriggerAPI      WorkflowTriggerType = "api"
	TriggerAgent    WorkflowTriggerType = "agent"
)

// Workflow represents a configurable workflow definition.
type Workflow struct {
	ID             uuid.UUID           `json:"id" db:"id"`
	OrganizationID uuid.UUID           `json:"organization_id" db:"organization_id"`
	Name           string              `json:"name" db:"name"`
	Description    string              `json:"description" db:"description"`
	Category       string              `json:"category" db:"category"`
	Version        int                 `json:"version" db:"version"`
	Status         WorkflowStatus      `json:"status" db:"status"`
	TriggerType    WorkflowTriggerType `json:"trigger_type" db:"trigger_type"`
	TriggerConfig  JSONMap             `json:"trigger_config" db:"trigger_config"`
	Steps          JSONArray           `json:"steps" db:"steps"`
	Variables      JSONMap             `json:"variables" db:"variables"`
	RetryPolicy    JSONMap             `json:"retry_policy" db:"retry_policy"`
	TimeoutSeconds int                 `json:"timeout_seconds" db:"timeout_seconds"`
	Tags           StringArray         `json:"tags" db:"tags"`
	CreatedBy      uuid.UUID           `json:"created_by" db:"created_by"`
	CreatedAt      time.Time           `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time           `json:"updated_at" db:"updated_at"`
	DeletedAt      *time.Time          `json:"deleted_at,omitempty" db:"deleted_at"`
}

// WorkflowStep defines a single step within a workflow.
type WorkflowStep struct {
	ID              string         `json:"id"`
	Name            string         `json:"name"`
	Type            string         `json:"type"`
	Description     string         `json:"description"`
	ToolID          string         `json:"tool_id,omitempty"`
	AgentPrompt     string         `json:"agent_prompt,omitempty"`
	InputMapping    map[string]string `json:"input_mapping,omitempty"`
	OutputMapping   map[string]string `json:"output_mapping,omitempty"`
	Condition       string         `json:"condition,omitempty"`
	DependsOn       []string       `json:"depends_on,omitempty"`
	RequiresApproval bool          `json:"requires_approval"`
	ApprovalRoles   []string       `json:"approval_roles,omitempty"`
	RetryPolicy     *RetryPolicy   `json:"retry_policy,omitempty"`
	TimeoutSeconds  int            `json:"timeout_seconds,omitempty"`
	OnFailure       string         `json:"on_failure,omitempty"`
	Compensation    string         `json:"compensation,omitempty"`
}

// RetryPolicy defines retry behavior for workflow steps.
type RetryPolicy struct {
	MaxRetries      int     `json:"max_retries"`
	InitialInterval int     `json:"initial_interval_ms"`
	BackoffFactor   float64 `json:"backoff_factor"`
	MaxInterval     int     `json:"max_interval_ms"`
}

// WorkflowRepository defines the data access interface for workflows.
type WorkflowRepository interface {
	Create(wf *Workflow) error
	GetByID(id uuid.UUID) (*Workflow, error)
	Update(wf *Workflow) error
	Delete(id uuid.UUID) error
	List(filter ListFilter) ([]*Workflow, int64, error)
	ListByCategory(orgID uuid.UUID, category string) ([]*Workflow, error)
	GetActiveVersion(orgID uuid.UUID, name string) (*Workflow, error)
}
