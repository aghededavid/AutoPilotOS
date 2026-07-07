-- +goose Up
-- =============================================================================
-- Migration 005: Agent memory with pgvector for semantic search
-- =============================================================================

CREATE EXTENSION IF NOT EXISTS vector;

-- Agent memory (multi-type memory store)
CREATE TABLE agent_memory (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    user_id         UUID REFERENCES users(id) ON DELETE SET NULL,
    session_id      VARCHAR(255) NOT NULL DEFAULT '',
    type            VARCHAR(30) NOT NULL DEFAULT 'short_term',
    key             VARCHAR(500) NOT NULL DEFAULT '',
    content         TEXT NOT NULL,
    metadata        JSONB NOT NULL DEFAULT '{}',
    importance      DECIMAL(3, 2) NOT NULL DEFAULT 0.5,
    access_count    INTEGER NOT NULL DEFAULT 0,
    last_accessed_at TIMESTAMPTZ,
    expires_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_agent_memory_org ON agent_memory(organization_id);
CREATE INDEX idx_agent_memory_session ON agent_memory(session_id);
CREATE INDEX idx_agent_memory_type ON agent_memory(type);
CREATE INDEX idx_agent_memory_user ON agent_memory(user_id);
CREATE INDEX idx_agent_memory_key ON agent_memory(key);
CREATE INDEX idx_agent_memory_expires ON agent_memory(expires_at) WHERE expires_at IS NOT NULL;

-- Memory embeddings (vector store for semantic search)
CREATE TABLE memory_embeddings (
    id        UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    memory_id UUID NOT NULL REFERENCES agent_memory(id) ON DELETE CASCADE,
    embedding vector(1536),
    model     VARCHAR(100) NOT NULL DEFAULT 'text-embedding-3-small',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_memory_embeddings_memory ON memory_embeddings(memory_id);

-- Create HNSW index for fast approximate nearest neighbor search
CREATE INDEX idx_memory_embeddings_vector ON memory_embeddings USING hnsw (embedding vector_cosine_ops);

CREATE TRIGGER update_agent_memory_updated_at BEFORE UPDATE ON agent_memory FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- +goose Down
DROP TRIGGER IF EXISTS update_agent_memory_updated_at ON agent_memory;
DROP TABLE IF EXISTS memory_embeddings;
DROP TABLE IF EXISTS agent_memory;
