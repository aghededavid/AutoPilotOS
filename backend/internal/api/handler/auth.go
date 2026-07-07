package handler

import (
	"github.com/gofiber/fiber/v2"

	"github.com/autopilot-ai/autopilot/internal/domain"
	"github.com/autopilot-ai/autopilot/internal/middleware"
	"github.com/autopilot-ai/autopilot/internal/service"
	appErr "github.com/autopilot-ai/autopilot/pkg/errors"
)

// AuthHandler handles authentication routes.
type AuthHandler struct {
	userService  *service.UserService
	accessSecret string
	refreshSecret string
}

// NewAuthHandler creates a new AuthHandler.
func NewAuthHandler(userService *service.UserService, accessSecret, refreshSecret string) *AuthHandler {
	return &AuthHandler{
		userService:  userService,
		accessSecret: accessSecret,
		refreshSecret: refreshSecret,
	}
}

// RegisterRoutes registers auth routes.
func (h *AuthHandler) RegisterRoutes(router fiber.Router) {
	auth := router.Group("/auth")
	auth.Post("/login", h.Login)
	auth.Post("/refresh", h.Refresh)
	
	// Protected auth routes
	protected := auth.Group("", middleware.AuthMiddleware(h.accessSecret))
	protected.Get("/me", h.Me)
	protected.Post("/logout", h.Logout)
}

// LoginRequest represents the login payload.
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// LoginResponse represents the login response.
type LoginResponse struct {
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	User         *domain.User `json:"user"`
}

// Login handles user authentication.
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(appErr.NewErrorResponse(appErr.NewValidationError("Invalid request body", nil)))
	}

	user, err := h.userService.Authenticate(c.Context(), req.Email, req.Password)
	if err != nil {
		return c.Status(401).JSON(appErr.NewErrorResponse(err))
	}

	roles, err := h.userService.GetUserRoles(c.Context(), user.ID)
	if err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	var roleNames []string
	for _, r := range roles {
		roleNames = append(roleNames, r.Name)
	}

	// Generate tokens
	// In production, durations should come from config
	accessToken, err := middleware.GenerateAccessToken(user.ID, user.OrganizationID, user.Email, roleNames, h.accessSecret, 15*60*1000000000) // 15 mins
	if err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	refreshToken, err := middleware.GenerateRefreshToken(user.ID, h.refreshSecret, 7*24*60*60*1000000000) // 7 days
	if err != nil {
		return c.Status(500).JSON(appErr.NewErrorResponse(err))
	}

	// Remove sensitive info before returning
	user.PasswordHash = ""
	user.MFASecret = ""

	// Set refresh token in HttpOnly cookie
	c.Cookie(&fiber.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Path:     "/",
		MaxAge:   7 * 24 * 60 * 60,
		Secure:   true,
		HTTPOnly: true,
		SameSite: "Strict",
	})

	return c.JSON(LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         user,
	})
}

// Me returns the currently authenticated user's profile.
func (h *AuthHandler) Me(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)

	user, err := h.userService.GetUser(c.Context(), userID)
	if err != nil {
		return c.Status(404).JSON(appErr.NewErrorResponse(err))
	}

	user.PasswordHash = ""
	user.MFASecret = ""

	return c.JSON(user)
}

// Refresh handles token refresh using the HttpOnly cookie.
func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	// Not implemented in this demo
	return c.Status(501).SendString("Not Implemented")
}

// Logout clears the refresh token cookie.
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	c.Cookie(&fiber.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Secure:   true,
		HTTPOnly: true,
		SameSite: "Strict",
	})
	
	return c.SendStatus(204)
}
