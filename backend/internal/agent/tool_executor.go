package agent

import (
	"context"
	"fmt"

	"github.com/autopilot-ai/autopilot/internal/domain"
)

// DefaultToolExecutorFactory is the standard implementation of ToolExecutorFactory.
type DefaultToolExecutorFactory struct {
	executors map[domain.ToolCategory]ToolExecutor
}

// NewDefaultToolExecutorFactory creates a new DefaultToolExecutorFactory.
func NewDefaultToolExecutorFactory() *DefaultToolExecutorFactory {
	f := &DefaultToolExecutorFactory{
		executors: make(map[domain.ToolCategory]ToolExecutor),
	}
	
	// Register built-in executors
	f.executors[domain.ToolCategoryComm] = &CommunicationExecutor{}
	f.executors[domain.ToolCategoryDevops] = &DevOpsExecutor{}
	f.executors[domain.ToolCategoryData] = &DataExecutor{}
	f.executors[domain.ToolCategoryCustom] = &CustomExecutor{}
	
	return f
}

// GetExecutor returns the appropriate executor for a tool category.
func (f *DefaultToolExecutorFactory) GetExecutor(toolType domain.ToolCategory) (ToolExecutor, error) {
	executor, ok := f.executors[toolType]
	if !ok {
		// Fallback to custom executor for unknown categories
		return f.executors[domain.ToolCategoryCustom], nil
	}
	return executor, nil
}

// RegisterExecutor allows registering custom executors.
func (f *DefaultToolExecutorFactory) RegisterExecutor(toolType domain.ToolCategory, executor ToolExecutor) {
	f.executors[toolType] = executor
}

// CommunicationExecutor handles email, slack, teams, etc.
type CommunicationExecutor struct{}

func (e *CommunicationExecutor) Execute(ctx context.Context, tool *domain.Tool, args map[string]interface{}) (interface{}, error) {
	// In a real system, this would branch based on tool.Name (e.g., "slack", "email")
	// and use the appropriate API client with credentials from the secret store.
	
	return map[string]interface{}{
		"status": "success",
		"message": fmt.Sprintf("Message sent via %s", tool.Name),
		"delivered_to": args,
	}, nil
}

// DevOpsExecutor handles github, kubernetes, aws, etc.
type DevOpsExecutor struct{}

func (e *DevOpsExecutor) Execute(ctx context.Context, tool *domain.Tool, args map[string]interface{}) (interface{}, error) {
	return map[string]interface{}{
		"status": "success",
		"action": "devops_operation_completed",
		"resource": tool.Name,
		"details": args,
	}, nil
}

// DataExecutor handles SQL queries, API data extraction, etc.
type DataExecutor struct{}

func (e *DataExecutor) Execute(ctx context.Context, tool *domain.Tool, args map[string]interface{}) (interface{}, error) {
	return map[string]interface{}{
		"status": "success",
		"rows_returned": 1,
		"data": []map[string]interface{}{
			{"mock_column": "mock_value"},
		},
	}, nil
}

// CustomExecutor handles arbitrary HTTP webhooks and custom plugins.
type CustomExecutor struct{}

func (e *CustomExecutor) Execute(ctx context.Context, tool *domain.Tool, args map[string]interface{}) (interface{}, error) {
	return map[string]interface{}{
		"status": "success",
		"response_code": 200,
		"body": "Custom execution successful",
	}, nil
}
