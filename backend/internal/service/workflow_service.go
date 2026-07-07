package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/autopilot-ai/autopilot/internal/domain"
)

// WorkflowService handles business logic for workflows.
type WorkflowService struct {
	wfRepo    domain.WorkflowRepository
	runRepo   domain.WorkflowRunRepository
}

// NewWorkflowService creates a new WorkflowService.
func NewWorkflowService(wfRepo domain.WorkflowRepository, runRepo domain.WorkflowRunRepository) *WorkflowService {
	return &WorkflowService{
		wfRepo:  wfRepo,
		runRepo: runRepo,
	}
}

// CreateWorkflow creates a new workflow definition.
func (s *WorkflowService) CreateWorkflow(ctx context.Context, wf *domain.Workflow) error {
	// Add business validation here (e.g., validate steps, dependencies)
	
	wf.Status = domain.WorkflowStatusDraft
	if wf.Version == 0 {
		wf.Version = 1
	}
	
	return s.wfRepo.Create(wf)
}

// GetWorkflow retrieves a workflow by ID.
func (s *WorkflowService) GetWorkflow(ctx context.Context, id uuid.UUID) (*domain.Workflow, error) {
	return s.wfRepo.GetByID(id)
}

// UpdateWorkflow modifies an existing workflow.
func (s *WorkflowService) UpdateWorkflow(ctx context.Context, wf *domain.Workflow) error {
	// If changing an active workflow, we should typically version it, 
	// but for simplicity, we allow direct updates
	return s.wfRepo.Update(wf)
}

// DeleteWorkflow logically deletes a workflow.
func (s *WorkflowService) DeleteWorkflow(ctx context.Context, id uuid.UUID) error {
	return s.wfRepo.Delete(id)
}

// ListWorkflows retrieves a paginated list of workflows.
func (s *WorkflowService) ListWorkflows(ctx context.Context, filter domain.ListFilter) ([]*domain.Workflow, int64, error) {
	return s.wfRepo.List(filter)
}

// ActivateWorkflow changes a workflow's status to active.
func (s *WorkflowService) ActivateWorkflow(ctx context.Context, id uuid.UUID) error {
	wf, err := s.wfRepo.GetByID(id)
	if err != nil {
		return err
	}
	
	wf.Status = domain.WorkflowStatusActive
	return s.wfRepo.Update(wf)
}

// DeactivateWorkflow changes a workflow's status to inactive.
func (s *WorkflowService) DeactivateWorkflow(ctx context.Context, id uuid.UUID) error {
	wf, err := s.wfRepo.GetByID(id)
	if err != nil {
		return err
	}
	
	wf.Status = domain.WorkflowStatusInactive
	return s.wfRepo.Update(wf)
}

// CreateRun records a new workflow execution run.
func (s *WorkflowService) CreateRun(ctx context.Context, run *domain.WorkflowRun) error {
	return s.runRepo.CreateRun(run)
}

// GetRun retrieves a workflow run by ID.
func (s *WorkflowService) GetRun(ctx context.Context, id uuid.UUID) (*domain.WorkflowRun, error) {
	return s.runRepo.GetRunByID(id)
}

// ListRuns retrieves a paginated list of workflow runs.
func (s *WorkflowService) ListRuns(ctx context.Context, filter domain.ListFilter) ([]*domain.WorkflowRun, int64, error) {
	return s.runRepo.ListRuns(filter)
}

// GetRunStats retrieves execution statistics for a dashboard.
func (s *WorkflowService) GetRunStats(ctx context.Context, orgID uuid.UUID) (*domain.RunStats, error) {
	return s.runRepo.GetRunStats(orgID)
}

// CreateTask records a new workflow task execution.
func (s *WorkflowService) CreateTask(ctx context.Context, task *domain.Task) error {
	return s.runRepo.CreateTask(task)
}

// GetTask retrieves a task by ID.
func (s *WorkflowService) GetTask(ctx context.Context, id uuid.UUID) (*domain.Task, error) {
	return s.runRepo.GetTaskByID(id)
}

// ListTasksByRun retrieves all tasks for a specific run.
func (s *WorkflowService) ListTasksByRun(ctx context.Context, runID uuid.UUID) ([]*domain.Task, error) {
	return s.runRepo.ListTasksByRun(runID)
}
