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

// OrganizationRepository implements domain.OrganizationRepository.
type OrganizationRepository struct {
	db DBTX
}

// NewOrganizationRepository creates a new OrganizationRepository.
func NewOrganizationRepository(db DBTX) *OrganizationRepository {
	return &OrganizationRepository{db: db}
}

// Create inserts a new organization.
func (r *OrganizationRepository) Create(org *domain.Organization) error {
	query := `
		INSERT INTO organizations (
			name, slug, description, logo_url, plan, is_active, settings
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7
		) RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(context.Background(), query,
		org.Name, org.Slug, org.Description, org.LogoURL, org.Plan, org.IsActive, org.Settings,
	).Scan(&org.ID, &org.CreatedAt, &org.UpdatedAt)

	if err != nil {
		if IsUniqueViolation(err) {
			return appErr.NewConflict("Organization slug is already in use")
		}
		return fmt.Errorf("postgres: failed to create organization: %w", err)
	}

	return nil
}

// GetByID retrieves an organization by ID.
func (r *OrganizationRepository) GetByID(id uuid.UUID) (*domain.Organization, error) {
	query := `
		SELECT 
			id, name, slug, description, logo_url, plan, is_active, settings, 
			created_at, updated_at, deleted_at
		FROM organizations 
		WHERE id = $1 AND deleted_at IS NULL
	`

	var org domain.Organization
	err := r.db.QueryRow(context.Background(), query, id).Scan(
		&org.ID, &org.Name, &org.Slug, &org.Description, &org.LogoURL, 
		&org.Plan, &org.IsActive, &org.Settings, &org.CreatedAt, &org.UpdatedAt, &org.DeletedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, appErr.NewNotFound("Organization")
		}
		return nil, fmt.Errorf("postgres: failed to get organization by id: %w", err)
	}

	return &org, nil
}

// GetBySlug retrieves an organization by slug.
func (r *OrganizationRepository) GetBySlug(slug string) (*domain.Organization, error) {
	query := `
		SELECT 
			id, name, slug, description, logo_url, plan, is_active, settings, 
			created_at, updated_at, deleted_at
		FROM organizations 
		WHERE slug = $1 AND deleted_at IS NULL
	`

	var org domain.Organization
	err := r.db.QueryRow(context.Background(), query, slug).Scan(
		&org.ID, &org.Name, &org.Slug, &org.Description, &org.LogoURL, 
		&org.Plan, &org.IsActive, &org.Settings, &org.CreatedAt, &org.UpdatedAt, &org.DeletedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, appErr.NewNotFound("Organization")
		}
		return nil, fmt.Errorf("postgres: failed to get organization by slug: %w", err)
	}

	return &org, nil
}

// Update modifies an existing organization.
func (r *OrganizationRepository) Update(org *domain.Organization) error {
	query := `
		UPDATE organizations 
		SET 
			name = $1, slug = $2, description = $3, logo_url = $4, 
			plan = $5, is_active = $6, settings = $7, updated_at = NOW()
		WHERE id = $8 AND deleted_at IS NULL
		RETURNING updated_at
	`

	err := r.db.QueryRow(context.Background(), query,
		org.Name, org.Slug, org.Description, org.LogoURL, 
		org.Plan, org.IsActive, org.Settings, org.ID,
	).Scan(&org.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return appErr.NewNotFound("Organization")
		}
		if IsUniqueViolation(err) {
			return appErr.NewConflict("Slug is already in use")
		}
		return fmt.Errorf("postgres: failed to update organization: %w", err)
	}

	return nil
}

// Delete logically deletes an organization.
func (r *OrganizationRepository) Delete(id uuid.UUID) error {
	query := `
		UPDATE organizations 
		SET deleted_at = NOW(), is_active = false
		WHERE id = $1 AND deleted_at IS NULL
	`

	tag, err := r.db.Exec(context.Background(), query, id)
	if err != nil {
		return fmt.Errorf("postgres: failed to delete organization: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return appErr.NewNotFound("Organization")
	}

	return nil
}

// List retrieves a paginated list of organizations.
func (r *OrganizationRepository) List(filter domain.ListFilter) ([]*domain.Organization, int64, error) {
	ctx := context.Background()
	
	// Base query
	baseQuery := `
		FROM organizations 
		WHERE deleted_at IS NULL
	`
	var args []interface{}
	argCounter := 1

	if filter.Search != "" {
		baseQuery += fmt.Sprintf(" AND (name ILIKE $%d OR slug ILIKE $%d)", argCounter, argCounter)
		searchPattern := "%" + filter.Search + "%"
		args = append(args, searchPattern, searchPattern)
		argCounter += 2
	}

	// Count query
	countQuery := "SELECT COUNT(*) " + baseQuery
	var total int64
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("postgres: failed to count organizations: %w", err)
	}

	// Order configuration
	sortBy := "created_at"
	sortDir := "DESC"
	
	validSortColumns := map[string]bool{"created_at": true, "name": true, "slug": true}
	if validSortColumns[filter.SortBy] {
		sortBy = filter.SortBy
	}
	if filter.SortDir == "asc" || filter.SortDir == "ASC" {
		sortDir = "ASC"
	}

	// Select query
	selectQuery := fmt.Sprintf(`
		SELECT 
			id, name, slug, description, logo_url, plan, is_active, settings, 
			created_at, updated_at
		%s
		ORDER BY %s %s
	`, baseQuery, sortBy, sortDir)

	selectQuery = buildPaginationQuery(selectQuery, filter.Offset(), filter.Limit())

	rows, err := r.db.Query(ctx, selectQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("postgres: failed to query organizations: %w", err)
	}
	defer rows.Close()

	var orgs []*domain.Organization
	for rows.Next() {
		org := &domain.Organization{}
		err := rows.Scan(
			&org.ID, &org.Name, &org.Slug, &org.Description, &org.LogoURL, 
			&org.Plan, &org.IsActive, &org.Settings, &org.CreatedAt, &org.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("postgres: failed to scan organization row: %w", err)
		}
		orgs = append(orgs, org)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("postgres: error iterating organization rows: %w", err)
	}

	return orgs, total, nil
}
