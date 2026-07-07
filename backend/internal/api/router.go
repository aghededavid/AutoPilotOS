package api

import (
	"github.com/gofiber/fiber/v2"

	"github.com/autopilot-ai/autopilot/internal/api/handler"
	"github.com/autopilot-ai/autopilot/internal/middleware"
	"github.com/autopilot-ai/autopilot/internal/service"
)

// Router sets up the Fiber application routing.
type Router struct {
	app      *fiber.App
	services *service.Services
	cfg      RouterConfig
}

// RouterConfig contains configuration for the router.
type RouterConfig struct {
	AccessSecret  string
	RefreshSecret string
}

// NewRouter creates a new Router.
func NewRouter(app *fiber.App, services *service.Services, cfg RouterConfig) *Router {
	return &Router{
		app:      app,
		services: services,
		cfg:      cfg,
	}
}

// Setup registers all routes for the API.
func (r *Router) Setup() {
	// Health check
	r.app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// API v1 group
	v1 := r.app.Group("/api/v1")

	// Initialize handlers
	authHandler := handler.NewAuthHandler(r.services.User, r.cfg.AccessSecret, r.cfg.RefreshSecret)
	
	// Register public routes
	authHandler.RegisterRoutes(v1)

	// Protected routes group
	protected := v1.Group("", middleware.AuthMiddleware(r.cfg.AccessSecret))

	// Initialize and register protected handlers
	userHandler := handler.NewUserHandler(r.services.User)
	userHandler.RegisterRoutes(protected)

	orgHandler := handler.NewOrganizationHandler(r.services.Organization)
	orgHandler.RegisterRoutes(protected)

	workflowHandler := handler.NewWorkflowHandler(r.services.Workflow)
	workflowHandler.RegisterRoutes(protected)

	toolHandler := handler.NewToolHandler(r.services.Tool)
	toolHandler.RegisterRoutes(protected)

	approvalHandler := handler.NewApprovalHandler(r.services.Approval)
	approvalHandler.RegisterRoutes(protected)

	wsHandler := handler.NewAgentWebSocketHandler(r.services.Agent)
	wsHandler.RegisterRoutes(protected)

	// Stub handler for secrets since we didn't implement the full handler yet
	protected.Get("/secrets", func(c *fiber.Ctx) error {
		return c.JSON([]interface{}{})
	})
	
	// Stub handler for audit logs since we didn't implement the full handler yet
	protected.Get("/audit", func(c *fiber.Ctx) error {
		return c.JSON([]interface{}{})
	})
	
	// Stub handler for agent sessions since we didn't implement the full handler yet
	protected.Get("/agent/sessions", func(c *fiber.Ctx) error {
		return c.JSON([]interface{}{})
	})
}
