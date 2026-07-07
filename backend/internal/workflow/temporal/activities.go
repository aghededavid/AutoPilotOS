package temporal

import (
	"context"
	"fmt"
	"log"

	"github.com/google/uuid"
	"go.temporal.io/sdk/activity"

	"github.com/autopilot-ai/autopilot/internal/agent"
	"github.com/autopilot-ai/autopilot/internal/domain"
	"github.com/autopilot-ai/autopilot/internal/service"
)

// Activities contains all Temporal activities for the workflow engine.
type Activities struct {
	services     *service.Services
	orchestrator *agent.Orchestrator
}

// NewActivities creates a new Activities instance.
func NewActivities(services *service.Services, orchestrator *agent.Orchestrator) *Activities {
	return &Activities{
		services:     services,
		orchestrator: orchestrator,
	}
}

// PrepareWorkflowContext loads the workflow definition and creates the initial run state.
func (a *Activities) PrepareWorkflowContext(ctx context.Context, workflowID, runID uuid.UUID, initialInput map[string]interface{}) (*domain.WorkflowRun, *domain.Workflow, error) {
	log.Printf("Activity: PrepareWorkflowContext for WF: %s, Run: %s", workflowID, runID)
	
	wf, err := a.services.Workflow.GetWorkflow(ctx, workflowID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to load workflow definition: %w", err)
	}

	// Update run status
	run, err := a.services.Workflow.GetRun(ctx, runID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to load workflow run: %w", err)
	}

	run.Status = domain.RunStatusRunning
	run.TotalSteps = len(wf.Steps)
	
	if err := a.services.Workflow.UpdateRun(ctx, run); err != nil {
		return nil, nil, fmt.Errorf("failed to update workflow run status: %w", err)
	}

	return run, wf, nil
}

// ExecuteStep executes a single workflow step using the agent orchestrator.
func (a *Activities) ExecuteStep(ctx context.Context, runID uuid.UUID, step domain.WorkflowStep, workflowCtx map[string]interface{}) (interface{}, error) {
	// Record heartbeat
	activity.RecordHeartbeat(ctx, "Executing step: "+step.Name)
	log.Printf("Activity: ExecuteStep - %s", step.Name)

	run, err := a.services.Workflow.GetRun(ctx, runID)
	if err != nil {
		return nil, err
	}

	// Load tools available for this step/organization
	tools, _, err := a.services.Tool.ListTools(ctx, domain.ListFilter{
		OrgID: run.OrganizationID.String(),
		Limit: 100, // Reasonable max
	})
	if err != nil {
		return nil, err
	}

	var domainTools []domain.Tool
	for _, t := range tools {
		domainTools = append(domainTools, *t)
	}

	// Create task record
	task := &domain.Task{
		WorkflowRunID: runID,
		StepID:        step.ID,
		Name:          step.Name,
		Type:          string(step.Type),
		Status:        domain.TaskStatusRunning,
	}
	
	if err := a.services.Workflow.CreateTask(ctx, task); err != nil {
		log.Printf("Warning: failed to create task record: %v", err)
	}

	// Execute via Orchestrator
	result, execErr := a.orchestrator.RunStep(ctx, step, workflowCtx, domainTools)

	// Update task record
	if execErr != nil {
		task.Status = domain.TaskStatusFailed
		task.Error = execErr.Error()
	} else {
		task.Status = domain.TaskStatusCompleted
		// We'd properly JSON marshal this in production
		task.Output = result 
	}

	if err := a.services.Workflow.UpdateTask(ctx, task); err != nil {
		log.Printf("Warning: failed to update task record: %v", err)
	}

	if execErr != nil {
		return nil, execErr
	}

	return result, nil
}

// RequestHumanApproval creates an approval request and pauses workflow execution.
func (a *Activities) RequestHumanApproval(ctx context.Context, runID uuid.UUID, step domain.WorkflowStep, workflowCtx map[string]interface{}) (uuid.UUID, error) {
	log.Printf("Activity: RequestHumanApproval for step - %s", step.Name)
	
	run, err := a.services.Workflow.GetRun(ctx, runID)
	if err != nil {
		return uuid.Nil, err
	}

	// Create approval request
	approval := &domain.Approval{
		OrganizationID:  run.OrganizationID,
		WorkflowRunID:   runID,
		StepID:          step.ID,
		Title:           fmt.Sprintf("Approval Required: %s", step.Name),
		Description:     "A workflow step requires human approval before proceeding.",
		Category:        "workflow",
		Priority:        "high",
		Status:          domain.ApprovalStatusPending,
		RequestedAction: "Review and approve workflow step execution.",
		RequiredRoles:   step.ApprovalRoles,
		Context:         workflowCtx,
	}

	if err := a.services.Approval.CreateApproval(ctx, approval); err != nil {
		return uuid.Nil, fmt.Errorf("failed to create approval request: %w", err)
	}

	// Update run status to waiting
	run.Status = domain.RunStatusWaitingApproval
	if err := a.services.Workflow.UpdateRun(ctx, run); err != nil {
		log.Printf("Warning: failed to update run status to waiting: %v", err)
	}

	return approval.ID, nil
}

// FinalizeRun records the final output and state of the workflow run.
func (a *Activities) FinalizeRun(ctx context.Context, runID uuid.UUID, output interface{}, status domain.WorkflowRunStatus, errStr string) error {
	log.Printf("Activity: FinalizeRun with status %s", status)
	
	run, err := a.services.Workflow.GetRun(ctx, runID)
	if err != nil {
		return err
	}

	run.Status = status
	run.Output = output
	run.Error = errStr
	// Normally we'd set CompletedAt here, but it's handled by DB triggers/update

	return a.services.Workflow.UpdateRun(ctx, run)
}
