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

// ToolRepository implements domain.ToolRepository.
type ToolRepository struct {
	db DBTX
}

// NewToolRepository creates a new ToolRepository.
func NewToolRepository(db DBTX) *ToolRepository {
	return &ToolRepository{db: db}
}

// CreateTool inserts a new tool definition.
func (r *ToolRepository) CreateTool(tool *domain.Tool) error {
	query := `
		INSERT INTO tools (
			organization_id, name, display_name, description, category, version, status, 
			input_schema, output_schema, configuration, required_secrets, permissions, 
			rate_limit, timeout_seconds, is_built_in
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15
		) RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(context.Background(), query,
		tool.OrganizationID, tool.Name, tool.DisplayName, tool.Description, tool.Category, tool.Version, tool.Status,
		tool.InputSchema, tool.OutputSchema, tool.Configuration, tool.RequiredSecrets, tool.Permissions,
		tool.RateLimit, tool.TimeoutSeconds, tool.IsBuiltIn,
	).Scan(&tool.ID, &tool.CreatedAt, &tool.UpdatedAt)

	if err != nil {
		if IsUniqueViolation(err) {
			return appErr.NewConflict(fmt.Sprintf("Tool with name '%s' already exists in this organization", tool.Name))
		}
		return fmt.Errorf("postgres: failed to create tool: %w", err)
	}

	return nil
}

// GetToolByID retrieves a tool by ID.
func (r *ToolRepository) GetToolByID(id uuid.UUID) (*domain.Tool, error) {
	query := `
		SELECT 
			id, organization_id, name, display_name, description, category, version, status, 
			input_schema, output_schema, configuration, required_secrets, permissions, 
			rate_limit, timeout_seconds, is_built_in, created_at, updated_at
		FROM tools 
		WHERE id = $1
	`

	var tool domain.Tool
	err := r.db.QueryRow(context.Background(), query, id).Scan(
		&tool.ID, &tool.OrganizationID, &tool.Name, &tool.DisplayName, &tool.Description, &tool.Category, &tool.Version, &tool.Status,
		&tool.InputSchema, &tool.OutputSchema, &tool.Configuration, &tool.RequiredSecrets, &tool.Permissions,
		&tool.RateLimit, &tool.TimeoutSeconds, &tool.IsBuiltIn, &tool.CreatedAt, &tool.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, appErr.NewNotFound("Tool")
		}
		return nil, fmt.Errorf("postgres: failed to get tool by id: %w", err)
	}

	return &tool, nil
}

// GetToolByName retrieves a tool by name within an organization.
func (r *ToolRepository) GetToolByName(orgID uuid.UUID, name string) (*domain.Tool, error) {
	query := `
		SELECT 
			id, organization_id, name, display_name, description, category, version, status, 
			input_schema, output_schema, configuration, required_secrets, permissions, 
			rate_limit, timeout_seconds, is_built_in, created_at, updated_at
		FROM tools 
		WHERE organization_id = $1 AND name = $2
	`

	var tool domain.Tool
	err := r.db.QueryRow(context.Background(), query, orgID, name).Scan(
		&tool.ID, &tool.OrganizationID, &tool.Name, &tool.DisplayName, &tool.Description, &tool.Category, &tool.Version, &tool.Status,
		&tool.InputSchema, &tool.OutputSchema, &tool.Configuration, &tool.RequiredSecrets, &tool.Permissions,
		&tool.RateLimit, &tool.TimeoutSeconds, &tool.IsBuiltIn, &tool.CreatedAt, &tool.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, appErr.NewNotFound(fmt.Sprintf("Tool '%s'", name))
		}
		return nil, fmt.Errorf("postgres: failed to get tool by name: %w", err)
	}

	return &tool, nil
}

// UpdateTool modifies an existing tool.
func (r *ToolRepository) UpdateTool(tool *domain.Tool) error {
	query := `
		UPDATE tools 
		SET 
			display_name = $1, description = $2, category = $3, version = $4, status = $5, 
			input_schema = $6, output_schema = $7, configuration = $8, required_secrets = $9, 
			permissions = $10, rate_limit = $11, timeout_seconds = $12, updated_at = NOW()
		WHERE id = $13
		RETURNING updated_at
	`

	err := r.db.QueryRow(context.Background(), query,
		tool.DisplayName, tool.Description, tool.Category, tool.Version, tool.Status,
		tool.InputSchema, tool.OutputSchema, tool.Configuration, tool.RequiredSecrets,
		tool.Permissions, tool.RateLimit, tool.TimeoutSeconds, tool.ID,
	).Scan(&tool.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return appErr.NewNotFound("Tool")
		}
		return fmt.Errorf("postgres: failed to update tool: %w", err)
	}

	return nil
}

// DeleteTool removes a tool.
func (r *ToolRepository) DeleteTool(id uuid.UUID) error {
	query := `DELETE FROM tools WHERE id = $1`

	tag, err := r.db.Exec(context.Background(), query, id)
	if err != nil {
		return fmt.Errorf("postgres: failed to delete tool: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return appErr.NewNotFound("Tool")
	}

	return nil
}

// ListTools retrieves a paginated list of tools.
func (r *ToolRepository) ListTools(filter domain.ListFilter) ([]*domain.Tool, int64, error) {
	ctx := context.Background()
	
	baseQuery := `FROM tools WHERE 1=1`
	var args []interface{}
	argCounter := 1

	if filter.OrgID != "" {
		baseQuery += fmt.Sprintf(" AND organization_id = $%d", argCounter)
		args = append(args, filter.OrgID)
		argCounter++
	}

	if filter.Search != "" {
		baseQuery += fmt.Sprintf(" AND (name ILIKE $%d OR display_name ILIKE $%d OR description ILIKE $%d)", argCounter, argCounter, argCounter)
		searchPattern := "%" + filter.Search + "%"
		args = append(args, searchPattern, searchPattern, searchPattern)
		argCounter += 3
	}

	// Count query
	countQuery := "SELECT COUNT(*) " + baseQuery
	var total int64
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("postgres: failed to count tools: %w", err)
	}

	// Order configuration
	sortBy := "name"
	sortDir := "ASC"
	
	validSortColumns := map[string]bool{"created_at": true, "name": true, "category": true, "status": true}
	if validSortColumns[filter.SortBy] {
		sortBy = filter.SortBy
	}
	if filter.SortDir == "desc" || filter.SortDir == "DESC" {
		sortDir = "DESC"
	}

	// Select query
	selectQuery := fmt.Sprintf(`
		SELECT 
			id, organization_id, name, display_name, description, category, version, status, 
			input_schema, output_schema, configuration, required_secrets, permissions, 
			rate_limit, timeout_seconds, is_built_in, created_at, updated_at
		%s
		ORDER BY %s %s
	`, baseQuery, sortBy, sortDir)

	selectQuery = buildPaginationQuery(selectQuery, filter.Offset(), filter.Limit())

	rows, err := r.db.Query(ctx, selectQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("postgres: failed to query tools: %w", err)
	}
	defer rows.Close()

	var tools []*domain.Tool
	for rows.Next() {
		tool := &domain.Tool{}
		err := rows.Scan(
			&tool.ID, &tool.OrganizationID, &tool.Name, &tool.DisplayName, &tool.Description, &tool.Category, &tool.Version, &tool.Status,
			&tool.InputSchema, &tool.OutputSchema, &tool.Configuration, &tool.RequiredSecrets, &tool.Permissions,
			&tool.RateLimit, &tool.TimeoutSeconds, &tool.IsBuiltIn, &tool.CreatedAt, &tool.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("postgres: failed to scan tool row: %w", err)
		}
		tools = append(tools, tool)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("postgres: error iterating tool rows: %w", err)
	}

	return tools, total, nil
}

// ListToolsByCategory retrieves tools by category.
func (r *ToolRepository) ListToolsByCategory(orgID uuid.UUID, category domain.ToolCategory) ([]*domain.Tool, error) {
	query := `
		SELECT 
			id, organization_id, name, display_name, description, category, version, status, 
			input_schema, output_schema, configuration, required_secrets, permissions, 
			rate_limit, timeout_seconds, is_built_in, created_at, updated_at
		FROM tools 
		WHERE organization_id = $1 AND category = $2 AND status = 'active'
		ORDER BY name ASC
	`

	rows, err := r.db.Query(context.Background(), query, orgID, string(category))
	if err != nil {
		return nil, fmt.Errorf("postgres: failed to query tools by category: %w", err)
	}
	defer rows.Close()

	var tools []*domain.Tool
	for rows.Next() {
		tool := &domain.Tool{}
		err := rows.Scan(
			&tool.ID, &tool.OrganizationID, &tool.Name, &tool.DisplayName, &tool.Description, &tool.Category, &tool.Version, &tool.Status,
			&tool.InputSchema, &tool.OutputSchema, &tool.Configuration, &tool.RequiredSecrets, &tool.Permissions,
			&tool.RateLimit, &tool.TimeoutSeconds, &tool.IsBuiltIn, &tool.CreatedAt, &tool.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("postgres: failed to scan tool row: %w", err)
		}
		tools = append(tools, tool)
	}

	return tools, nil
}

// CreateExecution records a tool execution.
func (r *ToolRepository) CreateExecution(exec *domain.Execution) error {
	query := `
		INSERT INTO executions (
			organization_id, workflow_run_id, task_id, tool_id, tool_name, 
			status, input, output, error, duration_ms, tokens_used, executed_by
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
		) RETURNING id, created_at
	`

	err := r.db.QueryRow(context.Background(), query,
		exec.OrganizationID, exec.WorkflowRunID, exec.TaskID, exec.ToolID, exec.ToolName,
		exec.Status, exec.Input, exec.Output, exec.Error, exec.DurationMs, exec.TokensUsed, exec.ExecutedBy,
	).Scan(&exec.ID, &exec.CreatedAt)

	if err != nil {
		return fmt.Errorf("postgres: failed to create execution record: %w", err)
	}

	return nil
}

// GetExecutionByID retrieves an execution record.
func (r *ToolRepository) GetExecutionByID(id uuid.UUID) (*domain.Execution, error) {
	query := `
		SELECT 
			id, organization_id, workflow_run_id, task_id, tool_id, tool_name, 
			status, input, output, error, duration_ms, tokens_used, executed_by, created_at
		FROM executions 
		WHERE id = $1
	`

	var exec domain.Execution
	err := r.db.QueryRow(context.Background(), query, id).Scan(
		&exec.ID, &exec.OrganizationID, &exec.WorkflowRunID, &exec.TaskID, &exec.ToolID, &exec.ToolName,
		&exec.Status, &exec.Input, &exec.Output, &exec.Error, &exec.DurationMs, &exec.TokensUsed, &exec.ExecutedBy, &exec.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, appErr.NewNotFound("Execution")
		}
		return nil, fmt.Errorf("postgres: failed to get execution by id: %w", err)
	}

	return &exec, nil
}

// ListExecutions retrieves a paginated list of tool executions.
func (r *ToolRepository) ListExecutions(filter domain.ListFilter) ([]*domain.Execution, int64, error) {
	ctx := context.Background()
	
	baseQuery := `FROM executions WHERE 1=1`
	var args []interface{}
	argCounter := 1

	if filter.OrgID != "" {
		baseQuery += fmt.Sprintf(" AND organization_id = $%d", argCounter)
		args = append(args, filter.OrgID)
		argCounter++
	}

	if filter.Search != "" {
		baseQuery += fmt.Sprintf(" AND (tool_name ILIKE $%d OR status = $%d)", argCounter, argCounter+1)
		args = append(args, "%"+filter.Search+"%", filter.Search)
		argCounter += 2
	}

	// Count query
	countQuery := "SELECT COUNT(*) " + baseQuery
	var total int64
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("postgres: failed to count executions: %w", err)
	}

	// Select query (always order by created_at DESC)
	selectQuery := fmt.Sprintf(`
		SELECT 
			id, organization_id, workflow_run_id, task_id, tool_id, tool_name, 
			status, input, output, error, duration_ms, tokens_used, executed_by, created_at
		%s
		ORDER BY created_at DESC
	`, baseQuery)

	selectQuery = buildPaginationQuery(selectQuery, filter.Offset(), filter.Limit())

	rows, err := r.db.Query(ctx, selectQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("postgres: failed to query executions: %w", err)
	}
	defer rows.Close()

	var execs []*domain.Execution
	for rows.Next() {
		exec := &domain.Execution{}
		err := rows.Scan(
			&exec.ID, &exec.OrganizationID, &exec.WorkflowRunID, &exec.TaskID, &exec.ToolID, &exec.ToolName,
			&exec.Status, &exec.Input, &exec.Output, &exec.Error, &exec.DurationMs, &exec.TokensUsed, &exec.ExecutedBy, &exec.CreatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("postgres: failed to scan execution row: %w", err)
		}
		execs = append(execs, exec)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("postgres: error iterating execution rows: %w", err)
	}

	return execs, total, nil
}

// GetToolStats retrieves aggregate statistics for tools.
func (r *ToolRepository) GetToolStats(orgID uuid.UUID) (map[string]interface{}, error) {
	stats := map[string]interface{}{
		"total_tools":      0,
		"total_executions": 0,
		"success_rate":     0.0,
		"top_tools":        []map[string]interface{}{},
	}

	// Get total tools
	err := r.db.QueryRow(context.Background(), "SELECT COUNT(*) FROM tools WHERE organization_id = $1", orgID).Scan(&stats["total_tools"])
	if err != nil {
		return nil, fmt.Errorf("postgres: failed to count tools: %w", err)
	}

	// Get execution stats
	query := `
		SELECT 
			COUNT(*) as total,
			SUM(CASE WHEN status = 'success' THEN 1 ELSE 0 END) as success_count
		FROM executions 
		WHERE organization_id = $1
	`
	var total, successCount int64
	err = r.db.QueryRow(context.Background(), query, orgID).Scan(&total, &successCount)
	if err != nil {
		return nil, fmt.Errorf("postgres: failed to get execution stats: %w", err)
	}

	stats["total_executions"] = total
	if total > 0 {
		stats["success_rate"] = float64(successCount) / float64(total) * 100
	}

	return stats, nil
}
