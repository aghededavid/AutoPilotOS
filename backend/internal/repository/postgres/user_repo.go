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

// UserRepository implements domain.UserRepository.
type UserRepository struct {
	db DBTX
}

// NewUserRepository creates a new UserRepository.
func NewUserRepository(db DBTX) *UserRepository {
	return &UserRepository{db: db}
}

// Create inserts a new user.
func (r *UserRepository) Create(user *domain.User) error {
	query := `
		INSERT INTO users (
			organization_id, email, password_hash, first_name, last_name, 
			display_name, avatar_url, phone, status, mfa_enabled, mfa_secret
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
		) RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(context.Background(), query,
		user.OrganizationID, user.Email, user.PasswordHash, user.FirstName, user.LastName,
		user.DisplayName, user.AvatarURL, user.Phone, user.Status, user.MFAEnabled, user.MFASecret,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		if IsUniqueViolation(err) {
			return appErr.NewConflict("User with this email already exists in this organization")
		}
		return fmt.Errorf("postgres: failed to create user: %w", err)
	}

	return nil
}

// GetByID retrieves a user by ID.
func (r *UserRepository) GetByID(id uuid.UUID) (*domain.User, error) {
	query := `
		SELECT 
			id, organization_id, email, password_hash, first_name, last_name, 
			display_name, avatar_url, phone, status, mfa_enabled, mfa_secret, 
			last_login_at, created_at, updated_at, deleted_at
		FROM users 
		WHERE id = $1 AND deleted_at IS NULL
	`

	var user domain.User
	err := r.db.QueryRow(context.Background(), query, id).Scan(
		&user.ID, &user.OrganizationID, &user.Email, &user.PasswordHash, &user.FirstName, &user.LastName,
		&user.DisplayName, &user.AvatarURL, &user.Phone, &user.Status, &user.MFAEnabled, &user.MFASecret,
		&user.LastLoginAt, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, appErr.NewNotFound("User")
		}
		return nil, fmt.Errorf("postgres: failed to get user by id: %w", err)
	}

	return &user, nil
}

// GetByEmail retrieves a user by email.
func (r *UserRepository) GetByEmail(email string) (*domain.User, error) {
	query := `
		SELECT 
			id, organization_id, email, password_hash, first_name, last_name, 
			display_name, avatar_url, phone, status, mfa_enabled, mfa_secret, 
			last_login_at, created_at, updated_at, deleted_at
		FROM users 
		WHERE email = $1 AND deleted_at IS NULL
	`

	var user domain.User
	err := r.db.QueryRow(context.Background(), query, email).Scan(
		&user.ID, &user.OrganizationID, &user.Email, &user.PasswordHash, &user.FirstName, &user.LastName,
		&user.DisplayName, &user.AvatarURL, &user.Phone, &user.Status, &user.MFAEnabled, &user.MFASecret,
		&user.LastLoginAt, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, appErr.NewNotFound("User")
		}
		return nil, fmt.Errorf("postgres: failed to get user by email: %w", err)
	}

	return &user, nil
}

// Update modifies an existing user.
func (r *UserRepository) Update(user *domain.User) error {
	query := `
		UPDATE users 
		SET 
			email = $1, password_hash = $2, first_name = $3, last_name = $4, 
			display_name = $5, avatar_url = $6, phone = $7, status = $8, 
			mfa_enabled = $9, mfa_secret = $10, updated_at = NOW()
		WHERE id = $11 AND deleted_at IS NULL
		RETURNING updated_at
	`

	err := r.db.QueryRow(context.Background(), query,
		user.Email, user.PasswordHash, user.FirstName, user.LastName,
		user.DisplayName, user.AvatarURL, user.Phone, user.Status,
		user.MFAEnabled, user.MFASecret, user.ID,
	).Scan(&user.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return appErr.NewNotFound("User")
		}
		if IsUniqueViolation(err) {
			return appErr.NewConflict("Email is already in use")
		}
		return fmt.Errorf("postgres: failed to update user: %w", err)
	}

	return nil
}

// Delete logically deletes a user.
func (r *UserRepository) Delete(id uuid.UUID) error {
	query := `
		UPDATE users 
		SET deleted_at = NOW(), status = 'inactive'
		WHERE id = $1 AND deleted_at IS NULL
	`

	tag, err := r.db.Exec(context.Background(), query, id)
	if err != nil {
		return fmt.Errorf("postgres: failed to delete user: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return appErr.NewNotFound("User")
	}

	return nil
}

// List retrieves a paginated list of users.
func (r *UserRepository) List(filter domain.ListFilter) ([]*domain.User, int64, error) {
	ctx := context.Background()
	
	// Base query
	baseQuery := `
		FROM users 
		WHERE deleted_at IS NULL
	`
	args := []interface{}{}
	argCounter := 1

	if filter.OrgID != "" {
		baseQuery += fmt.Sprintf(" AND organization_id = $%d", argCounter)
		args = append(args, filter.OrgID)
		argCounter++
	}

	if filter.Search != "" {
		baseQuery += fmt.Sprintf(" AND (email ILIKE $%d OR display_name ILIKE $%d OR first_name ILIKE $%d OR last_name ILIKE $%d)", argCounter, argCounter, argCounter, argCounter)
		searchPattern := "%" + filter.Search + "%"
		args = append(args, searchPattern)
		argCounter++
	}

	// Count query
	countQuery := "SELECT COUNT(*) " + baseQuery
	var total int64
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("postgres: failed to count users: %w", err)
	}

	// Ensure valid ordering to prevent SQL injection
	sortBy := "created_at"
	sortDir := "DESC"
	
	validSortColumns := map[string]bool{"created_at": true, "email": true, "first_name": true, "last_name": true, "status": true}
	if validSortColumns[filter.SortBy] {
		sortBy = filter.SortBy
	}
	if filter.SortDir == "asc" || filter.SortDir == "ASC" {
		sortDir = "ASC"
	}

	// Select query
	selectQuery := fmt.Sprintf(`
		SELECT 
			id, organization_id, email, password_hash, first_name, last_name, 
			display_name, avatar_url, phone, status, mfa_enabled, mfa_secret, 
			last_login_at, created_at, updated_at
		%s
		ORDER BY %s %s
	`, baseQuery, sortBy, sortDir)

	selectQuery = buildPaginationQuery(selectQuery, filter.Offset(), filter.Limit())

	rows, err := r.db.Query(ctx, selectQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("postgres: failed to query users: %w", err)
	}
	defer rows.Close()

	var users []*domain.User
	for rows.Next() {
		user := &domain.User{}
		err := rows.Scan(
			&user.ID, &user.OrganizationID, &user.Email, &user.PasswordHash, &user.FirstName, &user.LastName,
			&user.DisplayName, &user.AvatarURL, &user.Phone, &user.Status, &user.MFAEnabled, &user.MFASecret,
			&user.LastLoginAt, &user.CreatedAt, &user.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("postgres: failed to scan user row: %w", err)
		}
		users = append(users, user)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("postgres: error iterating user rows: %w", err)
	}

	return users, total, nil
}

// AssignRole assigns a role to a user.
func (r *UserRepository) AssignRole(userID, roleID uuid.UUID) error {
	query := `
		INSERT INTO user_roles (user_id, role_id) 
		VALUES ($1, $2)
		ON CONFLICT DO NOTHING
	`
	_, err := r.db.Exec(context.Background(), query, userID, roleID)
	if err != nil {
		return fmt.Errorf("postgres: failed to assign role: %w", err)
	}
	return nil
}

// RemoveRole removes a role from a user.
func (r *UserRepository) RemoveRole(userID, roleID uuid.UUID) error {
	query := `
		DELETE FROM user_roles 
		WHERE user_id = $1 AND role_id = $2
	`
	_, err := r.db.Exec(context.Background(), query, userID, roleID)
	if err != nil {
		return fmt.Errorf("postgres: failed to remove role: %w", err)
	}
	return nil
}

// GetUserRoles retrieves all roles assigned to a user.
func (r *UserRepository) GetUserRoles(userID uuid.UUID) ([]domain.Role, error) {
	query := `
		SELECT r.id, r.organization_id, r.name, r.display_name, r.description, r.is_system, r.created_at, r.updated_at
		FROM roles r
		JOIN user_roles ur ON r.id = ur.role_id
		WHERE ur.user_id = $1
	`
	
	rows, err := r.db.Query(context.Background(), query, userID)
	if err != nil {
		return nil, fmt.Errorf("postgres: failed to query user roles: %w", err)
	}
	defer rows.Close()

	var roles []domain.Role
	for rows.Next() {
		var role domain.Role
		err := rows.Scan(
			&role.ID, &role.OrganizationID, &role.Name, &role.DisplayName, 
			&role.Description, &role.IsSystem, &role.CreatedAt, &role.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("postgres: failed to scan role row: %w", err)
		}
		roles = append(roles, role)
	}
	
	return roles, nil
}

// GetUserPermissions retrieves all distinct permissions for a user across all their roles.
func (r *UserRepository) GetUserPermissions(userID uuid.UUID) ([]domain.Permission, error) {
	query := `
		SELECT DISTINCT p.id, p.resource, p.action, p.description, p.created_at
		FROM permissions p
		JOIN role_permissions rp ON p.id = rp.permission_id
		JOIN user_roles ur ON rp.role_id = ur.role_id
		WHERE ur.user_id = $1
	`
	
	rows, err := r.db.Query(context.Background(), query, userID)
	if err != nil {
		return nil, fmt.Errorf("postgres: failed to query user permissions: %w", err)
	}
	defer rows.Close()

	var permissions []domain.Permission
	for rows.Next() {
		var perm domain.Permission
		err := rows.Scan(
			&perm.ID, &perm.Resource, &perm.Action, &perm.Description, &perm.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("postgres: failed to scan permission row: %w", err)
		}
		permissions = append(permissions, perm)
	}
	
	return permissions, nil
}

// UpdateLastLogin updates the last_login_at timestamp for a user.
func (r *UserRepository) UpdateLastLogin(id uuid.UUID) error {
	query := `
		UPDATE users 
		SET last_login_at = NOW() 
		WHERE id = $1 AND deleted_at IS NULL
	`
	_, err := r.db.Exec(context.Background(), query, id)
	if err != nil {
		return fmt.Errorf("postgres: failed to update last login: %w", err)
	}
	return nil
}
