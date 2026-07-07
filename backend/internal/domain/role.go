package domain

import (
	"time"

	"github.com/google/uuid"
)

// Role represents an RBAC role within an organization.
type Role struct {
	ID             uuid.UUID    `json:"id" db:"id"`
	OrganizationID uuid.UUID    `json:"organization_id" db:"organization_id"`
	Name           string       `json:"name" db:"name"`
	DisplayName    string       `json:"display_name" db:"display_name"`
	Description    string       `json:"description" db:"description"`
	IsSystem       bool         `json:"is_system" db:"is_system"`
	CreatedAt      time.Time    `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at" db:"updated_at"`
	Permissions    []Permission `json:"permissions,omitempty" db:"-"`
}

// Permission represents a granular permission that can be assigned to roles.
type Permission struct {
	ID          uuid.UUID `json:"id" db:"id"`
	Resource    string    `json:"resource" db:"resource"`
	Action      string    `json:"action" db:"action"`
	Description string    `json:"description" db:"description"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// PermissionKey returns a combined resource:action key used for RBAC checks.
func (p Permission) PermissionKey() string {
	return p.Resource + ":" + p.Action
}

// SystemRoles defines the default roles created for every organization.
var SystemRoles = []struct {
	Name        string
	DisplayName string
	Description string
}{
	{"admin", "Administrator", "Full access to all resources and settings"},
	{"manager", "Manager", "Can manage workflows, approve actions, and view reports"},
	{"operator", "Operator", "Can execute workflows and use tools"},
	{"viewer", "Viewer", "Read-only access to dashboards and execution history"},
	{"agent", "AI Agent", "Service account role for autonomous agent operations"},
}

// DefaultPermissions defines all permissions available in the system.
var DefaultPermissions = []struct {
	Resource    string
	Action      string
	Description string
}{
	{"users", "create", "Create new users"},
	{"users", "read", "View user profiles"},
	{"users", "update", "Update user profiles"},
	{"users", "delete", "Delete users"},
	{"roles", "create", "Create roles"},
	{"roles", "read", "View roles"},
	{"roles", "update", "Update roles"},
	{"roles", "delete", "Delete roles"},
	{"workflows", "create", "Create workflow definitions"},
	{"workflows", "read", "View workflow definitions"},
	{"workflows", "update", "Update workflow definitions"},
	{"workflows", "delete", "Delete workflow definitions"},
	{"workflows", "execute", "Trigger workflow execution"},
	{"executions", "read", "View execution history"},
	{"executions", "cancel", "Cancel running executions"},
	{"tools", "create", "Register new tools"},
	{"tools", "read", "View tool registry"},
	{"tools", "update", "Update tool configurations"},
	{"tools", "delete", "Remove tools"},
	{"tools", "execute", "Execute tools directly"},
	{"approvals", "read", "View pending approvals"},
	{"approvals", "approve", "Approve pending actions"},
	{"approvals", "reject", "Reject pending actions"},
	{"approvals", "delegate", "Delegate approvals to others"},
	{"secrets", "create", "Create secrets"},
	{"secrets", "read", "View secret metadata"},
	{"secrets", "update", "Update secrets"},
	{"secrets", "delete", "Delete secrets"},
	{"audit", "read", "View audit logs"},
	{"settings", "read", "View organization settings"},
	{"settings", "update", "Update organization settings"},
	{"agent", "chat", "Interact with the AI agent"},
	{"agent", "configure", "Configure AI agent behavior"},
	{"notifications", "read", "View notifications"},
	{"notifications", "manage", "Manage notification settings"},
	{"dashboard", "read", "View dashboard analytics"},
}

// RoleRepository defines the data access interface for roles and permissions.
type RoleRepository interface {
	CreateRole(role *Role) error
	GetRoleByID(id uuid.UUID) (*Role, error)
	GetRoleByName(orgID uuid.UUID, name string) (*Role, error)
	UpdateRole(role *Role) error
	DeleteRole(id uuid.UUID) error
	ListRoles(filter ListFilter) ([]*Role, int64, error)
	CreatePermission(perm *Permission) error
	GetPermissionByID(id uuid.UUID) (*Permission, error)
	ListPermissions() ([]*Permission, error)
	AssignPermissionToRole(roleID, permissionID uuid.UUID) error
	RemovePermissionFromRole(roleID, permissionID uuid.UUID) error
	GetRolePermissions(roleID uuid.UUID) ([]Permission, error)
}
