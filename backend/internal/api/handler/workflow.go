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

// WorkflowHandler handles workflow and execution routes.
type WorkflowHandler struct {
	wfService *service.WorkflowService
}

// NewWorkflowHandler creates a new WorkflowHandler.
func NewWorkflowHandler(wfService *service.WorkflowService) *WorkflowHandler {
	return &WorkflowHandler{
		wfService: wfService,
	}
}

// RegisterRoutes registers workflow routes.
func (h *WorkflowHandler) RegisterRoutes(router fiber.Router) {
	wfs := router.Group("/workflows")
	
	wfs.Get("/", h.List)
	wfs.Post("/", middleware.RBACMiddleware("admin", "manager"), h.Create)
	wfs.Get("/:id", h.Get)
	wfs.Put("/:id", middleware.RBACMiddleware("admin", "manager"), h.Update)
	wfs.Delete("/:id", middleware.RBACMiddleware("admin"), h.Delete)
	
	wfs.Post("/:id/activate", middleware.RBACMiddleware("admin", "manager"), h.Activate)
	wfs.Post("/:id/deactivate", middleware.RBACMiddleware("admin", "manager"), h.Deactivate)
	
	wfs.Post("/:id/execute", middleware.RBACMiddleware("admin", "manager", "operator"), h.Execute)
	
	// Workflow Runs
	runs := router.Group("/runs")
	runs.Get("/", h.ListRuns)
	runs.Get("/stats", h.GetRunStats)
	runs.Get("/:id", h.GetRun)
	runs.Get("/:id/tasks", h.ListRunTasks)
}

// List handles fetching a paginated list of workflows.
func (h *WorkflowHandler) List(c *fiber.Ctx) error {
	orgID := middleware.GetOrgID(c)
	filter := pagination.FilterFromFiberCtx(c)
	filter.OrgID = orgID.String()

	wfs, total, err := h.wfService.ListWorkflows(c.Context(), filter)
	if err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	return c.JSON(pagination.NewPaginatedResponse(wfs, total, filter))
}

// Create handles creating a workflow.
func (h *WorkflowHandler) Create(c *fiber.Ctx) error {
	orgID := middleware.GetOrgID(c)
	userID := middleware.GetUserID(c)
	
	var wf domain.Workflow
	if err := c.BodyParser(&wf); err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid request body", nil)))
	}

	wf.OrganizationID = orgID
	wf.CreatedBy = userID

	if err := h.wfService.CreateWorkflow(c.Context(), &wf); err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	return c.Status(201).JSON(wf)
}

// Get handles retrieving a workflow by ID.
func (h *WorkflowHandler) Get(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid workflow ID", nil)))
	}

	wf, err := h.wfService.GetWorkflow(c.Context(), id)
	if err != nil {
		return c.Status(404).JSON(appErr.NewErrorResponse(err))
	}

	if wf.OrganizationID != middleware.GetOrgID(c) {
		return c.Status(404).JSON(appErr.NewErrorResponse(appErr.NewNotFound("Workflow")))
	}

	return c.JSON(wf)
}

// Update handles updating a workflow.
func (h *WorkflowHandler) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid workflow ID", nil)))
	}

	wf, err := h.wfService.GetWorkflow(c.Context(), id)
	if err != nil {
		return c.Status(404).JSON(appErr.NewErrorResponse(err))
	}

	if wf.OrganizationID != middleware.GetOrgID(c) {
		return c.Status(404).JSON(appErr.NewErrorResponse(appErr.NewNotFound("Workflow")))
	}

	var updateData domain.Workflow
	if err := c.BodyParser(&updateData); err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid request body", nil)))
	}

	// Update fields safely
	wf.Name = updateData.Name
	wf.Description = updateData.Description
	wf.Category = updateData.Category
	wf.TriggerType = updateData.TriggerType
	wf.TriggerConfig = updateData.TriggerConfig
	wf.Steps = updateData.Steps
	wf.Variables = updateData.Variables
	wf.RetryPolicy = updateData.RetryPolicy
	wf.TimeoutSeconds = updateData.TimeoutSeconds
	wf.Tags = updateData.Tags

	if err := h.wfService.UpdateWorkflow(c.Context(), wf); err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	return c.JSON(wf)
}

// Delete handles logically deleting a workflow.
func (h *WorkflowHandler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid workflow ID", nil)))
	}

	if err := h.wfService.DeleteWorkflow(c.Context(), id); err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	return c.SendStatus(204)
}

// Activate sets a workflow status to active.
func (h *WorkflowHandler) Activate(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid workflow ID", nil)))
	}

	if err := h.wfService.ActivateWorkflow(c.Context(), id); err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	return c.SendStatus(204)
}

// Deactivate sets a workflow status to inactive.
func (h *WorkflowHandler) Deactivate(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid workflow ID", nil)))
	}

	if err := h.wfService.DeactivateWorkflow(c.Context(), id); err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	return c.SendStatus(204)
}

// Execute triggers a workflow execution.
// In a full implementation, this would enqueue the job in Temporal.
func (h *WorkflowHandler) Execute(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid workflow ID", nil)))
	}

	wf, err := h.wfService.GetWorkflow(c.Context(), id)
	if err != nil {
		return c.Status(404).JSON(appErr.NewErrorResponse(err))
	}

	if wf.Status != domain.WorkflowStatusActive {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Workflow is not active", nil)))
	}

	var input map[string]interface{}
	if err := c.BodyParser(&input); err != nil {
		input = make(map[string]interface{})
	}

	// Create run record
	run := &domain.WorkflowRun{
		WorkflowID:     wf.ID,
		OrganizationID: wf.OrganizationID,
		Status:         domain.RunStatusPending,
		TriggerType:    "manual",
		Input:          input,
		TriggeredBy:    middleware.GetUserID(c),
	}

	if err := h.wfService.CreateRun(c.Context(), run); err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	// TODO: Dispatch to Temporal Worker here

	return c.Status(202).JSON(run)
}

// ListRuns handles fetching a paginated list of workflow runs.
func (h *WorkflowHandler) ListRuns(c *fiber.Ctx) error {
	orgID := middleware.GetOrgID(c)
	filter := pagination.FilterFromFiberCtx(c)
	filter.OrgID = orgID.String()

	runs, total, err := h.wfService.ListRuns(c.Context(), filter)
	if err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	return c.JSON(pagination.NewPaginatedResponse(runs, total, filter))
}

// GetRun handles retrieving a workflow run by ID.
func (h *WorkflowHandler) GetRun(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid run ID", nil)))
	}

	run, err := h.wfService.GetRun(c.Context(), id)
	if err != nil {
		return c.Status(404).JSON(appErr.NewErrorResponse(err))
	}

	if run.OrganizationID != middleware.GetOrgID(c) {
		return c.Status(404).JSON(appErr.NewErrorResponse(appErr.NewNotFound("Workflow Run")))
	}

	return c.JSON(run)
}

// GetRunStats returns statistics for the dashboard.
func (h *WorkflowHandler) GetRunStats(c *fiber.Ctx) error {
	orgID := middleware.GetOrgID(c)
	
	stats, err := h.wfService.GetRunStats(c.Context(), orgID)
	if err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	return c.JSON(stats)
}

// ListRunTasks retrieves all tasks for a specific run.
func (h *WorkflowHandler) ListRunTasks(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid run ID", nil)))
	}

	tasks, err := h.wfService.ListTasksByRun(c.Context(), id)
	if err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	return c.JSON(tasks)
}
