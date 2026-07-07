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

// ApprovalRepository implements domain.ApprovalRepository.
type ApprovalRepository struct {
	db DBTX
}

// NewApprovalRepository creates a new ApprovalRepository.
func NewApprovalRepository(db DBTX) *ApprovalRepository {
	return &ApprovalRepository{db: db}
}

// Create inserts a new approval request.
func (r *ApprovalRepository) Create(approval *domain.Approval) error {
	query := `
		INSERT INTO approvals (
			organization_id, workflow_run_id, task_id, step_id, title, description, 
			category, priority, status, requested_action, context, required_roles, 
			requested_by, expires_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14
		) RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(context.Background(), query,
		approval.OrganizationID, approval.WorkflowRunID, approval.TaskID, approval.StepID, approval.Title, approval.Description,
		approval.Category, approval.Priority, approval.Status, approval.RequestedAction, approval.Context, approval.RequiredRoles,
		approval.RequestedBy, approval.ExpiresAt,
	).Scan(&approval.ID, &approval.CreatedAt, &approval.UpdatedAt)

	if err != nil {
		return fmt.Errorf("postgres: failed to create approval: %w", err)
	}

	return nil
}

// GetByID retrieves an approval by ID.
func (r *ApprovalRepository) GetByID(id uuid.UUID) (*domain.Approval, error) {
	query := `
		SELECT 
			id, organization_id, workflow_run_id, task_id, step_id, title, description, 
			category, priority, status, requested_action, context, required_roles, 
			requested_by, reviewed_by, review_note, delegated_to, escalated_to, 
			expires_at, reviewed_at, created_at, updated_at
		FROM approvals 
		WHERE id = $1
	`

	var a domain.Approval
	err := r.db.QueryRow(context.Background(), query, id).Scan(
		&a.ID, &a.OrganizationID, &a.WorkflowRunID, &a.TaskID, &a.StepID, &a.Title, &a.Description,
		&a.Category, &a.Priority, &a.Status, &a.RequestedAction, &a.Context, &a.RequiredRoles,
		&a.RequestedBy, &a.ReviewedBy, &a.ReviewNote, &a.DelegatedTo, &a.EscalatedTo,
		&a.ExpiresAt, &a.ReviewedAt, &a.CreatedAt, &a.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, appErr.NewNotFound("Approval request")
		}
		return nil, fmt.Errorf("postgres: failed to get approval by id: %w", err)
	}

	return &a, nil
}

// Update modifies an existing approval request.
func (r *ApprovalRepository) Update(approval *domain.Approval) error {
	query := `
		UPDATE approvals 
		SET 
			status = $1, reviewed_by = $2, review_note = $3, delegated_to = $4, 
			escalated_to = $5, reviewed_at = $6, updated_at = NOW()
		WHERE id = $7
		RETURNING updated_at
	`

	err := r.db.QueryRow(context.Background(), query,
		approval.Status, approval.ReviewedBy, approval.ReviewNote, approval.DelegatedTo,
		approval.EscalatedTo, approval.ReviewedAt, approval.ID,
	).Scan(&approval.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return appErr.NewNotFound("Approval request")
		}
		return fmt.Errorf("postgres: failed to update approval: %w", err)
	}

	return nil
}

// List retrieves a paginated list of approvals.
func (r *ApprovalRepository) List(filter domain.ListFilter) ([]*domain.Approval, int64, error) {
	ctx := context.Background()
	
	baseQuery := `FROM approvals WHERE 1=1`
	var args []interface{}
	argCounter := 1

	if filter.OrgID != "" {
		baseQuery += fmt.Sprintf(" AND organization_id = $%d", argCounter)
		args = append(args, filter.OrgID)
		argCounter++
	}

	if filter.Search != "" {
		baseQuery += fmt.Sprintf(" AND (title ILIKE $%d OR status = $%d)", argCounter, argCounter+1)
		args = append(args, "%"+filter.Search+"%", filter.Search)
		argCounter += 2
	}

	// Count query
	countQuery := "SELECT COUNT(*) " + baseQuery
	var total int64
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("postgres: failed to count approvals: %w", err)
	}

	// Select query
	selectQuery := fmt.Sprintf(`
		SELECT 
			id, organization_id, workflow_run_id, task_id, step_id, title, description, 
			category, priority, status, requested_action, context, required_roles, 
			requested_by, reviewed_by, review_note, delegated_to, escalated_to, 
			expires_at, reviewed_at, created_at, updated_at
		%s
		ORDER BY created_at DESC
	`, baseQuery)

	selectQuery = buildPaginationQuery(selectQuery, filter.Offset(), filter.Limit())

	rows, err := r.db.Query(ctx, selectQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("postgres: failed to query approvals: %w", err)
	}
	defer rows.Close()

	var approvals []*domain.Approval
	for rows.Next() {
		a := &domain.Approval{}
		err := rows.Scan(
			&a.ID, &a.OrganizationID, &a.WorkflowRunID, &a.TaskID, &a.StepID, &a.Title, &a.Description,
			&a.Category, &a.Priority, &a.Status, &a.RequestedAction, &a.Context, &a.RequiredRoles,
			&a.RequestedBy, &a.ReviewedBy, &a.ReviewNote, &a.DelegatedTo, &a.EscalatedTo,
			&a.ExpiresAt, &a.ReviewedAt, &a.CreatedAt, &a.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("postgres: failed to scan approval row: %w", err)
		}
		approvals = append(approvals, a)
	}

	return approvals, total, nil
}

// ListPending retrieves all pending approvals for an organization.
func (r *ApprovalRepository) ListPending(orgID uuid.UUID) ([]*domain.Approval, error) {
	query := `
		SELECT 
			id, organization_id, workflow_run_id, task_id, step_id, title, description, 
			category, priority, status, requested_action, context, required_roles, 
			requested_by, reviewed_by, review_note, delegated_to, escalated_to, 
			expires_at, reviewed_at, created_at, updated_at
		FROM approvals 
		WHERE organization_id = $1 AND status = 'pending'
		ORDER BY created_at ASC
	`

	rows, err := r.db.Query(context.Background(), query, orgID)
	if err != nil {
		return nil, fmt.Errorf("postgres: failed to query pending approvals: %w", err)
	}
	defer rows.Close()

	var approvals []*domain.Approval
	for rows.Next() {
		a := &domain.Approval{}
		err := rows.Scan(
			&a.ID, &a.OrganizationID, &a.WorkflowRunID, &a.TaskID, &a.StepID, &a.Title, &a.Description,
			&a.Category, &a.Priority, &a.Status, &a.RequestedAction, &a.Context, &a.RequiredRoles,
			&a.RequestedBy, &a.ReviewedBy, &a.ReviewNote, &a.DelegatedTo, &a.EscalatedTo,
			&a.ExpiresAt, &a.ReviewedAt, &a.CreatedAt, &a.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("postgres: failed to scan approval row: %w", err)
		}
		approvals = append(approvals, a)
	}

	return approvals, nil
}

// ListByWorkflowRun retrieves all approvals for a specific workflow run.
func (r *ApprovalRepository) ListByWorkflowRun(runID uuid.UUID) ([]*domain.Approval, error) {
	query := `
		SELECT 
			id, organization_id, workflow_run_id, task_id, step_id, title, description, 
			category, priority, status, requested_action, context, required_roles, 
			requested_by, reviewed_by, review_note, delegated_to, escalated_to, 
			expires_at, reviewed_at, created_at, updated_at
		FROM approvals 
		WHERE workflow_run_id = $1
		ORDER BY created_at ASC
	`

	rows, err := r.db.Query(context.Background(), query, runID)
	if err != nil {
		return nil, fmt.Errorf("postgres: failed to query approvals by run: %w", err)
	}
	defer rows.Close()

	var approvals []*domain.Approval
	for rows.Next() {
		a := &domain.Approval{}
		err := rows.Scan(
			&a.ID, &a.OrganizationID, &a.WorkflowRunID, &a.TaskID, &a.StepID, &a.Title, &a.Description,
			&a.Category, &a.Priority, &a.Status, &a.RequestedAction, &a.Context, &a.RequiredRoles,
			&a.RequestedBy, &a.ReviewedBy, &a.ReviewNote, &a.DelegatedTo, &a.EscalatedTo,
			&a.ExpiresAt, &a.ReviewedAt, &a.CreatedAt, &a.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("postgres: failed to scan approval row: %w", err)
		}
		approvals = append(approvals, a)
	}

	return approvals, nil
}

// GetPendingCount returns the number of pending approvals for an organization.
func (r *ApprovalRepository) GetPendingCount(orgID uuid.UUID) (int64, error) {
	query := `SELECT COUNT(*) FROM approvals WHERE organization_id = $1 AND status = 'pending'`
	var count int64
	err := r.db.QueryRow(context.Background(), query, orgID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("postgres: failed to count pending approvals: %w", err)
	}
	return count, nil
}

// CreatePolicy creates a new approval policy.
func (r *ApprovalRepository) CreatePolicy(policy *domain.ApprovalPolicy) error {
	query := `
		INSERT INTO approval_policies (
			organization_id, name, description, resource, conditions, required_roles, 
			min_approvals, timeout_minutes, auto_escalate, escalate_after_minutes, is_active
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
		) RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(context.Background(), query,
		policy.OrganizationID, policy.Name, policy.Description, policy.Resource, policy.Conditions, policy.RequiredRoles,
		policy.MinApprovals, policy.TimeoutMinutes, policy.AutoEscalate, policy.EscalateAfter, policy.IsActive,
	).Scan(&policy.ID, &policy.CreatedAt, &policy.UpdatedAt)

	if err != nil {
		return fmt.Errorf("postgres: failed to create approval policy: %w", err)
	}

	return nil
}

// GetPolicyByID retrieves a policy by ID.
func (r *ApprovalRepository) GetPolicyByID(id uuid.UUID) (*domain.ApprovalPolicy, error) {
	query := `
		SELECT 
			id, organization_id, name, description, resource, conditions, required_roles, 
			min_approvals, timeout_minutes, auto_escalate, escalate_after_minutes, is_active, 
			created_at, updated_at
		FROM approval_policies 
		WHERE id = $1
	`

	var p domain.ApprovalPolicy
	err := r.db.QueryRow(context.Background(), query, id).Scan(
		&p.ID, &p.OrganizationID, &p.Name, &p.Description, &p.Resource, &p.Conditions, &p.RequiredRoles,
		&p.MinApprovals, &p.TimeoutMinutes, &p.AutoEscalate, &p.EscalateAfter, &p.IsActive,
		&p.CreatedAt, &p.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, appErr.NewNotFound("Approval Policy")
		}
		return nil, fmt.Errorf("postgres: failed to get approval policy by id: %w", err)
	}

	return &p, nil
}

// ListPolicies retrieves all policies for an organization.
func (r *ApprovalRepository) ListPolicies(orgID uuid.UUID) ([]*domain.ApprovalPolicy, error) {
	query := `
		SELECT 
			id, organization_id, name, description, resource, conditions, required_roles, 
			min_approvals, timeout_minutes, auto_escalate, escalate_after_minutes, is_active, 
			created_at, updated_at
		FROM approval_policies 
		WHERE organization_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(context.Background(), query, orgID)
	if err != nil {
		return nil, fmt.Errorf("postgres: failed to query approval policies: %w", err)
	}
	defer rows.Close()

	var policies []*domain.ApprovalPolicy
	for rows.Next() {
		p := &domain.ApprovalPolicy{}
		err := rows.Scan(
			&p.ID, &p.OrganizationID, &p.Name, &p.Description, &p.Resource, &p.Conditions, &p.RequiredRoles,
			&p.MinApprovals, &p.TimeoutMinutes, &p.AutoEscalate, &p.EscalateAfter, &p.IsActive,
			&p.CreatedAt, &p.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("postgres: failed to scan approval policy row: %w", err)
		}
		policies = append(policies, p)
	}

	return policies, nil
}

// UpdatePolicy modifies an existing policy.
func (r *ApprovalRepository) UpdatePolicy(policy *domain.ApprovalPolicy) error {
	query := `
		UPDATE approval_policies 
		SET 
			name = $1, description = $2, resource = $3, conditions = $4, required_roles = $5, 
			min_approvals = $6, timeout_minutes = $7, auto_escalate = $8, 
			escalate_after_minutes = $9, is_active = $10, updated_at = NOW()
		WHERE id = $11
		RETURNING updated_at
	`

	err := r.db.QueryRow(context.Background(), query,
		policy.Name, policy.Description, policy.Resource, policy.Conditions, policy.RequiredRoles,
		policy.MinApprovals, policy.TimeoutMinutes, policy.AutoEscalate,
		policy.EscalateAfter, policy.IsActive, policy.ID,
	).Scan(&policy.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return appErr.NewNotFound("Approval Policy")
		}
		return fmt.Errorf("postgres: failed to update approval policy: %w", err)
	}

	return nil
}

// DeletePolicy deletes a policy.
func (r *ApprovalRepository) DeletePolicy(id uuid.UUID) error {
	query := `DELETE FROM approval_policies WHERE id = $1`

	tag, err := r.db.Exec(context.Background(), query, id)
	if err != nil {
		return fmt.Errorf("postgres: failed to delete approval policy: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return appErr.NewNotFound("Approval Policy")
	}

	return nil
}
