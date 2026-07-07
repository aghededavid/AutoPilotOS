package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/autopilot-ai/autopilot/internal/domain"
	"github.com/autopilot-ai/autopilot/pkg/crypto"
	appErr "github.com/autopilot-ai/autopilot/pkg/errors"
)

// UserService handles business logic for users.
type UserService struct {
	userRepo domain.UserRepository
	orgRepo  domain.OrganizationRepository
}

// NewUserService creates a new UserService.
func NewUserService(userRepo domain.UserRepository, orgRepo domain.OrganizationRepository) *UserService {
	return &UserService{
		userRepo: userRepo,
		orgRepo:  orgRepo,
	}
}

// CreateUser creates a new user within an organization.
func (s *UserService) CreateUser(ctx context.Context, orgID uuid.UUID, email, password, firstName, lastName string) (*domain.User, error) {
	// Verify organization exists and is active
	org, err := s.orgRepo.GetByID(orgID)
	if err != nil {
		return nil, fmt.Errorf("failed to get organization: %w", err)
	}
	if !org.IsActive {
		return nil, appErr.NewForbidden("Organization is inactive")
	}

	// Hash password
	hashedPassword, err := crypto.HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	displayName := fmt.Sprintf("%s %s", firstName, lastName)

	user := &domain.User{
		OrganizationID: orgID,
		Email:          email,
		PasswordHash:   hashedPassword,
		FirstName:      firstName,
		LastName:       lastName,
		DisplayName:    displayName,
		Status:         domain.UserStatusActive,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

// GetUser retrieves a user by ID.
func (s *UserService) GetUser(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	return s.userRepo.GetByID(id)
}

// GetUserByEmail retrieves a user by email.
func (s *UserService) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	return s.userRepo.GetByEmail(email)
}

// Authenticate verifies a user's credentials and returns the user if valid.
func (s *UserService) Authenticate(ctx context.Context, email, password string) (*domain.User, error) {
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return nil, appErr.NewUnauthorized("Invalid credentials")
	}

	if user.Status != domain.UserStatusActive {
		return nil, appErr.NewForbidden("User account is inactive")
	}

	if !crypto.CheckPasswordHash(password, user.PasswordHash) {
		return nil, appErr.NewUnauthorized("Invalid credentials")
	}

	// Verify organization is active
	org, err := s.orgRepo.GetByID(user.OrganizationID)
	if err != nil || !org.IsActive {
		return nil, appErr.NewForbidden("Organization is inactive")
	}

	// Update last login (fire and forget)
	_ = s.userRepo.UpdateLastLogin(user.ID)

	return user, nil
}

// UpdateUser modifies an existing user.
func (s *UserService) UpdateUser(ctx context.Context, user *domain.User) error {
	return s.userRepo.Update(user)
}

// ChangePassword changes a user's password.
func (s *UserService) ChangePassword(ctx context.Context, userID uuid.UUID, oldPassword, newPassword string) error {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return err
	}

	if !crypto.CheckPasswordHash(oldPassword, user.PasswordHash) {
		return appErr.NewUnauthorized("Invalid current password")
	}

	hashedPassword, err := crypto.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("failed to hash new password: %w", err)
	}

	user.PasswordHash = hashedPassword
	return s.userRepo.Update(user)
}

// DeleteUser logically deletes a user.
func (s *UserService) DeleteUser(ctx context.Context, id uuid.UUID) error {
	return s.userRepo.Delete(id)
}

// ListUsers retrieves a paginated list of users.
func (s *UserService) ListUsers(ctx context.Context, filter domain.ListFilter) ([]*domain.User, int64, error) {
	return s.userRepo.List(filter)
}

// AssignRole assigns a role to a user.
func (s *UserService) AssignRole(ctx context.Context, userID, roleID uuid.UUID) error {
	return s.userRepo.AssignRole(userID, roleID)
}

// RemoveRole removes a role from a user.
func (s *UserService) RemoveRole(ctx context.Context, userID, roleID uuid.UUID) error {
	return s.userRepo.RemoveRole(userID, roleID)
}

// GetUserRoles retrieves a user's roles.
func (s *UserService) GetUserRoles(ctx context.Context, userID uuid.UUID) ([]domain.Role, error) {
	return s.userRepo.GetUserRoles(userID)
}

// GetUserPermissions retrieves a user's permissions.
func (s *UserService) GetUserPermissions(ctx context.Context, userID uuid.UUID) ([]domain.Permission, error) {
	return s.userRepo.GetUserPermissions(userID)
}

// CheckPermission checks if a user has a specific permission.
func (s *UserService) CheckPermission(ctx context.Context, userID uuid.UUID, resource, action string) (bool, error) {
	permissions, err := s.userRepo.GetUserPermissions(userID)
	if err != nil {
		return false, err
	}

	for _, p := range permissions {
		if p.Resource == resource && p.Action == action {
			return true, nil
		}
	}

	// Fallback to checking admin role
	roles, err := s.userRepo.GetUserRoles(userID)
	if err != nil {
		return false, err
	}

	for _, r := range roles {
		if r.Name == "admin" {
			return true, nil
		}
	}

	return false, nil
}
