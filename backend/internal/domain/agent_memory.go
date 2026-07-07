package domain

import (
	"time"

	"github.com/google/uuid"
)

// MemoryType categorizes the kind of memory stored.
type MemoryType string

const (
	MemoryShortTerm    MemoryType = "short_term"
	MemoryConversation MemoryType = "conversation"
	MemoryLongTerm     MemoryType = "long_term"
	MemoryBusiness     MemoryType = "business_knowledge"
	MemoryExecution    MemoryType = "execution_history"
)

// AgentMemory stores different types of memory for the AI agent.
type AgentMemory struct {
	ID             uuid.UUID  `json:"id" db:"id"`
	OrganizationID uuid.UUID  `json:"organization_id" db:"organization_id"`
	UserID         *uuid.UUID `json:"user_id" db:"user_id"`
	SessionID      string     `json:"session_id" db:"session_id"`
	Type           MemoryType `json:"type" db:"type"`
	Key            string     `json:"key" db:"key"`
	Content        string     `json:"content" db:"content"`
	Metadata       JSONMap    `json:"metadata" db:"metadata"`
	Importance     float64    `json:"importance" db:"importance"`
	AccessCount    int        `json:"access_count" db:"access_count"`
	LastAccessedAt *time.Time `json:"last_accessed_at" db:"last_accessed_at"`
	ExpiresAt      *time.Time `json:"expires_at" db:"expires_at"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at" db:"updated_at"`
}

// MemoryEmbedding stores vector embeddings for semantic search via pgvector.
type MemoryEmbedding struct {
	ID        uuid.UUID `json:"id" db:"id"`
	MemoryID  uuid.UUID `json:"memory_id" db:"memory_id"`
	Embedding []float32 `json:"-" db:"embedding"`
	Model     string    `json:"model" db:"model"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// MemoryRepository defines data access for agent memory.
type MemoryRepository interface {
	Create(memory *AgentMemory) error
	GetByID(id uuid.UUID) (*AgentMemory, error)
	Update(memory *AgentMemory) error
	Delete(id uuid.UUID) error
	ListBySession(sessionID string) ([]*AgentMemory, error)
	ListByType(orgID uuid.UUID, memType MemoryType) ([]*AgentMemory, error)
	ListByUser(userID uuid.UUID, memType MemoryType) ([]*AgentMemory, error)
	Search(orgID uuid.UUID, query string, limit int) ([]*AgentMemory, error)
	CreateEmbedding(embedding *MemoryEmbedding) error
	SemanticSearch(orgID uuid.UUID, queryEmbedding []float32, limit int) ([]*AgentMemory, error)
	CleanExpired() (int64, error)
	IncrementAccessCount(id uuid.UUID) error
}
