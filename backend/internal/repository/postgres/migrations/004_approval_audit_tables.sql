-- +goose Up
-- =============================================================================
-- Migration 004: Approval, Notification, Audit, Secrets tables
-- =============================================================================

-- Approval policies
CREATE TABLE approval_policies (
    id                UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id   UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name              VARCHAR(255) NOT NULL,
    description       TEXT DEFAULT '',
    resource          VARCHAR(100) NOT NULL,
    conditions        JSONB NOT NULL DEFAULT '{}',
    required_roles    JSONB NOT NULL DEFAULT '[]',
    min_approvals     INTEGER NOT NULL DEFAULT 1,
    timeout_minutes   INTEGER NOT NULL DEFAULT 1440,
    auto_escalate     BOOLEAN NOT NULL DEFAULT false,
    escalate_after_minutes INTEGER NOT NULL DEFAULT 60,
    is_active         BOOLEAN NOT NULL DEFAULT true,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_approval_policies_org ON approval_policies(organization_id);

-- Approvals
CREATE TABLE approvals (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    workflow_run_id UUID NOT NULL REFERENCES workflow_runs(id) ON DELETE CASCADE,
    task_id         UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    step_id         VARCHAR(255) NOT NULL,
    title           VARCHAR(500) NOT NULL,
    description     TEXT DEFAULT '',
    category        VARCHAR(100) NOT NULL DEFAULT 'general',
    priority        VARCHAR(20) NOT NULL DEFAULT 'medium',
    status          VARCHAR(20) NOT NULL DEFAULT 'pending',
    requested_action TEXT NOT NULL DEFAULT '',
    context         JSONB NOT NULL DEFAULT '{}',
    required_roles  JSONB NOT NULL DEFAULT '[]',
    requested_by    UUID NOT NULL REFERENCES users(id),
    reviewed_by     UUID REFERENCES users(id),
    review_note     TEXT DEFAULT '',
    delegated_to    UUID REFERENCES users(id),
    escalated_to    UUID REFERENCES users(id),
    expires_at      TIMESTAMPTZ,
    reviewed_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_approvals_org ON approvals(organization_id);
CREATE INDEX idx_approvals_status ON approvals(status);
CREATE INDEX idx_approvals_run ON approvals(workflow_run_id);
CREATE INDEX idx_approvals_pending ON approvals(organization_id, status) WHERE status = 'pending';

-- Notifications
CREATE TABLE notifications (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type            VARCHAR(20) NOT NULL DEFAULT 'info',
    channel         VARCHAR(20) NOT NULL DEFAULT 'in_app',
    title           VARCHAR(500) NOT NULL,
    message         TEXT NOT NULL,
    data            JSONB NOT NULL DEFAULT '{}',
    is_read         BOOLEAN NOT NULL DEFAULT false,
    read_at         TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_notifications_user ON notifications(user_id);
CREATE INDEX idx_notifications_unread ON notifications(user_id, is_read) WHERE is_read = false;

-- Audit logs
CREATE TABLE audit_logs (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    actor_id        UUID NOT NULL,
    actor_email     VARCHAR(255) NOT NULL DEFAULT '',
    actor_type      VARCHAR(20) NOT NULL DEFAULT 'user',
    action          VARCHAR(50) NOT NULL,
    resource        VARCHAR(100) NOT NULL,
    resource_id     VARCHAR(255) NOT NULL DEFAULT '',
    description     TEXT DEFAULT '',
    old_value       JSONB,
    new_value       JSONB,
    ip_address      VARCHAR(45) DEFAULT '',
    user_agent      TEXT DEFAULT '',
    request_id      VARCHAR(255) DEFAULT '',
    status          VARCHAR(20) NOT NULL DEFAULT 'success',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_logs_org ON audit_logs(organization_id);
CREATE INDEX idx_audit_logs_actor ON audit_logs(actor_id);
CREATE INDEX idx_audit_logs_resource ON audit_logs(resource, resource_id);
CREATE INDEX idx_audit_logs_created ON audit_logs(created_at DESC);
CREATE INDEX idx_audit_logs_action ON audit_logs(action);

-- Secrets (encrypted credential storage)
CREATE TABLE secrets (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name            VARCHAR(255) NOT NULL,
    description     TEXT DEFAULT '',
    encrypted_value TEXT NOT NULL,
    version         INTEGER NOT NULL DEFAULT 1,
    provider        VARCHAR(100) DEFAULT '',
    expires_at      TIMESTAMPTZ,
    rotated_at      TIMESTAMPTZ,
    created_by      UUID NOT NULL REFERENCES users(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_secrets_name_org UNIQUE(name, organization_id)
);

CREATE INDEX idx_secrets_org ON secrets(organization_id);

CREATE TRIGGER update_approval_policies_updated_at BEFORE UPDATE ON approval_policies FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_approvals_updated_at BEFORE UPDATE ON approvals FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_secrets_updated_at BEFORE UPDATE ON secrets FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- +goose Down
DROP TRIGGER IF EXISTS update_secrets_updated_at ON secrets;
DROP TRIGGER IF EXISTS update_approvals_updated_at ON approvals;
DROP TRIGGER IF EXISTS update_approval_policies_updated_at ON approval_policies;
DROP TABLE IF EXISTS secrets;
DROP TABLE IF EXISTS audit_logs;
DROP TABLE IF EXISTS notifications;
DROP TABLE IF EXISTS approvals;
DROP TABLE IF EXISTS approval_policies;
