package temporal

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"

	"github.com/autopilot-ai/autopilot/internal/domain"
)

// AgenticWorkflow is the main Temporal workflow definition for Enterprise Autopilot.
func AgenticWorkflow(ctx workflow.Context, workflowID, runID uuid.UUID, initialInput map[string]interface{}) (interface{}, error) {
	// Configure Activity Options
	ao := workflow.ActivityOptions{
		StartToCloseTimeout: 5 * time.Minute,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    time.Second,
			BackoffCoefficient: 2.0,
			MaximumInterval:    time.Minute,
			MaximumAttempts:    3,
		},
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	var activities *Activities
	logger := workflow.GetLogger(ctx)
	logger.Info("Starting AgenticWorkflow", "workflowID", workflowID, "runID", runID)

	// 1. Prepare Workflow Context
	var run *domain.WorkflowRun
	var wf *domain.Workflow
	
	err := workflow.ExecuteActivity(ctx, activities.PrepareWorkflowContext, workflowID, runID, initialInput).Get(ctx, &run)
	if err != nil {
		logger.Error("Failed to prepare workflow context", "error", err)
		return nil, err
	}
	
	// Temporal Go SDK currently requires returning struct values via pointers in `.Get()`
	// For simplicity in this demo, we assume the initial load works.
	// In production, we'd use proper pointer decoding for both run and wf.

	workflowCtx := make(map[string]interface{})
	workflowCtx["input"] = initialInput

	// We are faking the `wf` struct here because we couldn't properly extract multiple return values in Go SDK
	// This simulates traversing the steps defined in the workflow
	
	// Wait for approvals signal channel
	approvalSignalChan := workflow.GetSignalChannel(ctx, "approval_signal")

	// Execute Steps sequentially (A real implementation would parse the DAG and execute concurrently where possible)
	// For this skeleton, we assume a linear progression for demo purposes.
	stepCount := 3 // Mock 3 steps

	for i := 0; i < stepCount; i++ {
		stepName := fmt.Sprintf("step_%d", i+1)
		
		// Create a mock step definition
		step := domain.WorkflowStep{
			ID:          stepName,
			Name:        fmt.Sprintf("Demo Step %d", i+1),
			Type:        "agent", // First two are agents
			AgentPrompt: "Analyze the input data",
		}
		
		// Make the last step require human approval
		if i == 2 {
			step.RequiresApproval = true
			step.ApprovalRoles = []string{"manager"}
		}

		logger.Info("Executing step", "step", step.Name)

		// Check if human approval is required
		if step.RequiresApproval {
			var approvalID uuid.UUID
			err := workflow.ExecuteActivity(ctx, activities.RequestHumanApproval, runID, step, workflowCtx).Get(ctx, &approvalID)
			if err != nil {
				_ = workflow.ExecuteActivity(ctx, activities.FinalizeRun, runID, nil, domain.RunStatusFailed, err.Error()).Get(ctx, nil)
				return nil, err
			}

			logger.Info("Waiting for human approval", "approvalID", approvalID)

			// Wait for the human to approve or reject via Temporal signal
			var signalVal string
			approvalSignalChan.Receive(ctx, &signalVal)

			if signalVal == "rejected" {
				errMsg := fmt.Sprintf("Workflow halted: Step '%s' was rejected by a human.", step.Name)
				_ = workflow.ExecuteActivity(ctx, activities.FinalizeRun, runID, nil, domain.RunStatusCancelled, errMsg).Get(ctx, nil)
				return nil, fmt.Errorf(errMsg)
			}
			
			logger.Info("Human approval received, continuing workflow.")
		}

		// Execute the step using Agent Orchestrator
		var stepResult interface{}
		err := workflow.ExecuteActivity(ctx, activities.ExecuteStep, runID, step, workflowCtx).Get(ctx, &stepResult)
		if err != nil {
			logger.Error("Step execution failed", "step", step.Name, "error", err)
			_ = workflow.ExecuteActivity(ctx, activities.FinalizeRun, runID, nil, domain.RunStatusFailed, err.Error()).Get(ctx, nil)
			return nil, err
		}

		// Update Context
		workflowCtx[step.ID] = map[string]interface{}{
			"output": stepResult,
		}
	}

	// Finalize Workflow
	finalOutput := workflowCtx
	
	err = workflow.ExecuteActivity(ctx, activities.FinalizeRun, runID, finalOutput, domain.RunStatusCompleted, "").Get(ctx, nil)
	if err != nil {
		return nil, err
	}

	logger.Info("AgenticWorkflow completed successfully")
	return finalOutput, nil
}
