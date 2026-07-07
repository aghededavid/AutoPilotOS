package service

import (
	"github.com/autopilot-ai/autopilot/internal/repository/postgres"
	"github.com/autopilot-ai/autopilot/internal/repository/redis"
	"github.com/autopilot-ai/autopilot/pkg/crypto"
)

// Services is a container for all business services.
type Services struct {
	User         *UserService
	Organization *OrganizationService
	Workflow     *WorkflowService
	Tool         *ToolService
	Approval     *ApprovalService
	Agent        *AgentService
	Audit        *AuditService
	Secret       *SecretService
}

// NewServices initializes and returns a container with all required services.
func NewServices(db *postgres.DB, cache *redis.Cache, kms crypto.KMS) *Services {
	// Initialize Repositories
	userRepo := postgres.NewUserRepository(db)
	orgRepo := postgres.NewOrganizationRepository(db)
	workflowRepo := postgres.NewWorkflowRepository(db)
	runRepo := postgres.NewWorkflowRunRepository(db)
	toolRepo := postgres.NewToolRepository(db)
	approvalRepo := postgres.NewApprovalRepository(db)
	roleRepo := postgres.NewRoleRepository(db)
	memoryRepo := postgres.NewMemoryRepository(db)
	auditRepo := postgres.NewAuditLogRepository(db)
	secretRepo := postgres.NewSecretRepository(db)

	// Initialize Services
	return &Services{
		User:         NewUserService(userRepo, orgRepo),
		Organization: NewOrganizationService(orgRepo, roleRepo),
		Workflow:     NewWorkflowService(workflowRepo, runRepo),
		Tool:         NewToolService(toolRepo),
		Approval:     NewApprovalService(approvalRepo),
		Agent:        NewAgentService(memoryRepo),
		Audit:        NewAuditService(auditRepo),
		Secret:       NewSecretService(secretRepo, kms),
	}
}
