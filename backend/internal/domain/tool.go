package domain

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// ToolCategory groups tools by their integration domain.
type ToolCategory string

const (
	ToolCategoryComm       ToolCategory = "communication"
	ToolCategoryDevOps     ToolCategory = "devops"
	ToolCategoryPM         ToolCategory = "project_management"
	ToolCategoryCloud      ToolCategory = "cloud"
	ToolCategoryCRM        ToolCategory = "crm"
	ToolCategoryERP        ToolCategory = "erp"
	ToolCategoryData       ToolCategory = "data"
	ToolCategoryFilesystem ToolCategory = "filesystem"
	ToolCategoryCustom     ToolCategory = "custom"
)

// ToolStatus indicates whether a tool is available for use.
type ToolStatus string

const (
	ToolStatusActive   ToolStatus = "active"
	ToolStatusInactive ToolStatus = "inactive"
	ToolStatusError    ToolStatus = "error"
)

// Tool represents a registered external integration or capability.
type Tool struct {
	ID              uuid.UUID    `json:"id" db:"id"`
	OrganizationID  uuid.UUID    `json:"organization_id" db:"organization_id"`
	Name            string       `json:"name" db:"name"`
	DisplayName     string       `json:"display_name" db:"display_name"`
	Description     string       `json:"description" db:"description"`
	Category        ToolCategory `json:"category" db:"category"`
	Version         string       `json:"version" db:"version"`
	Status          ToolStatus   `json:"status" db:"status"`
	InputSchema     JSONMap      `json:"input_schema" db:"input_schema"`
	OutputSchema    JSONMap      `json:"output_schema" db:"output_schema"`
	Configuration   JSONMap      `json:"configuration" db:"configuration"`
	RequiredSecrets StringArray  `json:"required_secrets" db:"required_secrets"`
	Permissions     StringArray  `json:"permissions" db:"permissions"`
	RateLimit       int          `json:"rate_limit" db:"rate_limit"`
	TimeoutSeconds  int          `json:"timeout_seconds" db:"timeout_seconds"`
	IsBuiltIn       bool         `json:"is_built_in" db:"is_built_in"`
	CreatedAt       time.Time    `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time    `json:"updated_at" db:"updated_at"`
}

// ToolExecutor is the interface that all tools must implement.
type ToolExecutor interface {
	Name() string
	Description() string
	Category() ToolCategory
	InputSchema() json.RawMessage
	Execute(ctx context.Context, input map[string]interface{}) (*ToolResult, error)
	Validate(input map[string]interface{}) error
	RequiredPermissions() []string
	Health(ctx context.Context) error
}

// ToolResult encapsulates the output of a tool execution.
type ToolResult struct {
	Success    bool                   `json:"success"`
	Data       map[string]interface{} `json:"data,omitempty"`
	Error      string                 `json:"error,omitempty"`
	DurationMs int64                  `json:"duration_ms"`
	Metadata   map[string]string      `json:"metadata,omitempty"`
}

// Execution records a single tool invocation.
type Execution struct {
	ID             uuid.UUID  `json:"id" db:"id"`
	OrganizationID uuid.UUID  `json:"organization_id" db:"organization_id"`
	WorkflowRunID  *uuid.UUID `json:"workflow_run_id" db:"workflow_run_id"`
	TaskID         *uuid.UUID `json:"task_id" db:"task_id"`
	ToolID         uuid.UUID  `json:"tool_id" db:"tool_id"`
	ToolName       string     `json:"tool_name" db:"tool_name"`
	Status         string     `json:"status" db:"status"`
	Input          JSONMap    `json:"input" db:"input"`
	Output         JSONMap    `json:"output" db:"output"`
	Error          string     `json:"error,omitempty" db:"error"`
	DurationMs     int64      `json:"duration_ms" db:"duration_ms"`
	TokensUsed     int        `json:"tokens_used" db:"tokens_used"`
	ExecutedBy     uuid.UUID  `json:"executed_by" db:"executed_by"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
}

// ToolRepository defines data access for tools and executions.
type ToolRepository interface {
	CreateTool(tool *Tool) error
	GetToolByID(id uuid.UUID) (*Tool, error)
	GetToolByName(orgID uuid.UUID, name string) (*Tool, error)
	UpdateTool(tool *Tool) error
	DeleteTool(id uuid.UUID) error
	ListTools(filter ListFilter) ([]*Tool, int64, error)
	ListToolsByCategory(orgID uuid.UUID, category ToolCategory) ([]*Tool, error)
	CreateExecution(exec *Execution) error
	GetExecutionByID(id uuid.UUID) (*Execution, error)
	ListExecutions(filter ListFilter) ([]*Execution, int64, error)
	GetToolStats(orgID uuid.UUID) (map[string]interface{}, error)
}
