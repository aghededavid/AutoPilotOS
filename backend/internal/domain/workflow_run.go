package domain

import (
	"time"

	"github.com/google/uuid"
)

// WorkflowRunStatus represents the execution state of a workflow run.
type WorkflowRunStatus string

const (
	RunStatusPending    WorkflowRunStatus = "pending"
	RunStatusRunning    WorkflowRunStatus = "running"
	RunStatusPaused     WorkflowRunStatus = "paused"
	RunStatusWaiting    WorkflowRunStatus = "waiting_approval"
	RunStatusCompleted  WorkflowRunStatus = "completed"
	RunStatusFailed     WorkflowRunStatus = "failed"
	RunStatusCancelled  WorkflowRunStatus = "cancelled"
	RunStatusTimedOut   WorkflowRunStatus = "timed_out"
	RunStatusRolledBack WorkflowRunStatus = "rolled_back"
)

// WorkflowRun represents a single execution of a workflow.
type WorkflowRun struct {
	ID               uuid.UUID         `json:"id" db:"id"`
	WorkflowID       uuid.UUID         `json:"workflow_id" db:"workflow_id"`
	OrganizationID   uuid.UUID         `json:"organization_id" db:"organization_id"`
	Status           WorkflowRunStatus `json:"status" db:"status"`
	TriggerType      string            `json:"trigger_type" db:"trigger_type"`
	Input            JSONMap           `json:"input" db:"input"`
	Output           JSONMap           `json:"output" db:"output"`
	Context          JSONMap           `json:"context" db:"context"`
	Error            string            `json:"error,omitempty" db:"error"`
	TemporalRunID    string            `json:"temporal_run_id" db:"temporal_run_id"`
	TemporalWfID     string            `json:"temporal_wf_id" db:"temporal_wf_id"`
	CurrentStep      string            `json:"current_step" db:"current_step"`
	TotalSteps       int               `json:"total_steps" db:"total_steps"`
	CompletedSteps   int               `json:"completed_steps" db:"completed_steps"`
	TokensUsed       int               `json:"tokens_used" db:"tokens_used"`
	EstimatedCostUSD float64           `json:"estimated_cost_usd" db:"estimated_cost_usd"`
	StartedAt        *time.Time        `json:"started_at" db:"started_at"`
	CompletedAt      *time.Time        `json:"completed_at" db:"completed_at"`
	TriggeredBy      uuid.UUID         `json:"triggered_by" db:"triggered_by"`
	CreatedAt        time.Time         `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at" db:"updated_at"`

	// Relationships
	Workflow *Workflow `json:"workflow,omitempty" db:"-"`
	Tasks    []*Task   `json:"tasks,omitempty" db:"-"`
}

// TaskStatus represents the execution state of a single task.
type TaskStatus string

const (
	TaskStatusPending   TaskStatus = "pending"
	TaskStatusRunning   TaskStatus = "running"
	TaskStatusCompleted TaskStatus = "completed"
	TaskStatusFailed    TaskStatus = "failed"
	TaskStatusSkipped   TaskStatus = "skipped"
	TaskStatusCancelled TaskStatus = "cancelled"
	TaskStatusWaiting   TaskStatus = "waiting_approval"
)

// Task represents a single unit of work within a workflow run.
type Task struct {
	ID            uuid.UUID  `json:"id" db:"id"`
	WorkflowRunID uuid.UUID  `json:"workflow_run_id" db:"workflow_run_id"`
	StepID        string     `json:"step_id" db:"step_id"`
	Name          string     `json:"name" db:"name"`
	Type          string     `json:"type" db:"type"`
	Status        TaskStatus `json:"status" db:"status"`
	Input         JSONMap    `json:"input" db:"input"`
	Output        JSONMap    `json:"output" db:"output"`
	Error         string     `json:"error,omitempty" db:"error"`
	ToolName      string     `json:"tool_name" db:"tool_name"`
	AgentResponse string     `json:"agent_response" db:"agent_response"`
	Retries       int        `json:"retries" db:"retries"`
	MaxRetries    int        `json:"max_retries" db:"max_retries"`
	DurationMs    int64      `json:"duration_ms" db:"duration_ms"`
	TokensUsed    int        `json:"tokens_used" db:"tokens_used"`
	StartedAt     *time.Time `json:"started_at" db:"started_at"`
	CompletedAt   *time.Time `json:"completed_at" db:"completed_at"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at" db:"updated_at"`
}

// WorkflowRunRepository defines the data access interface for workflow runs and tasks.
type WorkflowRunRepository interface {
	CreateRun(run *WorkflowRun) error
	GetRunByID(id uuid.UUID) (*WorkflowRun, error)
	UpdateRun(run *WorkflowRun) error
	ListRuns(filter ListFilter) ([]*WorkflowRun, int64, error)
	ListRunsByWorkflow(workflowID uuid.UUID, filter ListFilter) ([]*WorkflowRun, int64, error)
	GetRunStats(orgID uuid.UUID) (*RunStats, error)
	CreateTask(task *Task) error
	GetTaskByID(id uuid.UUID) (*Task, error)
	UpdateTask(task *Task) error
	ListTasksByRun(runID uuid.UUID) ([]*Task, error)
}

// RunStats holds aggregate statistics for workflow runs.
type RunStats struct {
	TotalRuns      int64   `json:"total_runs"`
	CompletedRuns  int64   `json:"completed_runs"`
	FailedRuns     int64   `json:"failed_runs"`
	PendingRuns    int64   `json:"pending_runs"`
	RunningRuns    int64   `json:"running_runs"`
	AvgDurationMs  float64 `json:"avg_duration_ms"`
	TotalTokens    int64   `json:"total_tokens"`
	TotalCostUSD   float64 `json:"total_cost_usd"`
	SuccessRate    float64 `json:"success_rate"`
}
