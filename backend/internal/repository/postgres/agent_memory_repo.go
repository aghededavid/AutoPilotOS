package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/autopilot-ai/autopilot/internal/domain"
	appErr "github.com/autopilot-ai/autopilot/pkg/errors"
)

// MemoryRepository implements domain.MemoryRepository.
type MemoryRepository struct {
	db DBTX
}

// NewMemoryRepository creates a new MemoryRepository.
func NewMemoryRepository(db DBTX) *MemoryRepository {
	return &MemoryRepository{db: db}
}

// Create inserts a new memory record.
func (r *MemoryRepository) Create(memory *domain.AgentMemory) error {
	query := `
		INSERT INTO agent_memory (
			organization_id, user_id, session_id, type, key, content, 
			metadata, importance, access_count, expires_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10
		) RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(context.Background(), query,
		memory.OrganizationID, memory.UserID, memory.SessionID, memory.Type, memory.Key, memory.Content,
		memory.Metadata, memory.Importance, memory.AccessCount, memory.ExpiresAt,
	).Scan(&memory.ID, &memory.CreatedAt, &memory.UpdatedAt)

	if err != nil {
		return fmt.Errorf("postgres: failed to create agent memory: %w", err)
	}

	return nil
}

// GetByID retrieves a memory record by ID.
func (r *MemoryRepository) GetByID(id uuid.UUID) (*domain.AgentMemory, error) {
	query := `
		SELECT 
			id, organization_id, user_id, session_id, type, key, content, 
			metadata, importance, access_count, last_accessed_at, expires_at, 
			created_at, updated_at
		FROM agent_memory 
		WHERE id = $1
	`

	var m domain.AgentMemory
	err := r.db.QueryRow(context.Background(), query, id).Scan(
		&m.ID, &m.OrganizationID, &m.UserID, &m.SessionID, &m.Type, &m.Key, &m.Content,
		&m.Metadata, &m.Importance, &m.AccessCount, &m.LastAccessedAt, &m.ExpiresAt,
		&m.CreatedAt, &m.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, appErr.NewNotFound("Agent Memory")
		}
		return nil, fmt.Errorf("postgres: failed to get agent memory by id: %w", err)
	}

	return &m, nil
}

// Update modifies an existing memory record.
func (r *MemoryRepository) Update(memory *domain.AgentMemory) error {
	query := `
		UPDATE agent_memory 
		SET 
			content = $1, metadata = $2, importance = $3, 
			expires_at = $4, updated_at = NOW()
		WHERE id = $5
		RETURNING updated_at
	`

	err := r.db.QueryRow(context.Background(), query,
		memory.Content, memory.Metadata, memory.Importance, 
		memory.ExpiresAt, memory.ID,
	).Scan(&memory.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return appErr.NewNotFound("Agent Memory")
		}
		return fmt.Errorf("postgres: failed to update agent memory: %w", err)
	}

	return nil
}

// Delete removes a memory record.
func (r *MemoryRepository) Delete(id uuid.UUID) error {
	query := `DELETE FROM agent_memory WHERE id = $1`

	tag, err := r.db.Exec(context.Background(), query, id)
	if err != nil {
		return fmt.Errorf("postgres: failed to delete agent memory: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return appErr.NewNotFound("Agent Memory")
	}

	return nil
}

// ListBySession retrieves memory for a specific chat/agent session.
func (r *MemoryRepository) ListBySession(sessionID string) ([]*domain.AgentMemory, error) {
	query := `
		SELECT 
			id, organization_id, user_id, session_id, type, key, content, 
			metadata, importance, access_count, last_accessed_at, expires_at, 
			created_at, updated_at
		FROM agent_memory 
		WHERE session_id = $1 AND (expires_at IS NULL OR expires_at > NOW())
		ORDER BY created_at ASC
	`

	rows, err := r.db.Query(context.Background(), query, sessionID)
	if err != nil {
		return nil, fmt.Errorf("postgres: failed to query agent memory by session: %w", err)
	}
	defer rows.Close()

	var memories []*domain.AgentMemory
	for rows.Next() {
		m := &domain.AgentMemory{}
		err := rows.Scan(
			&m.ID, &m.OrganizationID, &m.UserID, &m.SessionID, &m.Type, &m.Key, &m.Content,
			&m.Metadata, &m.Importance, &m.AccessCount, &m.LastAccessedAt, &m.ExpiresAt,
			&m.CreatedAt, &m.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("postgres: failed to scan memory row: %w", err)
		}
		memories = append(memories, m)
	}

	return memories, nil
}

// ListByType retrieves memory by type (e.g. long_term, business).
func (r *MemoryRepository) ListByType(orgID uuid.UUID, memType domain.MemoryType) ([]*domain.AgentMemory, error) {
	query := `
		SELECT 
			id, organization_id, user_id, session_id, type, key, content, 
			metadata, importance, access_count, last_accessed_at, expires_at, 
			created_at, updated_at
		FROM agent_memory 
		WHERE organization_id = $1 AND type = $2 AND (expires_at IS NULL OR expires_at > NOW())
		ORDER BY importance DESC, created_at DESC
	`

	rows, err := r.db.Query(context.Background(), query, orgID, string(memType))
	if err != nil {
		return nil, fmt.Errorf("postgres: failed to query agent memory by type: %w", err)
	}
	defer rows.Close()

	var memories []*domain.AgentMemory
	for rows.Next() {
		m := &domain.AgentMemory{}
		err := rows.Scan(
			&m.ID, &m.OrganizationID, &m.UserID, &m.SessionID, &m.Type, &m.Key, &m.Content,
			&m.Metadata, &m.Importance, &m.AccessCount, &m.LastAccessedAt, &m.ExpiresAt,
			&m.CreatedAt, &m.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("postgres: failed to scan memory row: %w", err)
		}
		memories = append(memories, m)
	}

	return memories, nil
}

// ListByUser retrieves memory specific to a user.
func (r *MemoryRepository) ListByUser(userID uuid.UUID, memType domain.MemoryType) ([]*domain.AgentMemory, error) {
	query := `
		SELECT 
			id, organization_id, user_id, session_id, type, key, content, 
			metadata, importance, access_count, last_accessed_at, expires_at, 
			created_at, updated_at
		FROM agent_memory 
		WHERE user_id = $1 AND type = $2 AND (expires_at IS NULL OR expires_at > NOW())
		ORDER BY importance DESC, created_at DESC
	`

	rows, err := r.db.Query(context.Background(), query, userID, string(memType))
	if err != nil {
		return nil, fmt.Errorf("postgres: failed to query agent memory by user: %w", err)
	}
	defer rows.Close()

	var memories []*domain.AgentMemory
	for rows.Next() {
		m := &domain.AgentMemory{}
		err := rows.Scan(
			&m.ID, &m.OrganizationID, &m.UserID, &m.SessionID, &m.Type, &m.Key, &m.Content,
			&m.Metadata, &m.Importance, &m.AccessCount, &m.LastAccessedAt, &m.ExpiresAt,
			&m.CreatedAt, &m.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("postgres: failed to scan memory row: %w", err)
		}
		memories = append(memories, m)
	}

	return memories, nil
}

// Search performs a basic ILIKE text search on memory content.
func (r *MemoryRepository) Search(orgID uuid.UUID, query string, limit int) ([]*domain.AgentMemory, error) {
	sqlQuery := `
		SELECT 
			id, organization_id, user_id, session_id, type, key, content, 
			metadata, importance, access_count, last_accessed_at, expires_at, 
			created_at, updated_at
		FROM agent_memory 
		WHERE organization_id = $1 
		  AND content ILIKE $2
		  AND (expires_at IS NULL OR expires_at > NOW())
		ORDER BY importance DESC
		LIMIT $3
	`

	searchPattern := "%" + query + "%"
	rows, err := r.db.Query(context.Background(), sqlQuery, orgID, searchPattern, limit)
	if err != nil {
		return nil, fmt.Errorf("postgres: failed to text search memory: %w", err)
	}
	defer rows.Close()

	var memories []*domain.AgentMemory
	for rows.Next() {
		m := &domain.AgentMemory{}
		err := rows.Scan(
			&m.ID, &m.OrganizationID, &m.UserID, &m.SessionID, &m.Type, &m.Key, &m.Content,
			&m.Metadata, &m.Importance, &m.AccessCount, &m.LastAccessedAt, &m.ExpiresAt,
			&m.CreatedAt, &m.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("postgres: failed to scan memory row: %w", err)
		}
		memories = append(memories, m)
	}

	return memories, nil
}

// CreateEmbedding stores a new vector embedding for a memory record.
// This uses pgvector.
func (r *MemoryRepository) CreateEmbedding(embedding *domain.MemoryEmbedding) error {
	// The vector type in pgvector can be populated from a string representation
	// like '[0.1, 0.2, 0.3]'
	vectorStr := formatFloat32SliceForVector(embedding.Embedding)

	query := `
		INSERT INTO memory_embeddings (
			memory_id, embedding, model
		) VALUES (
			$1, $2::vector, $3
		) RETURNING id, created_at
	`

	err := r.db.QueryRow(context.Background(), query,
		embedding.MemoryID, vectorStr, embedding.Model,
	).Scan(&embedding.ID, &embedding.CreatedAt)

	if err != nil {
		return fmt.Errorf("postgres: failed to create memory embedding: %w", err)
	}

	return nil
}

// SemanticSearch performs a vector similarity search using pgvector.
// It returns memory records ordered by cosine similarity distance.
func (r *MemoryRepository) SemanticSearch(orgID uuid.UUID, queryEmbedding []float32, limit int) ([]*domain.AgentMemory, error) {
	vectorStr := formatFloat32SliceForVector(queryEmbedding)

	// Using vector_cosine_ops (<=>) for distance. Smaller is more similar.
	query := `
		SELECT 
			m.id, m.organization_id, m.user_id, m.session_id, m.type, m.key, m.content, 
			m.metadata, m.importance, m.access_count, m.last_accessed_at, m.expires_at, 
			m.created_at, m.updated_at
		FROM agent_memory m
		JOIN memory_embeddings e ON m.id = e.memory_id
		WHERE m.organization_id = $1 
		  AND (m.expires_at IS NULL OR m.expires_at > NOW())
		ORDER BY e.embedding <=> $2::vector
		LIMIT $3
	`

	rows, err := r.db.Query(context.Background(), query, orgID, vectorStr, limit)
	if err != nil {
		return nil, fmt.Errorf("postgres: failed to semantic search memory: %w", err)
	}
	defer rows.Close()

	var memories []*domain.AgentMemory
	for rows.Next() {
		m := &domain.AgentMemory{}
		err := rows.Scan(
			&m.ID, &m.OrganizationID, &m.UserID, &m.SessionID, &m.Type, &m.Key, &m.Content,
			&m.Metadata, &m.Importance, &m.AccessCount, &m.LastAccessedAt, &m.ExpiresAt,
			&m.CreatedAt, &m.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("postgres: failed to scan memory row: %w", err)
		}
		memories = append(memories, m)
	}

	return memories, nil
}

// CleanExpired removes memory records whose expiration date has passed.
func (r *MemoryRepository) CleanExpired() (int64, error) {
	query := `DELETE FROM agent_memory WHERE expires_at IS NOT NULL AND expires_at <= NOW()`

	tag, err := r.db.Exec(context.Background(), query)
	if err != nil {
		return 0, fmt.Errorf("postgres: failed to clean expired memory: %w", err)
	}

	return tag.RowsAffected(), nil
}

// IncrementAccessCount updates the access count and last accessed timestamp.
func (r *MemoryRepository) IncrementAccessCount(id uuid.UUID) error {
	query := `
		UPDATE agent_memory 
		SET access_count = access_count + 1, last_accessed_at = NOW()
		WHERE id = $1
	`
	_, err := r.db.Exec(context.Background(), query, id)
	if err != nil {
		return fmt.Errorf("postgres: failed to increment memory access count: %w", err)
	}
	return nil
}

// formatFloat32SliceForVector formats a slice of floats as a string '[f1, f2, ...]'
// suitable for parsing by pgvector.
func formatFloat32SliceForVector(floats []float32) string {
	if len(floats) == 0 {
		return "[]"
	}
	
	// Pre-allocate a reasonable size buffer
	b := make([]byte, 0, len(floats)*10)
	b = append(b, '[')
	
	for i, f := range floats {
		if i > 0 {
			b = append(b, ',')
		}
		// Format float to string representation
		b = append(b, fmt.Sprintf("%f", f)...)
	}
	
	b = append(b, ']')
	return string(b)
}
