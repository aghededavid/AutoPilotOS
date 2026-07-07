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

// RoleRepository implements domain.RoleRepository.
type RoleRepository struct {
	db DBTX
}

// NewRoleRepository creates a new RoleRepository.
func NewRoleRepository(db DBTX) *RoleRepository {
	return &RoleRepository{db: db}
}

// CreateRole inserts a new role.
func (r *RoleRepository) CreateRole(role *domain.Role) error {
	query := `
		INSERT INTO roles (
			organization_id, name, display_name, description, is_system
		) VALUES (
			$1, $2, $3, $4, $5
		) RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(context.Background(), query,
		role.OrganizationID, role.Name, role.DisplayName, role.Description, role.IsSystem,
	).Scan(&role.ID, &role.CreatedAt, &role.UpdatedAt)

	if err != nil {
		if IsUniqueViolation(err) {
			return appErr.NewConflict(fmt.Sprintf("Role '%s' already exists in this organization", role.Name))
		}
		return fmt.Errorf("postgres: failed to create role: %w", err)
	}

	return nil
}

// GetRoleByID retrieves a role by ID.
func (r *RoleRepository) GetRoleByID(id uuid.UUID) (*domain.Role, error) {
	query := `
		SELECT 
			id, organization_id, name, display_name, description, is_system, created_at, updated_at
		FROM roles 
		WHERE id = $1
	`

	var role domain.Role
	err := r.db.QueryRow(context.Background(), query, id).Scan(
		&role.ID, &role.OrganizationID, &role.Name, &role.DisplayName, 
		&role.Description, &role.IsSystem, &role.CreatedAt, &role.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, appErr.NewNotFound("Role")
		}
		return nil, fmt.Errorf("postgres: failed to get role by id: %w", err)
	}

	return &role, nil
}

// GetRoleByName retrieves a role by name within an organization.
func (r *RoleRepository) GetRoleByName(orgID uuid.UUID, name string) (*domain.Role, error) {
	query := `
		SELECT 
			id, organization_id, name, display_name, description, is_system, created_at, updated_at
		FROM roles 
		WHERE organization_id = $1 AND name = $2
	`

	var role domain.Role
	err := r.db.QueryRow(context.Background(), query, orgID, name).Scan(
		&role.ID, &role.OrganizationID, &role.Name, &role.DisplayName, 
		&role.Description, &role.IsSystem, &role.CreatedAt, &role.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, appErr.NewNotFound(fmt.Sprintf("Role '%s'", name))
		}
		return nil, fmt.Errorf("postgres: failed to get role by name: %w", err)
	}

	return &role, nil
}

// UpdateRole modifies an existing role.
func (r *RoleRepository) UpdateRole(role *domain.Role) error {
	query := `
		UPDATE roles 
		SET 
			name = $1, display_name = $2, description = $3, is_system = $4, updated_at = NOW()
		WHERE id = $5
		RETURNING updated_at
	`

	err := r.db.QueryRow(context.Background(), query,
		role.Name, role.DisplayName, role.Description, role.IsSystem, role.ID,
	).Scan(&role.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return appErr.NewNotFound("Role")
		}
		if IsUniqueViolation(err) {
			return appErr.NewConflict(fmt.Sprintf("Role '%s' already exists in this organization", role.Name))
		}
		return fmt.Errorf("postgres: failed to update role: %w", err)
	}

	return nil
}

// DeleteRole removes a role.
func (r *RoleRepository) DeleteRole(id uuid.UUID) error {
	query := `DELETE FROM roles WHERE id = $1 AND is_system = false`

	tag, err := r.db.Exec(context.Background(), query, id)
	if err != nil {
		if IsForeignKeyViolation(err) {
			return appErr.NewConflict("Cannot delete role because it is assigned to users")
		}
		return fmt.Errorf("postgres: failed to delete role: %w", err)
	}

	if tag.RowsAffected() == 0 {
		// Check if it's a system role
		role, err := r.GetRoleByID(id)
		if err == nil && role.IsSystem {
			return appErr.NewConflict("System roles cannot be deleted")
		}
		return appErr.NewNotFound("Role")
	}

	return nil
}

// ListRoles retrieves a paginated list of roles.
func (r *RoleRepository) ListRoles(filter domain.ListFilter) ([]*domain.Role, int64, error) {
	ctx := context.Background()
	
	baseQuery := `FROM roles WHERE 1=1`
	var args []interface{}
	argCounter := 1

	if filter.OrgID != "" {
		baseQuery += fmt.Sprintf(" AND organization_id = $%d", argCounter)
		args = append(args, filter.OrgID)
		argCounter++
	}

	if filter.Search != "" {
		baseQuery += fmt.Sprintf(" AND (name ILIKE $%d OR display_name ILIKE $%d)", argCounter, argCounter)
		searchPattern := "%" + filter.Search + "%"
		args = append(args, searchPattern, searchPattern)
		argCounter += 2
	}

	// Count query
	countQuery := "SELECT COUNT(*) " + baseQuery
	var total int64
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("postgres: failed to count roles: %w", err)
	}

	// Select query
	selectQuery := fmt.Sprintf(`
		SELECT 
			id, organization_id, name, display_name, description, is_system, created_at, updated_at
		%s
		ORDER BY name ASC
	`, baseQuery)

	selectQuery = buildPaginationQuery(selectQuery, filter.Offset(), filter.Limit())

	rows, err := r.db.Query(ctx, selectQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("postgres: failed to query roles: %w", err)
	}
	defer rows.Close()

	var roles []*domain.Role
	for rows.Next() {
		role := &domain.Role{}
		err := rows.Scan(
			&role.ID, &role.OrganizationID, &role.Name, &role.DisplayName, 
			&role.Description, &role.IsSystem, &role.CreatedAt, &role.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("postgres: failed to scan role row: %w", err)
		}
		roles = append(roles, role)
	}

	return roles, total, nil
}

// CreatePermission inserts a new permission.
func (r *RoleRepository) CreatePermission(perm *domain.Permission) error {
	query := `
		INSERT INTO permissions (
			resource, action, description
		) VALUES (
			$1, $2, $3
		) RETURNING id, created_at
	`

	err := r.db.QueryRow(context.Background(), query,
		perm.Resource, perm.Action, perm.Description,
	).Scan(&perm.ID, &perm.CreatedAt)

	if err != nil {
		if IsUniqueViolation(err) {
			return appErr.NewConflict(fmt.Sprintf("Permission '%s:%s' already exists", perm.Resource, perm.Action))
		}
		return fmt.Errorf("postgres: failed to create permission: %w", err)
	}

	return nil
}

// GetPermissionByID retrieves a permission by ID.
func (r *RoleRepository) GetPermissionByID(id uuid.UUID) (*domain.Permission, error) {
	query := `
		SELECT 
			id, resource, action, description, created_at
		FROM permissions 
		WHERE id = $1
	`

	var perm domain.Permission
	err := r.db.QueryRow(context.Background(), query, id).Scan(
		&perm.ID, &perm.Resource, &perm.Action, &perm.Description, &perm.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, appErr.NewNotFound("Permission")
		}
		return nil, fmt.Errorf("postgres: failed to get permission by id: %w", err)
	}

	return &perm, nil
}

// ListPermissions retrieves all system permissions.
func (r *RoleRepository) ListPermissions() ([]*domain.Permission, error) {
	query := `
		SELECT 
			id, resource, action, description, created_at
		FROM permissions 
		ORDER BY resource ASC, action ASC
	`

	rows, err := r.db.Query(context.Background(), query)
	if err != nil {
		return nil, fmt.Errorf("postgres: failed to query permissions: %w", err)
	}
	defer rows.Close()

	var permissions []*domain.Permission
	for rows.Next() {
		perm := &domain.Permission{}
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

// AssignPermissionToRole maps a permission to a role.
func (r *RoleRepository) AssignPermissionToRole(roleID, permissionID uuid.UUID) error {
	query := `
		INSERT INTO role_permissions (role_id, permission_id) 
		VALUES ($1, $2)
		ON CONFLICT DO NOTHING
	`
	_, err := r.db.Exec(context.Background(), query, roleID, permissionID)
	if err != nil {
		return fmt.Errorf("postgres: failed to assign permission: %w", err)
	}
	return nil
}

// RemovePermissionFromRole removes a permission from a role.
func (r *RoleRepository) RemovePermissionFromRole(roleID, permissionID uuid.UUID) error {
	query := `
		DELETE FROM role_permissions 
		WHERE role_id = $1 AND permission_id = $2
	`
	_, err := r.db.Exec(context.Background(), query, roleID, permissionID)
	if err != nil {
		return fmt.Errorf("postgres: failed to remove permission: %w", err)
	}
	return nil
}

// GetRolePermissions retrieves all permissions mapped to a specific role.
func (r *RoleRepository) GetRolePermissions(roleID uuid.UUID) ([]domain.Permission, error) {
	query := `
		SELECT p.id, p.resource, p.action, p.description, p.created_at
		FROM permissions p
		JOIN role_permissions rp ON p.id = rp.permission_id
		WHERE rp.role_id = $1
		ORDER BY p.resource ASC, p.action ASC
	`
	
	rows, err := r.db.Query(context.Background(), query, roleID)
	if err != nil {
		return nil, fmt.Errorf("postgres: failed to query role permissions: %w", err)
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
