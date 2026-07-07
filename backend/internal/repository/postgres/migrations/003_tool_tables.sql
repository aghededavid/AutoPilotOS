-- +goose Up
-- =============================================================================
-- Migration 003: Tool & Execution tables
-- =============================================================================

-- Tools (integration registry)
CREATE TABLE tools (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name            VARCHAR(255) NOT NULL,
    display_name    VARCHAR(255) NOT NULL DEFAULT '',
    description     TEXT DEFAULT '',
    category        VARCHAR(50) NOT NULL DEFAULT 'custom',
    version         VARCHAR(20) NOT NULL DEFAULT '1.0.0',
    status          VARCHAR(20) NOT NULL DEFAULT 'active',
    input_schema    JSONB NOT NULL DEFAULT '{}',
    output_schema   JSONB NOT NULL DEFAULT '{}',
    configuration   JSONB NOT NULL DEFAULT '{}',
    required_secrets JSONB NOT NULL DEFAULT '[]',
    permissions     JSONB NOT NULL DEFAULT '[]',
    rate_limit      INTEGER NOT NULL DEFAULT 60,
    timeout_seconds INTEGER NOT NULL DEFAULT 30,
    is_built_in     BOOLEAN NOT NULL DEFAULT false,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_tools_name_org UNIQUE(name, organization_id)
);

CREATE INDEX idx_tools_org ON tools(organization_id);
CREATE INDEX idx_tools_category ON tools(category);
CREATE INDEX idx_tools_status ON tools(status);

-- Executions (tool invocation records)
CREATE TABLE executions (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    workflow_run_id UUID REFERENCES workflow_runs(id) ON DELETE SET NULL,
    task_id         UUID REFERENCES tasks(id) ON DELETE SET NULL,
    tool_id         UUID NOT NULL REFERENCES tools(id) ON DELETE CASCADE,
    tool_name       VARCHAR(255) NOT NULL,
    status          VARCHAR(20) NOT NULL DEFAULT 'pending',
    input           JSONB NOT NULL DEFAULT '{}',
    output          JSONB NOT NULL DEFAULT '{}',
    error           TEXT DEFAULT '',
    duration_ms     BIGINT NOT NULL DEFAULT 0,
    tokens_used     INTEGER NOT NULL DEFAULT 0,
    executed_by     UUID NOT NULL REFERENCES users(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_executions_org ON executions(organization_id);
CREATE INDEX idx_executions_tool ON executions(tool_id);
CREATE INDEX idx_executions_run ON executions(workflow_run_id);
CREATE INDEX idx_executions_created ON executions(created_at DESC);

CREATE TRIGGER update_tools_updated_at BEFORE UPDATE ON tools FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- +goose Down
DROP TRIGGER IF EXISTS update_tools_updated_at ON tools;
DROP TABLE IF EXISTS executions;
DROP TABLE IF EXISTS tools;
