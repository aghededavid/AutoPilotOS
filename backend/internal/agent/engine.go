package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/autopilot-ai/autopilot/internal/domain"
)

// Orchestrator manages the execution of complex agentic workflows.
// It sits above the LLM Engine and interacts with Temporal.
type Orchestrator struct {
	engine      *Engine
	toolFactory ToolExecutorFactory
}

// ToolExecutorFactory creates executors for different tool types.
type ToolExecutorFactory interface {
	GetExecutor(toolType domain.ToolCategory) (ToolExecutor, error)
}

// ToolExecutor executes a specific tool.
type ToolExecutor interface {
	Execute(ctx context.Context, tool *domain.Tool, args map[string]interface{}) (interface{}, error)
}

// NewOrchestrator creates a new multi-agent orchestrator.
func NewOrchestrator(engine *Engine, factory ToolExecutorFactory) *Orchestrator {
	return &Orchestrator{
		engine:      engine,
		toolFactory: factory,
	}
}

// RunStep executes a single step within a workflow run.
// This is typically called from a Temporal Activity.
func (o *Orchestrator) RunStep(ctx context.Context, step domain.WorkflowStep, contextData map[string]interface{}, availableTools []domain.Tool) (interface{}, error) {
	log.Printf("Executing Step: %s (Type: %s)", step.Name, step.Type)

	switch step.Type {
	case "agent":
		return o.executeAgentStep(ctx, step, contextData, availableTools)
	case "tool":
		return o.executeToolStep(ctx, step, contextData, availableTools)
	case "human":
		return nil, fmt.Errorf("human steps cannot be executed automatically, they require a halt/wait")
	default:
		return nil, fmt.Errorf("unknown step type: %s", step.Type)
	}
}

// executeAgentStep runs an LLM agent with tools.
func (o *Orchestrator) executeAgentStep(ctx context.Context, step domain.WorkflowStep, contextData map[string]interface{}, availableTools []domain.Tool) (interface{}, error) {
	// Execute the LLM Engine
	resp, err := o.engine.ExecuteStep(ctx, step, contextData, availableTools)
	if err != nil {
		return nil, fmt.Errorf("agent execution failed: %w", err)
	}

	// Process Tool Calls requested by the agent
	if len(resp.ToolCalls) > 0 {
		log.Printf("Agent requested %d tool calls", len(resp.ToolCalls))
		
		// In a real implementation, we would:
		// 1. Loop through tool calls
		// 2. Find the corresponding tool
		// 3. Execute it using toolFactory
		// 4. Return results to the LLM (multi-turn loop)
		
		// For this implementation, we'll execute the first one and return
		tc := resp.ToolCalls[0]
		
		var targetTool *domain.Tool
		for _, t := range availableTools {
			if t.Name == tc.Name {
				targetTool = &t
				break
			}
		}
		
		if targetTool == nil {
			return nil, fmt.Errorf("agent requested unknown tool: %s", tc.Name)
		}
		
		// Parse arguments
		var args map[string]interface{}
		if err := json.Unmarshal([]byte(tc.Arguments), &args); err != nil {
			return nil, fmt.Errorf("invalid tool arguments: %w", err)
		}
		
		executor, err := o.toolFactory.GetExecutor(targetTool.Category)
		if err != nil {
			return nil, err
		}
		
		toolResult, err := executor.Execute(ctx, targetTool, args)
		if err != nil {
			return nil, fmt.Errorf("tool execution failed: %w", err)
		}
		
		// Normally we'd feed this back, but we just return it here for simplicity
		return toolResult, nil
	}

	// If no tools called, attempt to parse the content as JSON 
	// assuming the prompt instructed it to output JSON
	var jsonOutput map[string]interface{}
	if err := json.Unmarshal([]byte(resp.Content), &jsonOutput); err == nil {
		return jsonOutput, nil
	}

	// Fallback to returning the raw string
	return map[string]interface{}{
		"result": resp.Content,
	}, nil
}

// executeToolStep executes a tool directly without LLM intermediation.
func (o *Orchestrator) executeToolStep(ctx context.Context, step domain.WorkflowStep, contextData map[string]interface{}, availableTools []domain.Tool) (interface{}, error) {
	var targetTool *domain.Tool
	for _, t := range availableTools {
		if t.ID.String() == step.ToolID {
			targetTool = &t
			break
		}
	}
	
	if targetTool == nil {
		return nil, fmt.Errorf("tool not found for step: %s", step.ToolID)
	}

	// Resolve input mapping
	// Example: {"url": "{{input.webhook_url}}"} -> {"url": "https://example.com"}
	args := o.resolveInputMapping(step.InputMapping, contextData)

	executor, err := o.toolFactory.GetExecutor(targetTool.Category)
	if err != nil {
		return nil, err
	}

	return executor.Execute(ctx, targetTool, args)
}

// resolveInputMapping resolves template variables in the input mapping.
func (o *Orchestrator) resolveInputMapping(mapping map[string]interface{}, contextData map[string]interface{}) map[string]interface{} {
	// A naive implementation. A real system would use a robust templating engine like text/template
	result := make(map[string]interface{})
	
	// Simply copy for now, assuming pre-resolved or direct values
	for k, v := range mapping {
		result[k] = v
	}
	
	return result
}
