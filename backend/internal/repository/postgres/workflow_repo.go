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

// WorkflowRepository implements domain.WorkflowRepository.
type WorkflowRepository struct {
	db DBTX
}

// NewWorkflowRepository creates a new WorkflowRepository.
func NewWorkflowRepository(db DBTX) *WorkflowRepository {
	return &WorkflowRepository{db: db}
}

// Create inserts a new workflow definition.
func (r *WorkflowRepository) Create(wf *domain.Workflow) error {
	query := `
		INSERT INTO workflows (
			organization_id, name, description, category, version, status, 
			trigger_type, trigger_config, steps, variables, retry_policy, 
			timeout_seconds, tags, created_by
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14
		) RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(context.Background(), query,
		wf.OrganizationID, wf.Name, wf.Description, wf.Category, wf.Version, wf.Status,
		wf.TriggerType, wf.TriggerConfig, wf.Steps, wf.Variables, wf.RetryPolicy,
		wf.TimeoutSeconds, wf.Tags, wf.CreatedBy,
	).Scan(&wf.ID, &wf.CreatedAt, &wf.UpdatedAt)

	if err != nil {
		return fmt.Errorf("postgres: failed to create workflow: %w", err)
	}

	return nil
}

// GetByID retrieves a workflow by ID.
func (r *WorkflowRepository) GetByID(id uuid.UUID) (*domain.Workflow, error) {
	query := `
		SELECT 
			id, organization_id, name, description, category, version, status, 
			trigger_type, trigger_config, steps, variables, retry_policy, 
			timeout_seconds, tags, created_by, created_at, updated_at, deleted_at
		FROM workflows 
		WHERE id = $1 AND deleted_at IS NULL
	`

	var wf domain.Workflow
	err := r.db.QueryRow(context.Background(), query, id).Scan(
		&wf.ID, &wf.OrganizationID, &wf.Name, &wf.Description, &wf.Category, &wf.Version, &wf.Status,
		&wf.TriggerType, &wf.TriggerConfig, &wf.Steps, &wf.Variables, &wf.RetryPolicy,
		&wf.TimeoutSeconds, &wf.Tags, &wf.CreatedBy, &wf.CreatedAt, &wf.UpdatedAt, &wf.DeletedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, appErr.NewNotFound("Workflow")
		}
		return nil, fmt.Errorf("postgres: failed to get workflow by id: %w", err)
	}

	return &wf, nil
}

// Update modifies an existing workflow.
func (r *WorkflowRepository) Update(wf *domain.Workflow) error {
	query := `
		UPDATE workflows 
		SET 
			name = $1, description = $2, category = $3, version = $4, status = $5, 
			trigger_type = $6, trigger_config = $7, steps = $8, variables = $9, 
			retry_policy = $10, timeout_seconds = $11, tags = $12, updated_at = NOW()
		WHERE id = $13 AND deleted_at IS NULL
		RETURNING updated_at
	`

	err := r.db.QueryRow(context.Background(), query,
		wf.Name, wf.Description, wf.Category, wf.Version, wf.Status,
		wf.TriggerType, wf.TriggerConfig, wf.Steps, wf.Variables,
		wf.RetryPolicy, wf.TimeoutSeconds, wf.Tags, wf.ID,
	).Scan(&wf.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return appErr.NewNotFound("Workflow")
		}
		return fmt.Errorf("postgres: failed to update workflow: %w", err)
	}

	return nil
}

// Delete logically deletes a workflow.
func (r *WorkflowRepository) Delete(id uuid.UUID) error {
	query := `
		UPDATE workflows 
		SET deleted_at = NOW(), status = 'archived'
		WHERE id = $1 AND deleted_at IS NULL
	`

	tag, err := r.db.Exec(context.Background(), query, id)
	if err != nil {
		return fmt.Errorf("postgres: failed to delete workflow: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return appErr.NewNotFound("Workflow")
	}

	return nil
}

// List retrieves a paginated list of workflows.
func (r *WorkflowRepository) List(filter domain.ListFilter) ([]*domain.Workflow, int64, error) {
	ctx := context.Background()
	
	baseQuery := `
		FROM workflows 
		WHERE deleted_at IS NULL
	`
	var args []interface{}
	argCounter := 1

	if filter.OrgID != "" {
		baseQuery += fmt.Sprintf(" AND organization_id = $%d", argCounter)
		args = append(args, filter.OrgID)
		argCounter++
	}

	if filter.Search != "" {
		baseQuery += fmt.Sprintf(" AND (name ILIKE $%d OR description ILIKE $%d)", argCounter, argCounter)
		searchPattern := "%" + filter.Search + "%"
		args = append(args, searchPattern, searchPattern)
		argCounter += 2
	}

	// Count query
	countQuery := "SELECT COUNT(*) " + baseQuery
	var total int64
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("postgres: failed to count workflows: %w", err)
	}

	// Order configuration
	sortBy := "created_at"
	sortDir := "DESC"
	
	validSortColumns := map[string]bool{"created_at": true, "name": true, "category": true, "status": true, "version": true}
	if validSortColumns[filter.SortBy] {
		sortBy = filter.SortBy
	}
	if filter.SortDir == "asc" || filter.SortDir == "ASC" {
		sortDir = "ASC"
	}

	// Select query
	selectQuery := fmt.Sprintf(`
		SELECT 
			id, organization_id, name, description, category, version, status, 
			trigger_type, trigger_config, steps, variables, retry_policy, 
			timeout_seconds, tags, created_by, created_at, updated_at
		%s
		ORDER BY %s %s
	`, baseQuery, sortBy, sortDir)

	selectQuery = buildPaginationQuery(selectQuery, filter.Offset(), filter.Limit())

	rows, err := r.db.Query(ctx, selectQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("postgres: failed to query workflows: %w", err)
	}
	defer rows.Close()

	var wfs []*domain.Workflow
	for rows.Next() {
		wf := &domain.Workflow{}
		err := rows.Scan(
			&wf.ID, &wf.OrganizationID, &wf.Name, &wf.Description, &wf.Category, &wf.Version, &wf.Status,
			&wf.TriggerType, &wf.TriggerConfig, &wf.Steps, &wf.Variables, &wf.RetryPolicy,
			&wf.TimeoutSeconds, &wf.Tags, &wf.CreatedBy, &wf.CreatedAt, &wf.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("postgres: failed to scan workflow row: %w", err)
		}
		wfs = append(wfs, wf)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("postgres: error iterating workflow rows: %w", err)
	}

	return wfs, total, nil
}

// ListByCategory retrieves workflows by category.
func (r *WorkflowRepository) ListByCategory(orgID uuid.UUID, category string) ([]*domain.Workflow, error) {
	query := `
		SELECT 
			id, organization_id, name, description, category, version, status, 
			trigger_type, trigger_config, steps, variables, retry_policy, 
			timeout_seconds, tags, created_by, created_at, updated_at
		FROM workflows 
		WHERE organization_id = $1 AND category = $2 AND deleted_at IS NULL
		ORDER BY name ASC, version DESC
	`

	rows, err := r.db.Query(context.Background(), query, orgID, category)
	if err != nil {
		return nil, fmt.Errorf("postgres: failed to query workflows by category: %w", err)
	}
	defer rows.Close()

	var wfs []*domain.Workflow
	for rows.Next() {
		wf := &domain.Workflow{}
		err := rows.Scan(
			&wf.ID, &wf.OrganizationID, &wf.Name, &wf.Description, &wf.Category, &wf.Version, &wf.Status,
			&wf.TriggerType, &wf.TriggerConfig, &wf.Steps, &wf.Variables, &wf.RetryPolicy,
			&wf.TimeoutSeconds, &wf.Tags, &wf.CreatedBy, &wf.CreatedAt, &wf.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("postgres: failed to scan workflow row: %w", err)
		}
		wfs = append(wfs, wf)
	}

	return wfs, nil
}

// GetActiveVersion retrieves the active version of a workflow by name.
func (r *WorkflowRepository) GetActiveVersion(orgID uuid.UUID, name string) (*domain.Workflow, error) {
	query := `
		SELECT 
			id, organization_id, name, description, category, version, status, 
			trigger_type, trigger_config, steps, variables, retry_policy, 
			timeout_seconds, tags, created_by, created_at, updated_at
		FROM workflows 
		WHERE organization_id = $1 AND name = $2 AND status = 'active' AND deleted_at IS NULL
		ORDER BY version DESC
		LIMIT 1
	`

	var wf domain.Workflow
	err := r.db.QueryRow(context.Background(), query, orgID, name).Scan(
		&wf.ID, &wf.OrganizationID, &wf.Name, &wf.Description, &wf.Category, &wf.Version, &wf.Status,
		&wf.TriggerType, &wf.TriggerConfig, &wf.Steps, &wf.Variables, &wf.RetryPolicy,
		&wf.TimeoutSeconds, &wf.Tags, &wf.CreatedBy, &wf.CreatedAt, &wf.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, appErr.NewNotFound(fmt.Sprintf("Active workflow '%s'", name))
		}
		return nil, fmt.Errorf("postgres: failed to get active workflow version: %w", err)
	}

	return &wf, nil
}
