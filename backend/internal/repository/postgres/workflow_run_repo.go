package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/autopilot-ai/autopilot/internal/domain"
	appErr "github.com/autopilot-ai/autopilot/pkg/errors"
)

// WorkflowRunRepository implements domain.WorkflowRunRepository.
type WorkflowRunRepository struct {
	db DBTX
}

// NewWorkflowRunRepository creates a new WorkflowRunRepository.
func NewWorkflowRunRepository(db DBTX) *WorkflowRunRepository {
	return &WorkflowRunRepository{db: db}
}

// CreateRun inserts a new workflow run.
func (r *WorkflowRunRepository) CreateRun(run *domain.WorkflowRun) error {
	query := `
		INSERT INTO workflow_runs (
			workflow_id, organization_id, status, trigger_type, input, output, 
			context, temporal_run_id, temporal_wf_id, current_step, total_steps, 
			completed_steps, tokens_used, estimated_cost_usd, triggered_by
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15
		) RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(context.Background(), query,
		run.WorkflowID, run.OrganizationID, run.Status, run.TriggerType, run.Input, run.Output,
		run.Context, run.TemporalRunID, run.TemporalWfID, run.CurrentStep, run.TotalSteps,
		run.CompletedSteps, run.TokensUsed, run.EstimatedCostUSD, run.TriggeredBy,
	).Scan(&run.ID, &run.CreatedAt, &run.UpdatedAt)

	if err != nil {
		return fmt.Errorf("postgres: failed to create workflow run: %w", err)
	}

	return nil
}

// GetRunByID retrieves a workflow run by ID.
func (r *WorkflowRunRepository) GetRunByID(id uuid.UUID) (*domain.WorkflowRun, error) {
	query := `
		SELECT 
			id, workflow_id, organization_id, status, trigger_type, input, output, 
			context, error, temporal_run_id, temporal_wf_id, current_step, total_steps, 
			completed_steps, tokens_used, estimated_cost_usd, started_at, completed_at, 
			triggered_by, created_at, updated_at
		FROM workflow_runs 
		WHERE id = $1
	`

	var run domain.WorkflowRun
	err := r.db.QueryRow(context.Background(), query, id).Scan(
		&run.ID, &run.WorkflowID, &run.OrganizationID, &run.Status, &run.TriggerType, &run.Input, &run.Output,
		&run.Context, &run.Error, &run.TemporalRunID, &run.TemporalWfID, &run.CurrentStep, &run.TotalSteps,
		&run.CompletedSteps, &run.TokensUsed, &run.EstimatedCostUSD, &run.StartedAt, &run.CompletedAt,
		&run.TriggeredBy, &run.CreatedAt, &run.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, appErr.NewNotFound("Workflow Run")
		}
		return nil, fmt.Errorf("postgres: failed to get workflow run: %w", err)
	}

	return &run, nil
}

// UpdateRun modifies an existing workflow run.
func (r *WorkflowRunRepository) UpdateRun(run *domain.WorkflowRun) error {
	query := `
		UPDATE workflow_runs 
		SET 
			status = $1, output = $2, context = $3, error = $4, 
			temporal_run_id = $5, temporal_wf_id = $6, current_step = $7, 
			completed_steps = $8, tokens_used = $9, estimated_cost_usd = $10, 
			started_at = $11, completed_at = $12, updated_at = NOW()
		WHERE id = $13
		RETURNING updated_at
	`

	err := r.db.QueryRow(context.Background(), query,
		run.Status, run.Output, run.Context, run.Error,
		run.TemporalRunID, run.TemporalWfID, run.CurrentStep,
		run.CompletedSteps, run.TokensUsed, run.EstimatedCostUSD,
		run.StartedAt, run.CompletedAt, run.ID,
	).Scan(&run.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return appErr.NewNotFound("Workflow Run")
		}
		return fmt.Errorf("postgres: failed to update workflow run: %w", err)
	}

	return nil
}

// ListRuns retrieves a paginated list of workflow runs.
func (r *WorkflowRunRepository) ListRuns(filter domain.ListFilter) ([]*domain.WorkflowRun, int64, error) {
	ctx := context.Background()
	
	baseQuery := `FROM workflow_runs WHERE 1=1`
	var args []interface{}
	argCounter := 1

	if filter.OrgID != "" {
		baseQuery += fmt.Sprintf(" AND organization_id = $%d", argCounter)
		args = append(args, filter.OrgID)
		argCounter++
	}

	if filter.Search != "" {
		baseQuery += fmt.Sprintf(" AND status = $%d", argCounter)
		args = append(args, filter.Search)
		argCounter++
	}

	// Count query
	countQuery := "SELECT COUNT(*) " + baseQuery
	var total int64
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("postgres: failed to count workflow runs: %w", err)
	}

	// Select query
	selectQuery := fmt.Sprintf(`
		SELECT 
			id, workflow_id, organization_id, status, trigger_type, input, output, 
			context, error, temporal_run_id, temporal_wf_id, current_step, total_steps, 
			completed_steps, tokens_used, estimated_cost_usd, started_at, completed_at, 
			triggered_by, created_at, updated_at
		%s
		ORDER BY created_at DESC
	`, baseQuery)

	selectQuery = buildPaginationQuery(selectQuery, filter.Offset(), filter.Limit())

	rows, err := r.db.Query(ctx, selectQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("postgres: failed to query workflow runs: %w", err)
	}
	defer rows.Close()

	var runs []*domain.WorkflowRun
	for rows.Next() {
		run := &domain.WorkflowRun{}
		err := rows.Scan(
			&run.ID, &run.WorkflowID, &run.OrganizationID, &run.Status, &run.TriggerType, &run.Input, &run.Output,
			&run.Context, &run.Error, &run.TemporalRunID, &run.TemporalWfID, &run.CurrentStep, &run.TotalSteps,
			&run.CompletedSteps, &run.TokensUsed, &run.EstimatedCostUSD, &run.StartedAt, &run.CompletedAt,
			&run.TriggeredBy, &run.CreatedAt, &run.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("postgres: failed to scan workflow run row: %w", err)
		}
		runs = append(runs, run)
	}

	return runs, total, nil
}

// ListRunsByWorkflow retrieves a paginated list of runs for a specific workflow.
func (r *WorkflowRunRepository) ListRunsByWorkflow(workflowID uuid.UUID, filter domain.ListFilter) ([]*domain.WorkflowRun, int64, error) {
	ctx := context.Background()
	
	baseQuery := `FROM workflow_runs WHERE workflow_id = $1`
	args := []interface{}{workflowID}
	argCounter := 2

	if filter.Search != "" {
		baseQuery += fmt.Sprintf(" AND status = $%d", argCounter)
		args = append(args, filter.Search)
		argCounter++
	}

	countQuery := "SELECT COUNT(*) " + baseQuery
	var total int64
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("postgres: failed to count workflow runs: %w", err)
	}

	selectQuery := fmt.Sprintf(`
		SELECT 
			id, workflow_id, organization_id, status, trigger_type, input, output, 
			context, error, temporal_run_id, temporal_wf_id, current_step, total_steps, 
			completed_steps, tokens_used, estimated_cost_usd, started_at, completed_at, 
			triggered_by, created_at, updated_at
		%s
		ORDER BY created_at DESC
	`, baseQuery)

	selectQuery = buildPaginationQuery(selectQuery, filter.Offset(), filter.Limit())

	rows, err := r.db.Query(ctx, selectQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("postgres: failed to query workflow runs: %w", err)
	}
	defer rows.Close()

	var runs []*domain.WorkflowRun
	for rows.Next() {
		run := &domain.WorkflowRun{}
		err := rows.Scan(
			&run.ID, &run.WorkflowID, &run.OrganizationID, &run.Status, &run.TriggerType, &run.Input, &run.Output,
			&run.Context, &run.Error, &run.TemporalRunID, &run.TemporalWfID, &run.CurrentStep, &run.TotalSteps,
			&run.CompletedSteps, &run.TokensUsed, &run.EstimatedCostUSD, &run.StartedAt, &run.CompletedAt,
			&run.TriggeredBy, &run.CreatedAt, &run.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("postgres: failed to scan workflow run row: %w", err)
		}
		runs = append(runs, run)
	}

	return runs, total, nil
}

// GetRunStats retrieves execution statistics for a dashboard.
func (r *WorkflowRunRepository) GetRunStats(orgID uuid.UUID) (*domain.RunStats, error) {
	query := `
		SELECT 
			COUNT(*) as total_runs,
			SUM(CASE WHEN status = 'completed' THEN 1 ELSE 0 END) as completed_runs,
			SUM(CASE WHEN status IN ('failed', 'timed_out', 'cancelled') THEN 1 ELSE 0 END) as failed_runs,
			SUM(CASE WHEN status IN ('pending', 'waiting_approval') THEN 1 ELSE 0 END) as pending_runs,
			SUM(CASE WHEN status = 'running' THEN 1 ELSE 0 END) as running_runs,
			COALESCE(AVG(EXTRACT(EPOCH FROM (completed_at - started_at)) * 1000) FILTER (WHERE status = 'completed'), 0) as avg_duration_ms,
			COALESCE(SUM(tokens_used), 0) as total_tokens,
			COALESCE(SUM(estimated_cost_usd), 0) as total_cost_usd
		FROM workflow_runs
		WHERE organization_id = $1
	`

	var stats domain.RunStats
	err := r.db.QueryRow(context.Background(), query, orgID).Scan(
		&stats.TotalRuns, &stats.CompletedRuns, &stats.FailedRuns, 
		&stats.PendingRuns, &stats.RunningRuns, &stats.AvgDurationMs,
		&stats.TotalTokens, &stats.TotalCostUSD,
	)

	if err != nil {
		return nil, fmt.Errorf("postgres: failed to get workflow run stats: %w", err)
	}

	if stats.TotalRuns > 0 {
		stats.SuccessRate = float64(stats.CompletedRuns) / float64(stats.TotalRuns) * 100
	}

	return &stats, nil
}

// CreateTask records a new task.
func (r *WorkflowRunRepository) CreateTask(task *domain.Task) error {
	query := `
		INSERT INTO tasks (
			workflow_run_id, step_id, name, type, status, input, output, 
			error, tool_name, agent_response, retries, max_retries, 
			duration_ms, tokens_used, started_at, completed_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16
		) RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(context.Background(), query,
		task.WorkflowRunID, task.StepID, task.Name, task.Type, task.Status, task.Input, task.Output,
		task.Error, task.ToolName, task.AgentResponse, task.Retries, task.MaxRetries,
		task.DurationMs, task.TokensUsed, task.StartedAt, task.CompletedAt,
	).Scan(&task.ID, &task.CreatedAt, &task.UpdatedAt)

	if err != nil {
		return fmt.Errorf("postgres: failed to create task: %w", err)
	}

	return nil
}

// GetTaskByID retrieves a task by ID.
func (r *WorkflowRunRepository) GetTaskByID(id uuid.UUID) (*domain.Task, error) {
	query := `
		SELECT 
			id, workflow_run_id, step_id, name, type, status, input, output, 
			error, tool_name, agent_response, retries, max_retries, 
			duration_ms, tokens_used, started_at, completed_at, created_at, updated_at
		FROM tasks 
		WHERE id = $1
	`

	var task domain.Task
	err := r.db.QueryRow(context.Background(), query, id).Scan(
		&task.ID, &task.WorkflowRunID, &task.StepID, &task.Name, &task.Type, &task.Status, &task.Input, &task.Output,
		&task.Error, &task.ToolName, &task.AgentResponse, &task.Retries, &task.MaxRetries,
		&task.DurationMs, &task.TokensUsed, &task.StartedAt, &task.CompletedAt, &task.CreatedAt, &task.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, appErr.NewNotFound("Task")
		}
		return nil, fmt.Errorf("postgres: failed to get task: %w", err)
	}

	return &task, nil
}

// UpdateTask modifies an existing task.
func (r *WorkflowRunRepository) UpdateTask(task *domain.Task) error {
	query := `
		UPDATE tasks 
		SET 
			status = $1, output = $2, error = $3, tool_name = $4, agent_response = $5, 
			retries = $6, duration_ms = $7, tokens_used = $8, 
			started_at = $9, completed_at = $10, updated_at = NOW()
		WHERE id = $11
		RETURNING updated_at
	`

	err := r.db.QueryRow(context.Background(), query,
		task.Status, task.Output, task.Error, task.ToolName, task.AgentResponse,
		task.Retries, task.DurationMs, task.TokensUsed,
		task.StartedAt, task.CompletedAt, task.ID,
	).Scan(&task.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return appErr.NewNotFound("Task")
		}
		return fmt.Errorf("postgres: failed to update task: %w", err)
	}

	return nil
}

// ListTasksByRun retrieves all tasks for a given workflow run.
func (r *WorkflowRunRepository) ListTasksByRun(runID uuid.UUID) ([]*domain.Task, error) {
	query := `
		SELECT 
			id, workflow_run_id, step_id, name, type, status, input, output, 
			error, tool_name, agent_response, retries, max_retries, 
			duration_ms, tokens_used, started_at, completed_at, created_at, updated_at
		FROM tasks 
		WHERE workflow_run_id = $1
		ORDER BY created_at ASC
	`

	rows, err := r.db.Query(context.Background(), query, runID)
	if err != nil {
		return nil, fmt.Errorf("postgres: failed to query tasks: %w", err)
	}
	defer rows.Close()

	var tasks []*domain.Task
	for rows.Next() {
		task := &domain.Task{}
		err := rows.Scan(
			&task.ID, &task.WorkflowRunID, &task.StepID, &task.Name, &task.Type, &task.Status, &task.Input, &task.Output,
			&task.Error, &task.ToolName, &task.AgentResponse, &task.Retries, &task.MaxRetries,
			&task.DurationMs, &task.TokensUsed, &task.StartedAt, &task.CompletedAt, &task.CreatedAt, &task.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("postgres: failed to scan task row: %w", err)
		}
		tasks = append(tasks, task)
	}

	return tasks, nil
}
