package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/autopilot-ai/autopilot/internal/domain"
	appErr "github.com/autopilot-ai/autopilot/pkg/errors"
)

// OrganizationService handles business logic for organizations.
type OrganizationService struct {
	orgRepo  domain.OrganizationRepository
	roleRepo domain.RoleRepository
}

// NewOrganizationService creates a new OrganizationService.
func NewOrganizationService(orgRepo domain.OrganizationRepository, roleRepo domain.RoleRepository) *OrganizationService {
	return &OrganizationService{
		orgRepo:  orgRepo,
		roleRepo: roleRepo,
	}
}

// CreateOrganization creates a new organization and provisions default roles.
func (s *OrganizationService) CreateOrganization(ctx context.Context, name, plan string) (*domain.Organization, error) {
	slug := generateSlug(name)
	
	// Create org
	org := &domain.Organization{
		Name:     name,
		Slug:     slug,
		Plan:     plan,
		IsActive: true,
		Settings: map[string]interface{}{
			"allow_public_workflows": false,
			"default_timezone":       "UTC",
		},
	}

	if err := s.orgRepo.Create(org); err != nil {
		return nil, err
	}

	// Provision default roles
	err := s.provisionDefaultRoles(ctx, org.ID)
	if err != nil {
		// Attempt rollback (best effort)
		_ = s.orgRepo.Delete(org.ID)
		return nil, fmt.Errorf("failed to provision default roles: %w", err)
	}

	return org, nil
}

// provisionDefaultRoles creates admin, manager, and operator roles for a new organization.
func (s *OrganizationService) provisionDefaultRoles(ctx context.Context, orgID uuid.UUID) error {
	roles := []struct {
		Name        string
		DisplayName string
		Description string
	}{
		{"admin", "Administrator", "Full access to all resources"},
		{"manager", "Manager", "Can manage workflows and approve actions"},
		{"operator", "Operator", "Can execute workflows and use tools"},
		{"viewer", "Viewer", "Read-only access"},
	}

	for _, r := range roles {
		role := &domain.Role{
			OrganizationID: orgID,
			Name:           r.Name,
			DisplayName:    r.DisplayName,
			Description:    r.Description,
			IsSystem:       true,
		}
		if err := s.roleRepo.CreateRole(role); err != nil {
			return err
		}
	}

	return nil
}

// GetOrganization retrieves an organization by ID.
func (s *OrganizationService) GetOrganization(ctx context.Context, id uuid.UUID) (*domain.Organization, error) {
	return s.orgRepo.GetByID(id)
}

// GetOrganizationBySlug retrieves an organization by slug.
func (s *OrganizationService) GetOrganizationBySlug(ctx context.Context, slug string) (*domain.Organization, error) {
	return s.orgRepo.GetBySlug(slug)
}

// UpdateOrganization modifies an existing organization.
func (s *OrganizationService) UpdateOrganization(ctx context.Context, org *domain.Organization) error {
	return s.orgRepo.Update(org)
}

// DeleteOrganization logically deletes an organization.
func (s *OrganizationService) DeleteOrganization(ctx context.Context, id uuid.UUID) error {
	return s.orgRepo.Delete(id)
}

// ListOrganizations retrieves a paginated list of organizations.
func (s *OrganizationService) ListOrganizations(ctx context.Context, filter domain.ListFilter) ([]*domain.Organization, int64, error) {
	return s.orgRepo.List(filter)
}

// UpdateSettings updates the settings for an organization.
func (s *OrganizationService) UpdateSettings(ctx context.Context, id uuid.UUID, settings map[string]interface{}) error {
	org, err := s.orgRepo.GetByID(id)
	if err != nil {
		return err
	}

	// Merge new settings with existing
	if org.Settings == nil {
		org.Settings = make(map[string]interface{})
	}
	
	for k, v := range settings {
		org.Settings[k] = v
	}

	return s.orgRepo.Update(org)
}

// generateSlug creates a URL-friendly slug from a name.
func generateSlug(name string) string {
	slug := strings.ToLower(name)
	slug = strings.ReplaceAll(slug, " ", "-")
	
	// Fast replacement for common punctuation
	replacements := []string{".", ",", "!", "?", "@", "#", "$", "%", "^", "&", "*", "(", ")", "+", "=", "[", "]", "{", "}", "\\", "|", ";", ":", "'", "\"", "<", ">", "/", "`", "~"}
	for _, r := range replacements {
		slug = strings.ReplaceAll(slug, r, "")
	}
	
	// Reduce multiple hyphens to a single hyphen
	for strings.Contains(slug, "--") {
		slug = strings.ReplaceAll(slug, "--", "-")
	}
	
	return strings.Trim(slug, "-")
}
