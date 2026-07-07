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

// UserHandler handles user-related routes.
type UserHandler struct {
	userService *service.UserService
}

// NewUserHandler creates a new UserHandler.
func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// RegisterRoutes registers user routes.
func (h *UserHandler) RegisterRoutes(router fiber.Router) {
	users := router.Group("/users")
	
	users.Get("/", h.List)
	users.Post("/", middleware.RBACMiddleware("admin"), h.Create)
	users.Get("/:id", h.Get)
	users.Put("/:id", h.Update)
	users.Delete("/:id", middleware.RBACMiddleware("admin"), h.Delete)
	
	users.Get("/:id/roles", h.GetRoles)
	users.Post("/:id/roles", middleware.RBACMiddleware("admin"), h.AssignRole)
	users.Delete("/:id/roles/:roleId", middleware.RBACMiddleware("admin"), h.RemoveRole)
}

// List handles fetching a paginated list of users.
func (h *UserHandler) List(c *fiber.Ctx) error {
	orgID := middleware.GetOrgID(c)
	filter := pagination.FilterFromFiberCtx(c)
	filter.OrgID = orgID.String()

	users, total, err := h.userService.ListUsers(c.Context(), filter)
	if err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	// Strip sensitive data
	for _, u := range users {
		u.PasswordHash = ""
		u.MFASecret = ""
	}

	return c.JSON(pagination.NewPaginatedResponse(users, total, filter))
}

// Create handles the creation of a new user.
func (h *UserHandler) Create(c *fiber.Ctx) error {
	orgID := middleware.GetOrgID(c)
	
	type request struct {
		Email     string `json:"email"`
		Password  string `json:"password"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
	}

	var req request
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid request body", nil)))
	}

	user, err := h.userService.CreateUser(c.Context(), orgID, req.Email, req.Password, req.FirstName, req.LastName)
	if err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	user.PasswordHash = ""
	user.MFASecret = ""

	return c.Status(201).JSON(user)
}

// Get handles retrieving a user by ID.
func (h *UserHandler) Get(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid user ID", nil)))
	}

	user, err := h.userService.GetUser(c.Context(), id)
	if err != nil {
		return c.Status(404).JSON(appErr.NewErrorResponse(err))
	}

	// Ensure user belongs to the same org
	orgID := middleware.GetOrgID(c)
	if user.OrganizationID != orgID {
		return c.Status(404).JSON(appErr.NewErrorResponse(appErr.NewNotFound("User")))
	}

	user.PasswordHash = ""
	user.MFASecret = ""

	return c.JSON(user)
}

// Update handles updating a user.
func (h *UserHandler) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid user ID", nil)))
	}

	// Ensure caller is the user or an admin
	callerID := middleware.GetUserID(c)
	roles := middleware.GetUserRoles(c)
	isAdmin := false
	for _, r := range roles {
		if r == "admin" {
			isAdmin = true
			break
		}
	}

	if callerID != id && !isAdmin {
		return c.Status(403).JSON(appErr.NewErrorResponse(appErr.NewForbidden("You can only update your own profile")))
	}

	user, err := h.userService.GetUser(c.Context(), id)
	if err != nil {
		return c.Status(404).JSON(appErr.NewErrorResponse(err))
	}

	var updateData domain.User
	if err := c.BodyParser(&updateData); err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid request body", nil)))
	}

	// Apply updates
	if updateData.FirstName != "" {
		user.FirstName = updateData.FirstName
	}
	if updateData.LastName != "" {
		user.LastName = updateData.LastName
	}
	if updateData.DisplayName != "" {
		user.DisplayName = updateData.DisplayName
	}

	if err := h.userService.UpdateUser(c.Context(), user); err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	user.PasswordHash = ""
	user.MFASecret = ""

	return c.JSON(user)
}

// Delete handles deleting a user.
func (h *UserHandler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid user ID", nil)))
	}

	if err := h.userService.DeleteUser(c.Context(), id); err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	return c.SendStatus(204)
}

// GetRoles handles retrieving roles for a user.
func (h *UserHandler) GetRoles(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid user ID", nil)))
	}

	roles, err := h.userService.GetUserRoles(c.Context(), id)
	if err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	return c.JSON(roles)
}

// AssignRole handles assigning a role to a user.
func (h *UserHandler) AssignRole(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid user ID", nil)))
	}

	type request struct {
		RoleID uuid.UUID `json:"role_id"`
	}

	var req request
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid request body", nil)))
	}

	if err := h.userService.AssignRole(c.Context(), id, req.RoleID); err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	return c.SendStatus(204)
}

// RemoveRole handles removing a role from a user.
func (h *UserHandler) RemoveRole(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid user ID", nil)))
	}

	roleID, err := uuid.Parse(c.Params("roleId"))
	if err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid role ID", nil)))
	}

	if err := h.userService.RemoveRole(c.Context(), id, roleID); err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	return c.SendStatus(204)
}
