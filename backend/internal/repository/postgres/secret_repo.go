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

// SecretRepository implements domain.SecretRepository.
type SecretRepository struct {
	db DBTX
}

// NewSecretRepository creates a new SecretRepository.
func NewSecretRepository(db DBTX) *SecretRepository {
	return &SecretRepository{db: db}
}

// Create inserts a new secret.
func (r *SecretRepository) Create(secret *domain.Secret) error {
	query := `
		INSERT INTO secrets (
			organization_id, name, description, encrypted_value, kms_key_id, 
			version, expires_at, created_by
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8
		) RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(context.Background(), query,
		secret.OrganizationID, secret.Name, secret.Description, secret.EncryptedValue,
		secret.KMSKeyID, secret.Version, secret.ExpiresAt, secret.CreatedBy,
	).Scan(&secret.ID, &secret.CreatedAt, &secret.UpdatedAt)

	if err != nil {
		if IsUniqueViolation(err) {
			return appErr.NewConflict(fmt.Sprintf("Secret '%s' already exists in this organization", secret.Name))
		}
		return fmt.Errorf("postgres: failed to create secret: %w", err)
	}

	return nil
}

// GetByID retrieves a secret by ID.
func (r *SecretRepository) GetByID(id uuid.UUID) (*domain.Secret, error) {
	query := `
		SELECT 
			id, organization_id, name, description, encrypted_value, kms_key_id, 
			version, last_used_at, expires_at, created_by, created_at, updated_at
		FROM secrets 
		WHERE id = $1
	`

	var s domain.Secret
	err := r.db.QueryRow(context.Background(), query, id).Scan(
		&s.ID, &s.OrganizationID, &s.Name, &s.Description, &s.EncryptedValue, &s.KMSKeyID,
		&s.Version, &s.LastUsedAt, &s.ExpiresAt, &s.CreatedBy, &s.CreatedAt, &s.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, appErr.NewNotFound("Secret")
		}
		return nil, fmt.Errorf("postgres: failed to get secret by id: %w", err)
	}

	return &s, nil
}

// GetByName retrieves a secret by name within an organization.
func (r *SecretRepository) GetByName(orgID uuid.UUID, name string) (*domain.Secret, error) {
	query := `
		SELECT 
			id, organization_id, name, description, encrypted_value, kms_key_id, 
			version, last_used_at, expires_at, created_by, created_at, updated_at
		FROM secrets 
		WHERE organization_id = $1 AND name = $2
	`

	var s domain.Secret
	err := r.db.QueryRow(context.Background(), query, orgID, name).Scan(
		&s.ID, &s.OrganizationID, &s.Name, &s.Description, &s.EncryptedValue, &s.KMSKeyID,
		&s.Version, &s.LastUsedAt, &s.ExpiresAt, &s.CreatedBy, &s.CreatedAt, &s.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, appErr.NewNotFound(fmt.Sprintf("Secret '%s'", name))
		}
		return nil, fmt.Errorf("postgres: failed to get secret by name: %w", err)
	}

	return &s, nil
}

// Update modifies an existing secret.
func (r *SecretRepository) Update(secret *domain.Secret) error {
	query := `
		UPDATE secrets 
		SET 
			description = $1, encrypted_value = $2, kms_key_id = $3, 
			version = $4, expires_at = $5, updated_at = NOW()
		WHERE id = $6
		RETURNING updated_at
	`

	err := r.db.QueryRow(context.Background(), query,
		secret.Description, secret.EncryptedValue, secret.KMSKeyID,
		secret.Version, secret.ExpiresAt, secret.ID,
	).Scan(&secret.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return appErr.NewNotFound("Secret")
		}
		return fmt.Errorf("postgres: failed to update secret: %w", err)
	}

	return nil
}

// Delete removes a secret.
func (r *SecretRepository) Delete(id uuid.UUID) error {
	query := `DELETE FROM secrets WHERE id = $1`

	tag, err := r.db.Exec(context.Background(), query, id)
	if err != nil {
		return fmt.Errorf("postgres: failed to delete secret: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return appErr.NewNotFound("Secret")
	}

	return nil
}

// List retrieves a paginated list of secrets (metadata only, no encrypted values).
func (r *SecretRepository) List(filter domain.ListFilter) ([]*domain.Secret, int64, error) {
	ctx := context.Background()
	
	baseQuery := `FROM secrets WHERE 1=1`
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
		return nil, 0, fmt.Errorf("postgres: failed to count secrets: %w", err)
	}

	// Order configuration
	sortBy := "name"
	sortDir := "ASC"
	
	validSortColumns := map[string]bool{"created_at": true, "name": true, "expires_at": true, "last_used_at": true}
	if validSortColumns[filter.SortBy] {
		sortBy = filter.SortBy
	}
	if filter.SortDir == "desc" || filter.SortDir == "DESC" {
		sortDir = "DESC"
	}

	// Select query - intentionally omitting encrypted_value
	selectQuery := fmt.Sprintf(`
		SELECT 
			id, organization_id, name, description, '' as encrypted_value, kms_key_id, 
			version, last_used_at, expires_at, created_by, created_at, updated_at
		%s
		ORDER BY %s %s
	`, baseQuery, sortBy, sortDir)

	selectQuery = buildPaginationQuery(selectQuery, filter.Offset(), filter.Limit())

	rows, err := r.db.Query(ctx, selectQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("postgres: failed to query secrets: %w", err)
	}
	defer rows.Close()

	var secrets []*domain.Secret
	for rows.Next() {
		s := &domain.Secret{}
		err := rows.Scan(
			&s.ID, &s.OrganizationID, &s.Name, &s.Description, &s.EncryptedValue, &s.KMSKeyID,
			&s.Version, &s.LastUsedAt, &s.ExpiresAt, &s.CreatedBy, &s.CreatedAt, &s.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("postgres: failed to scan secret row: %w", err)
		}
		secrets = append(secrets, s)
	}

	return secrets, total, nil
}

// RecordUsage updates the last_used_at timestamp.
func (r *SecretRepository) RecordUsage(id uuid.UUID) error {
	query := `
		UPDATE secrets 
		SET last_used_at = NOW() 
		WHERE id = $1
	`
	_, err := r.db.Exec(context.Background(), query, id)
	if err != nil {
		return fmt.Errorf("postgres: failed to record secret usage: %w", err)
	}
	return nil
}
