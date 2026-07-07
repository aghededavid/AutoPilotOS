package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/autopilot-ai/autopilot/internal/domain"
)

// ToolService handles business logic for tools and integrations.
type ToolService struct {
	toolRepo domain.ToolRepository
}

// NewToolService creates a new ToolService.
func NewToolService(toolRepo domain.ToolRepository) *ToolService {
	return &ToolService{
		toolRepo: toolRepo,
	}
}

// CreateTool creates a new tool definition.
func (s *ToolService) CreateTool(ctx context.Context, tool *domain.Tool) error {
	if tool.Version == 0 {
		tool.Version = 1
	}
	if tool.Status == "" {
		tool.Status = "active"
	}
	
	return s.toolRepo.CreateTool(tool)
}

// GetTool retrieves a tool by ID.
func (s *ToolService) GetTool(ctx context.Context, id uuid.UUID) (*domain.Tool, error) {
	return s.toolRepo.GetToolByID(id)
}

// UpdateTool modifies an existing tool.
func (s *ToolService) UpdateTool(ctx context.Context, tool *domain.Tool) error {
	return s.toolRepo.UpdateTool(tool)
}

// DeleteTool removes a tool.
func (s *ToolService) DeleteTool(ctx context.Context, id uuid.UUID) error {
	return s.toolRepo.DeleteTool(id)
}

// ListTools retrieves a paginated list of tools.
func (s *ToolService) ListTools(ctx context.Context, filter domain.ListFilter) ([]*domain.Tool, int64, error) {
	return s.toolRepo.ListTools(filter)
}

// CreateExecution records a tool execution for auditing.
func (s *ToolService) CreateExecution(ctx context.Context, exec *domain.Execution) error {
	return s.toolRepo.CreateExecution(exec)
}

// ListExecutions retrieves a paginated list of tool executions.
func (s *ToolService) ListExecutions(ctx context.Context, filter domain.ListFilter) ([]*domain.Execution, int64, error) {
	return s.toolRepo.ListExecutions(filter)
}

// GetToolStats retrieves aggregate tool statistics.
func (s *ToolService) GetToolStats(ctx context.Context, orgID uuid.UUID) (map[string]interface{}, error) {
	return s.toolRepo.GetToolStats(orgID)
}
