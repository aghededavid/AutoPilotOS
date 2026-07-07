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

// ToolHandler handles tool registry routes.
type ToolHandler struct {
	toolService *service.ToolService
}

// NewToolHandler creates a new ToolHandler.
func NewToolHandler(toolService *service.ToolService) *ToolHandler {
	return &ToolHandler{
		toolService: toolService,
	}
}

// RegisterRoutes registers tool routes.
func (h *ToolHandler) RegisterRoutes(router fiber.Router) {
	tools := router.Group("/tools")
	
	tools.Get("/", h.List)
	tools.Post("/", middleware.RBACMiddleware("admin"), h.Create)
	tools.Get("/stats", h.GetStats)
	tools.Get("/:id", h.Get)
	tools.Put("/:id", middleware.RBACMiddleware("admin"), h.Update)
	tools.Delete("/:id", middleware.RBACMiddleware("admin"), h.Delete)
	
	// Tool executions
	executions := router.Group("/executions")
	executions.Get("/", h.ListExecutions)
}

// List handles fetching a paginated list of tools.
func (h *ToolHandler) List(c *fiber.Ctx) error {
	orgID := middleware.GetOrgID(c)
	filter := pagination.FilterFromFiberCtx(c)
	filter.OrgID = orgID.String()

	tools, total, err := h.toolService.ListTools(c.Context(), filter)
	if err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	return c.JSON(pagination.NewPaginatedResponse(tools, total, filter))
}

// Create handles creating a tool.
func (h *ToolHandler) Create(c *fiber.Ctx) error {
	orgID := middleware.GetOrgID(c)
	
	var tool domain.Tool
	if err := c.BodyParser(&tool); err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid request body", nil)))
	}

	tool.OrganizationID = orgID

	if err := h.toolService.CreateTool(c.Context(), &tool); err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	return c.Status(201).JSON(tool)
}

// Get handles retrieving a tool by ID.
func (h *ToolHandler) Get(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid tool ID", nil)))
	}

	tool, err := h.toolService.GetTool(c.Context(), id)
	if err != nil {
		return c.Status(404).JSON(appErr.NewErrorResponse(err))
	}

	if tool.OrganizationID != middleware.GetOrgID(c) {
		return c.Status(404).JSON(appErr.NewErrorResponse(appErr.NewNotFound("Tool")))
	}

	return c.JSON(tool)
}

// Update handles updating a tool.
func (h *ToolHandler) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid tool ID", nil)))
	}

	tool, err := h.toolService.GetTool(c.Context(), id)
	if err != nil {
		return c.Status(404).JSON(appErr.NewErrorResponse(err))
	}

	if tool.OrganizationID != middleware.GetOrgID(c) {
		return c.Status(404).JSON(appErr.NewErrorResponse(appErr.NewNotFound("Tool")))
	}

	var updateData domain.Tool
	if err := c.BodyParser(&updateData); err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid request body", nil)))
	}

	// Update fields safely
	tool.DisplayName = updateData.DisplayName
	tool.Description = updateData.Description
	tool.Category = updateData.Category
	tool.Status = updateData.Status
	tool.InputSchema = updateData.InputSchema
	tool.OutputSchema = updateData.OutputSchema
	tool.Configuration = updateData.Configuration
	tool.RequiredSecrets = updateData.RequiredSecrets
	tool.Permissions = updateData.Permissions
	tool.RateLimit = updateData.RateLimit
	tool.TimeoutSeconds = updateData.TimeoutSeconds

	if err := h.toolService.UpdateTool(c.Context(), tool); err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	return c.JSON(tool)
}

// Delete handles deleting a tool.
func (h *ToolHandler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid tool ID", nil)))
	}

	if err := h.toolService.DeleteTool(c.Context(), id); err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	return c.SendStatus(204)
}

// ListExecutions handles fetching a paginated list of tool executions.
func (h *ToolHandler) ListExecutions(c *fiber.Ctx) error {
	orgID := middleware.GetOrgID(c)
	filter := pagination.FilterFromFiberCtx(c)
	filter.OrgID = orgID.String()

	execs, total, err := h.toolService.ListExecutions(c.Context(), filter)
	if err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	return c.JSON(pagination.NewPaginatedResponse(execs, total, filter))
}

// GetStats returns statistics for the dashboard.
func (h *ToolHandler) GetStats(c *fiber.Ctx) error {
	orgID := middleware.GetOrgID(c)
	
	stats, err := h.toolService.GetToolStats(c.Context(), orgID)
	if err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	return c.JSON(stats)
}
