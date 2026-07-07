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

// ApprovalHandler handles approval-related routes.
type ApprovalHandler struct {
	approvalService *service.ApprovalService
}

// NewApprovalHandler creates a new ApprovalHandler.
func NewApprovalHandler(approvalService *service.ApprovalService) *ApprovalHandler {
	return &ApprovalHandler{
		approvalService: approvalService,
	}
}

// RegisterRoutes registers approval routes.
func (h *ApprovalHandler) RegisterRoutes(router fiber.Router) {
	approvals := router.Group("/approvals")
	
	approvals.Get("/", h.List)
	approvals.Get("/pending", h.ListPending)
	approvals.Get("/:id", h.Get)
	
	approvals.Post("/:id/approve", h.Approve)
	approvals.Post("/:id/reject", h.Reject)
}

// List handles fetching a paginated list of approvals.
func (h *ApprovalHandler) List(c *fiber.Ctx) error {
	orgID := middleware.GetOrgID(c)
	filter := pagination.FilterFromFiberCtx(c)
	filter.OrgID = orgID.String()

	approvals, total, err := h.approvalService.ListApprovals(c.Context(), filter)
	if err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	return c.JSON(pagination.NewPaginatedResponse(approvals, total, filter))
}

// ListPending handles fetching all pending approvals for an organization.
func (h *ApprovalHandler) ListPending(c *fiber.Ctx) error {
	orgID := middleware.GetOrgID(c)

	approvals, err := h.approvalService.ListPending(c.Context(), orgID)
	if err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	// Filter by user's roles
	userRoles := middleware.GetUserRoles(c)
	var filtered []*domain.Approval
	
	// Admin sees all
	isAdmin := false
	for _, r := range userRoles {
		if r == "admin" {
			isAdmin = true
			break
		}
	}

	if isAdmin {
		return c.JSON(approvals)
	}

	// Others only see what they are allowed to approve
	for _, a := range approvals {
		allowed := false
		for _, requiredRole := range a.RequiredRoles {
			for _, userRole := range userRoles {
				if requiredRole == userRole {
					allowed = true
					break
				}
			}
			if allowed {
				break
			}
		}
		if allowed {
			filtered = append(filtered, a)
		}
	}

	return c.JSON(filtered)
}

// Get handles retrieving an approval by ID.
func (h *ApprovalHandler) Get(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid approval ID", nil)))
	}

	approval, err := h.approvalService.GetApproval(c.Context(), id)
	if err != nil {
		return c.Status(404).JSON(appErr.NewErrorResponse(err))
	}

	if approval.OrganizationID != middleware.GetOrgID(c) {
		return c.Status(404).JSON(appErr.NewErrorResponse(appErr.NewNotFound("Approval")))
	}

	return c.JSON(approval)
}

// ActionRequest represents the payload for approve/reject.
type ActionRequest struct {
	Note string `json:"note"`
}

// Approve handles approving a pending request.
func (h *ApprovalHandler) Approve(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid approval ID", nil)))
	}

	var req ActionRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid request body", nil)))
	}

	userID := middleware.GetUserID(c)
	
	// Check permissions first
	approval, err := h.approvalService.GetApproval(c.Context(), id)
	if err != nil {
		return c.Status(404).JSON(appErr.NewErrorResponse(err))
	}
	
	if err := h.checkReviewPermission(c, approval); err != nil {
		return err
	}

	if err := h.approvalService.Approve(c.Context(), id, userID, req.Note); err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	return c.SendStatus(204)
}

// Reject handles rejecting a pending request.
func (h *ApprovalHandler) Reject(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid approval ID", nil)))
	}

	var req ActionRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid request body", nil)))
	}

	if req.Note == "" {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("A rejection note is required", nil)))
	}

	userID := middleware.GetUserID(c)
	
	// Check permissions first
	approval, err := h.approvalService.GetApproval(c.Context(), id)
	if err != nil {
		return c.Status(404).JSON(appErr.NewErrorResponse(err))
	}
	
	if err := h.checkReviewPermission(c, approval); err != nil {
		return err
	}

	if err := h.approvalService.Reject(c.Context(), id, userID, req.Note); err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	return c.SendStatus(204)
}

// checkReviewPermission verifies if the current user is authorized to review the approval
func (h *ApprovalHandler) checkReviewPermission(c *fiber.Ctx, approval *domain.Approval) error {
	if approval.OrganizationID != middleware.GetOrgID(c) {
		return c.Status(404).JSON(appErr.NewErrorResponse(appErr.NewNotFound("Approval")))
	}
	
	userRoles := middleware.GetUserRoles(c)
	
	// Admin bypass
	for _, r := range userRoles {
		if r == "admin" {
			return nil
		}
	}

	// Check if user has required role
	for _, requiredRole := range approval.RequiredRoles {
		for _, userRole := range userRoles {
			if requiredRole == userRole {
				return nil
			}
		}
	}

	return c.Status(403).JSON(appErr.NewErrorResponse(appErr.NewForbidden("You do not have the required roles to review this request")))
}
