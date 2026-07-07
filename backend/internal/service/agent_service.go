package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/autopilot-ai/autopilot/internal/domain"
)

// AgentService orchestrates AI agents and maintains memory.
type AgentService struct {
	memoryRepo domain.MemoryRepository
}

// NewAgentService creates a new AgentService.
func NewAgentService(memoryRepo domain.MemoryRepository) *AgentService {
	return &AgentService{
		memoryRepo: memoryRepo,
	}
}

// StoreMemory stores a new memory item.
func (s *AgentService) StoreMemory(ctx context.Context, memory *domain.AgentMemory) error {
	return s.memoryRepo.Create(memory)
}

// GetMemory retrieves memory for a session.
func (s *AgentService) GetSessionMemory(ctx context.Context, sessionID string) ([]*domain.AgentMemory, error) {
	return s.memoryRepo.ListBySession(sessionID)
}

// SemanticSearch searches long-term memory.
func (s *AgentService) SemanticSearch(ctx context.Context, orgID uuid.UUID, embedding []float32, limit int) ([]*domain.AgentMemory, error) {
	return s.memoryRepo.SemanticSearch(orgID, embedding, limit)
}
