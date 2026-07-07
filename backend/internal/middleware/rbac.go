package middleware

import (
	"github.com/gofiber/fiber/v2"

	appErr "github.com/autopilot-ai/autopilot/pkg/errors"
)

// RBACMiddleware enforces role-based access control by checking if the
// authenticated user has at least one of the required roles.
func RBACMiddleware(requiredRoles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userRoles := GetUserRoles(c)
		if len(userRoles) == 0 {
			return c.Status(403).JSON(appErr.NewErrorResponse(
				appErr.NewForbidden("No roles assigned to user"),
			))
		}

		for _, required := range requiredRoles {
			for _, userRole := range userRoles {
				if userRole == required {
					return c.Next()
				}
			}
		}

		return c.Status(403).JSON(appErr.NewErrorResponse(
			appErr.NewForbidden("Insufficient permissions for this action"),
		))
	}
}

// PermissionMiddleware checks if the user has a specific resource:action permission.
// It requires a permission checker function to be injected at startup.
type PermissionChecker func(userID string, resource, action string) (bool, error)

// PermissionMiddleware creates middleware that checks for a specific permission.
func PermissionMiddleware(checker PermissionChecker, resource, action string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := GetUserID(c)
		if userID.String() == "" {
			return c.Status(401).JSON(appErr.NewErrorResponse(
				appErr.NewUnauthorized("User not authenticated"),
			))
		}

		// Admin role bypasses permission checks
		roles := GetUserRoles(c)
		for _, role := range roles {
			if role == "admin" {
				return c.Next()
			}
		}

		allowed, err := checker(userID.String(), resource, action)
		if err != nil {
			return c.Status(500).JSON(appErr.NewErrorResponse(
				appErr.NewInternalError(err),
			))
		}

		if !allowed {
			return c.Status(403).JSON(appErr.NewErrorResponse(
				appErr.NewForbidden("You do not have permission to "+action+" "+resource),
			))
		}

		return c.Next()
	}
}
