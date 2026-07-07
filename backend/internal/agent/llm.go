package agent

import (
	"context"
	"fmt"

	"github.com/autopilot-ai/autopilot/internal/domain"
)

// LLMProvider interface abstracts different LLM APIs (OpenAI, Anthropic, etc.)
type LLMProvider interface {
	// Generate generates a response based on messages and optional tools
	Generate(ctx context.Context, req GenerateRequest) (*GenerateResponse, error)
	
	// Stream generates a streaming response
	Stream(ctx context.Context, req GenerateRequest, msgChan chan<- StreamChunk) error
}

// Message represents a chat message
type Message struct {
	Role    string `json:"role"`    // system, user, assistant, tool
	Content string `json:"content"`
	Name    string `json:"name,omitempty"` // For tool calls
}

// GenerateRequest represents an LLM generation request
type GenerateRequest struct {
	Messages    []Message
	Model       string
	Temperature float32
	MaxTokens   int
	Tools       []ToolSchema // Standardized tool schema
}

// GenerateResponse represents an LLM generation response
type GenerateResponse struct {
	Content      string
	ToolCalls    []ToolCall
	TokensPrompt int
	TokensComp   int
}

// ToolSchema represents a function the LLM can call
type ToolSchema struct {
	Name        string
	Description string
	Parameters  map[string]interface{} // JSON Schema
}

// ToolCall represents a tool invocation requested by the LLM
type ToolCall struct {
	ID        string
	Name      string
	Arguments string // JSON encoded arguments
}

// StreamChunk represents a chunk of a streaming response
type StreamChunk struct {
	Content      string
	ToolCalls    []ToolCall
	IsFinished   bool
	TokensPrompt int
	TokensComp   int
	Error        error
}

// MockProvider provides a mock implementation for testing
type MockProvider struct{}

// NewMockProvider creates a new MockProvider
func NewMockProvider() *MockProvider {
	return &MockProvider{}
}

func (p *MockProvider) Generate(ctx context.Context, req GenerateRequest) (*GenerateResponse, error) {
	// Mock logic: Always pretend to succeed and return dummy content
	
	// Check if there's a tool request in the prompt
	content := "I am a mock AI agent. I received your request and I am ready to process it."
	
	return &GenerateResponse{
		Content:      content,
		TokensPrompt: 150,
		TokensComp:   50,
	}, nil
}

func (p *MockProvider) Stream(ctx context.Context, req GenerateRequest, msgChan chan<- StreamChunk) error {
	// Send chunks
	words := []string{"I ", "am ", "a ", "mock ", "streaming ", "agent. ", "Done."}
	
	for _, word := range words {
		msgChan <- StreamChunk{
			Content: word,
		}
	}
	
	msgChan <- StreamChunk{
		IsFinished: true,
		TokensComp: len(words),
	}
	
	close(msgChan)
	return nil
}

// Engine wraps an LLM Provider with autopilot specific context and formatting
type Engine struct {
	provider LLMProvider
}

// NewEngine creates a new Agent Engine
func NewEngine(provider LLMProvider) *Engine {
	if provider == nil {
		provider = NewMockProvider()
	}
	return &Engine{provider: provider}
}

// ExecuteStep runs a single step of an agent
func (e *Engine) ExecuteStep(ctx context.Context, step domain.WorkflowStep, input interface{}, tools []domain.Tool) (*GenerateResponse, error) {
	// 1. Build System Prompt from Step configuration
	systemPrompt := fmt.Sprintf("You are an expert AI agent. Your task is: %s", step.AgentPrompt)

	// 2. Format Input
	inputStr := fmt.Sprintf("%v", input)

	// 3. Prepare Messages
	messages := []Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: inputStr},
	}

	// 4. Convert Domain Tools to LLM Tool Schema
	var llmTools []ToolSchema
	for _, t := range tools {
		llmTools = append(llmTools, ToolSchema{
			Name:        t.Name,
			Description: t.Description,
			Parameters:  t.InputSchema,
		})
	}

	// 5. Build Request
	req := GenerateRequest{
		Messages:    messages,
		Model:       "default", // Could be configurable per step
		Temperature: 0.1,       // Low temp for workflow steps
		Tools:       llmTools,
	}

	// 6. Execute via Provider
	return e.provider.Generate(ctx, req)
}
