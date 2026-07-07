package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/autopilot-ai/autopilot/internal/domain"
	"github.com/autopilot-ai/autopilot/internal/middleware"
	"github.com/autopilot-ai/autopilot/internal/service"
	appErr "github.com/autopilot-ai/autopilot/pkg/errors"
	"github.com/autopilot-ai/autopilot/pkg/pagination"
)

// OrganizationHandler handles organization routes.
type OrganizationHandler struct {
	orgService *service.OrganizationService
}

// NewOrganizationHandler creates a new OrganizationHandler.
func NewOrganizationHandler(orgService *service.OrganizationService) *OrganizationHandler {
	return &OrganizationHandler{
		orgService: orgService,
	}
}

// RegisterRoutes registers organization routes.
func (h *OrganizationHandler) RegisterRoutes(router fiber.Router) {
	orgs := router.Group("/organizations")
	
	orgs.Get("/", middleware.RBACMiddleware("admin"), h.List)
	orgs.Post("/", middleware.RBACMiddleware("admin"), h.Create)
	
	// Org-specific routes (tenant context)
	org := orgs.Group("/:id")
	org.Get("/", h.Get)
	org.Put("/", middleware.RBACMiddleware("admin"), h.Update)
	org.Delete("/", middleware.RBACMiddleware("admin"), h.Delete)
	org.Put("/settings", middleware.RBACMiddleware("admin"), h.UpdateSettings)
}

// List handles fetching a paginated list of organizations.
func (h *OrganizationHandler) List(c *fiber.Ctx) error {
	filter := pagination.FilterFromFiberCtx(c)

	orgs, total, err := h.orgService.ListOrganizations(c.Context(), filter)
	if err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	return c.JSON(pagination.NewPaginatedResponse(orgs, total, filter))
}

// Create handles creating an organization.
func (h *OrganizationHandler) Create(c *fiber.Ctx) error {
	type request struct {
		Name string `json:"name" validate:"required"`
		Plan string `json:"plan" validate:"required"`
	}

	var req request
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid request body", nil)))
	}

	org, err := h.orgService.CreateOrganization(c.Context(), req.Name, req.Plan)
	if err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	return c.Status(201).JSON(org)
}

// Get handles retrieving an organization by ID.
func (h *OrganizationHandler) Get(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid organization ID", nil)))
	}

	// Ensure caller is requesting their own org or is a system admin
	callerOrgID := middleware.GetOrgID(c)
	if callerOrgID != id {
		// Verify system admin here if needed
		return c.Status(403).JSON(appErr.NewErrorResponse(appErr.NewForbidden("You can only access your own organization")))
	}

	org, err := h.orgService.GetOrganization(c.Context(), id)
	if err != nil {
		return c.Status(404).JSON(appErr.NewErrorResponse(err))
	}

	return c.JSON(org)
}

// Update handles updating an organization.
func (h *OrganizationHandler) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid organization ID", nil)))
	}

	callerOrgID := middleware.GetOrgID(c)
	if callerOrgID != id {
		return c.Status(403).JSON(appErr.NewErrorResponse(appErr.NewForbidden("You can only modify your own organization")))
	}

	org, err := h.orgService.GetOrganization(c.Context(), id)
	if err != nil {
		return c.Status(404).JSON(appErr.NewErrorResponse(err))
	}

	var updateData domain.Organization
	if err := c.BodyParser(&updateData); err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid request body", nil)))
	}

	// Apply updates
	if updateData.Name != "" {
		org.Name = updateData.Name
	}
	if updateData.Description != "" {
		org.Description = updateData.Description
	}
	if updateData.LogoURL != "" {
		org.LogoURL = updateData.LogoURL
	}

	if err := h.orgService.UpdateOrganization(c.Context(), org); err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	return c.JSON(org)
}

// Delete handles deleting an organization.
func (h *OrganizationHandler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid organization ID", nil)))
	}

	if err := h.orgService.DeleteOrganization(c.Context(), id); err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	return c.SendStatus(204)
}

// UpdateSettings handles updating organization settings.
func (h *OrganizationHandler) UpdateSettings(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid organization ID", nil)))
	}

	var settings map[string]interface{}
	if err := c.BodyParser(&settings); err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid request body", nil)))
	}

	if err := h.orgService.UpdateSettings(c.Context(), id, settings); err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	return c.SendStatus(204)
}
