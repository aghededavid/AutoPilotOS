-- =============================================================================
-- Seed Data: Demo organization, users, roles, permissions, and sample workflows
-- =============================================================================

-- Create demo organization
INSERT INTO organizations (id, name, slug, description, plan, is_active) VALUES
    ('a0000000-0000-0000-0000-000000000001', 'Autopilot Demo Corp', 'autopilot-demo', 'Demo organization for Enterprise Autopilot Agent', 'enterprise', true);

-- Create permissions
INSERT INTO permissions (id, resource, action, description) VALUES
    ('b0000000-0000-0000-0000-000000000001', 'users', 'create', 'Create new users'),
    ('b0000000-0000-0000-0000-000000000002', 'users', 'read', 'View user profiles'),
    ('b0000000-0000-0000-0000-000000000003', 'users', 'update', 'Update user profiles'),
    ('b0000000-0000-0000-0000-000000000004', 'users', 'delete', 'Delete users'),
    ('b0000000-0000-0000-0000-000000000005', 'roles', 'create', 'Create roles'),
    ('b0000000-0000-0000-0000-000000000006', 'roles', 'read', 'View roles'),
    ('b0000000-0000-0000-0000-000000000007', 'roles', 'update', 'Update roles'),
    ('b0000000-0000-0000-0000-000000000008', 'roles', 'delete', 'Delete roles'),
    ('b0000000-0000-0000-0000-000000000009', 'workflows', 'create', 'Create workflow definitions'),
    ('b0000000-0000-0000-0000-000000000010', 'workflows', 'read', 'View workflow definitions'),
    ('b0000000-0000-0000-0000-000000000011', 'workflows', 'update', 'Update workflow definitions'),
    ('b0000000-0000-0000-0000-000000000012', 'workflows', 'delete', 'Delete workflow definitions'),
    ('b0000000-0000-0000-0000-000000000013', 'workflows', 'execute', 'Trigger workflow execution'),
    ('b0000000-0000-0000-0000-000000000014', 'executions', 'read', 'View execution history'),
    ('b0000000-0000-0000-0000-000000000015', 'executions', 'cancel', 'Cancel running executions'),
    ('b0000000-0000-0000-0000-000000000016', 'tools', 'create', 'Register new tools'),
    ('b0000000-0000-0000-0000-000000000017', 'tools', 'read', 'View tool registry'),
    ('b0000000-0000-0000-0000-000000000018', 'tools', 'update', 'Update tool configurations'),
    ('b0000000-0000-0000-0000-000000000019', 'tools', 'delete', 'Remove tools'),
    ('b0000000-0000-0000-0000-000000000020', 'tools', 'execute', 'Execute tools directly'),
    ('b0000000-0000-0000-0000-000000000021', 'approvals', 'read', 'View pending approvals'),
    ('b0000000-0000-0000-0000-000000000022', 'approvals', 'approve', 'Approve pending actions'),
    ('b0000000-0000-0000-0000-000000000023', 'approvals', 'reject', 'Reject pending actions'),
    ('b0000000-0000-0000-0000-000000000024', 'approvals', 'delegate', 'Delegate approvals to others'),
    ('b0000000-0000-0000-0000-000000000025', 'secrets', 'create', 'Create secrets'),
    ('b0000000-0000-0000-0000-000000000026', 'secrets', 'read', 'View secret metadata'),
    ('b0000000-0000-0000-0000-000000000027', 'secrets', 'update', 'Update secrets'),
    ('b0000000-0000-0000-0000-000000000028', 'secrets', 'delete', 'Delete secrets'),
    ('b0000000-0000-0000-0000-000000000029', 'audit', 'read', 'View audit logs'),
    ('b0000000-0000-0000-0000-000000000030', 'settings', 'read', 'View organization settings'),
    ('b0000000-0000-0000-0000-000000000031', 'settings', 'update', 'Update organization settings'),
    ('b0000000-0000-0000-0000-000000000032', 'agent', 'chat', 'Interact with the AI agent'),
    ('b0000000-0000-0000-0000-000000000033', 'agent', 'configure', 'Configure AI agent behavior'),
    ('b0000000-0000-0000-0000-000000000034', 'dashboard', 'read', 'View dashboard analytics'),
    ('b0000000-0000-0000-0000-000000000035', 'notifications', 'read', 'View notifications'),
    ('b0000000-0000-0000-0000-000000000036', 'notifications', 'manage', 'Manage notification settings');

-- Create roles for demo org
INSERT INTO roles (id, organization_id, name, display_name, description, is_system) VALUES
    ('c0000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000001', 'admin', 'Administrator', 'Full access to all resources', true),
    ('c0000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000001', 'manager', 'Manager', 'Can manage workflows and approve actions', true),
    ('c0000000-0000-0000-0000-000000000003', 'a0000000-0000-0000-0000-000000000001', 'operator', 'Operator', 'Can execute workflows and use tools', true),
    ('c0000000-0000-0000-0000-000000000004', 'a0000000-0000-0000-0000-000000000001', 'viewer', 'Viewer', 'Read-only access', true);

-- Admin gets ALL permissions
INSERT INTO role_permissions (role_id, permission_id)
SELECT 'c0000000-0000-0000-0000-000000000001', id FROM permissions;

-- Manager gets most permissions except delete and settings
INSERT INTO role_permissions (role_id, permission_id)
SELECT 'c0000000-0000-0000-0000-000000000002', id FROM permissions
WHERE action NOT IN ('delete') OR resource IN ('approvals', 'notifications');

-- Operator gets execute, read, and chat permissions
INSERT INTO role_permissions (role_id, permission_id)
SELECT 'c0000000-0000-0000-0000-000000000003', id FROM permissions
WHERE action IN ('read', 'execute', 'chat');

-- Viewer gets read-only permissions
INSERT INTO role_permissions (role_id, permission_id)
SELECT 'c0000000-0000-0000-0000-000000000004', id FROM permissions
WHERE action = 'read';

-- Create demo users (password: "Demo@2024!")
-- bcrypt hash of "Demo@2024!" with cost 12
INSERT INTO users (id, organization_id, email, password_hash, first_name, last_name, display_name, status) VALUES
    ('d0000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000001', 'admin@autopilot.demo', '$2a$12$LJ3m4ys2I8kZMBqHJgTRouOOmXVCQr1Y0v2xEgWL.C6ghZzKqsR6i', 'Alex', 'Admin', 'Alex Admin', 'active'),
    ('d0000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000001', 'manager@autopilot.demo', '$2a$12$LJ3m4ys2I8kZMBqHJgTRouOOmXVCQr1Y0v2xEgWL.C6ghZzKqsR6i', 'Morgan', 'Manager', 'Morgan Manager', 'active'),
    ('d0000000-0000-0000-0000-000000000003', 'a0000000-0000-0000-0000-000000000001', 'operator@autopilot.demo', '$2a$12$LJ3m4ys2I8kZMBqHJgTRouOOmXVCQr1Y0v2xEgWL.C6ghZzKqsR6i', 'Olivia', 'Operator', 'Olivia Operator', 'active'),
    ('d0000000-0000-0000-0000-000000000004', 'a0000000-0000-0000-0000-000000000001', 'viewer@autopilot.demo', '$2a$12$LJ3m4ys2I8kZMBqHJgTRouOOmXVCQr1Y0v2xEgWL.C6ghZzKqsR6i', 'Victor', 'Viewer', 'Victor Viewer', 'active');

-- Assign roles to users
INSERT INTO user_roles (user_id, role_id) VALUES
    ('d0000000-0000-0000-0000-000000000001', 'c0000000-0000-0000-0000-000000000001'),
    ('d0000000-0000-0000-0000-000000000002', 'c0000000-0000-0000-0000-000000000002'),
    ('d0000000-0000-0000-0000-000000000003', 'c0000000-0000-0000-0000-000000000003'),
    ('d0000000-0000-0000-0000-000000000004', 'c0000000-0000-0000-0000-000000000004');

-- Create sample workflow: Customer Complaint Resolution
INSERT INTO workflows (id, organization_id, name, description, category, version, status, trigger_type, steps, created_by) VALUES
    ('e0000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000001',
     'Customer Complaint Resolution', 'Automated customer complaint handling with AI-powered analysis and resolution',
     'customer_support', 1, 'active', 'agent',
     '[{"id":"extract_issue","name":"Extract Issue","type":"agent","agent_prompt":"Analyze the customer complaint and extract: issue type, severity, product/service affected, and customer sentiment.","depends_on":[]},{"id":"retrieve_profile","name":"Retrieve Customer Profile","type":"tool","tool_id":"crm_lookup","input_mapping":{"customer_email":"{{input.email}}"},"depends_on":["extract_issue"]},{"id":"check_crm","name":"Check CRM History","type":"tool","tool_id":"crm_lookup","input_mapping":{"customer_id":"{{retrieve_profile.output.customer_id}}"},"depends_on":["retrieve_profile"]},{"id":"generate_resolution","name":"Generate Resolution","type":"agent","agent_prompt":"Based on the issue analysis and customer history, generate an appropriate resolution. Consider: refund eligibility, replacement options, service credits, or escalation.","depends_on":["check_crm"]},{"id":"create_ticket","name":"Create Support Ticket","type":"tool","tool_id":"jira","input_mapping":{"summary":"{{extract_issue.output.summary}}","description":"{{generate_resolution.output.resolution}}"},"depends_on":["generate_resolution"]},{"id":"send_response","name":"Send Response to Customer","type":"tool","tool_id":"email","input_mapping":{"to":"{{input.email}}","subject":"Re: Your complaint","body":"{{generate_resolution.output.email_body}}"},"depends_on":["create_ticket"]},{"id":"escalate","name":"Escalate if Needed","type":"agent","agent_prompt":"Review the resolution confidence score. If below 0.7, escalate to a human manager.","requires_approval":true,"approval_roles":["manager"],"depends_on":["send_response"]}]',
     'd0000000-0000-0000-0000-000000000001');

-- Create sample workflow: DevOps Incident Response
INSERT INTO workflows (id, organization_id, name, description, category, version, status, trigger_type, steps, created_by) VALUES
    ('e0000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000001',
     'DevOps Incident Response', 'Automated incident detection, analysis, remediation, and reporting',
     'devops', 1, 'active', 'webhook',
     '[{"id":"analyze_alert","name":"Analyze Monitoring Alert","type":"agent","agent_prompt":"Analyze the incoming monitoring alert. Determine: severity, affected service, potential root causes, and recommended actions.","depends_on":[]},{"id":"analyze_logs","name":"Analyze Service Logs","type":"tool","tool_id":"http","input_mapping":{"url":"{{input.log_endpoint}}","method":"GET"},"depends_on":["analyze_alert"]},{"id":"root_cause","name":"Determine Root Cause","type":"agent","agent_prompt":"Based on the alert analysis and log data, determine the most likely root cause and recommend remediation steps.","depends_on":["analyze_logs"]},{"id":"restart_service","name":"Restart Service","type":"tool","tool_id":"kubernetes","input_mapping":{"action":"restart","namespace":"{{input.namespace}}","deployment":"{{input.service}}"},"requires_approval":true,"approval_roles":["admin","manager"],"depends_on":["root_cause"]},{"id":"health_check","name":"Run Health Checks","type":"tool","tool_id":"http","input_mapping":{"url":"{{input.health_endpoint}}","method":"GET"},"depends_on":["restart_service"]},{"id":"notify","name":"Notify Engineers","type":"tool","tool_id":"slack","input_mapping":{"channel":"#incidents","message":"{{root_cause.output.summary}}"},"depends_on":["health_check"]},{"id":"report","name":"Create Incident Report","type":"agent","agent_prompt":"Generate a detailed incident report including: timeline, root cause, remediation steps taken, impact assessment, and prevention recommendations.","depends_on":["notify"]}]',
     'd0000000-0000-0000-0000-000000000001');

-- Create sample workflow: Invoice Processing
INSERT INTO workflows (id, organization_id, name, description, category, version, status, trigger_type, steps, created_by) VALUES
    ('e0000000-0000-0000-0000-000000000003', 'a0000000-0000-0000-0000-000000000001',
     'Invoice Processing', 'End-to-end invoice processing with validation, fraud detection, and ERP integration',
     'finance', 1, 'active', 'event',
     '[{"id":"extract_data","name":"Extract Invoice Data","type":"agent","agent_prompt":"Extract all relevant data from the invoice: vendor name, invoice number, line items, amounts, tax, total, due date, and payment terms.","depends_on":[]},{"id":"validate_vendor","name":"Validate Vendor","type":"tool","tool_id":"sql","input_mapping":{"query":"SELECT * FROM vendors WHERE name = ''{{extract_data.output.vendor_name}}''"},"depends_on":["extract_data"]},{"id":"match_po","name":"Match Purchase Order","type":"tool","tool_id":"sql","input_mapping":{"query":"SELECT * FROM purchase_orders WHERE po_number = ''{{extract_data.output.po_number}}''"},"depends_on":["validate_vendor"]},{"id":"detect_fraud","name":"Fraud Detection","type":"agent","agent_prompt":"Analyze the invoice for fraud indicators: duplicate invoices, unusual amounts, mismatched vendor details, or suspicious patterns.","depends_on":["match_po"]},{"id":"approval","name":"Manager Approval","type":"agent","agent_prompt":"Present the validated invoice for approval with confidence score and any flagged concerns.","requires_approval":true,"approval_roles":["manager","admin"],"depends_on":["detect_fraud"]},{"id":"erp_update","name":"Update ERP System","type":"tool","tool_id":"http","input_mapping":{"url":"{{config.erp_endpoint}}/invoices","method":"POST","body":"{{extract_data.output}}"},"depends_on":["approval"]},{"id":"schedule_payment","name":"Schedule Payment","type":"agent","agent_prompt":"Based on payment terms and current cash flow, recommend optimal payment date.","depends_on":["erp_update"]}]',
     'd0000000-0000-0000-0000-000000000001');

-- Create built-in tools
INSERT INTO tools (id, organization_id, name, display_name, description, category, status, is_built_in, input_schema, timeout_seconds) VALUES
    ('f0000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000001', 'email', 'Email', 'Send emails via SMTP', 'communication', 'active', true, '{"type":"object","properties":{"to":{"type":"string"},"subject":{"type":"string"},"body":{"type":"string"},"cc":{"type":"string"}},"required":["to","subject","body"]}', 30),
    ('f0000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000001', 'slack', 'Slack', 'Send messages to Slack channels', 'communication', 'active', true, '{"type":"object","properties":{"channel":{"type":"string"},"message":{"type":"string"},"thread_ts":{"type":"string"}},"required":["channel","message"]}', 15),
    ('f0000000-0000-0000-0000-000000000003', 'a0000000-0000-0000-0000-000000000001', 'github', 'GitHub', 'Interact with GitHub repositories', 'devops', 'active', true, '{"type":"object","properties":{"action":{"type":"string","enum":["create_issue","list_issues","create_pr","get_file"]},"repo":{"type":"string"},"data":{"type":"object"}},"required":["action","repo"]}', 30),
    ('f0000000-0000-0000-0000-000000000004', 'a0000000-0000-0000-0000-000000000001', 'jira', 'Jira', 'Create and manage Jira tickets', 'project_management', 'active', true, '{"type":"object","properties":{"action":{"type":"string","enum":["create","update","search","get"]},"project":{"type":"string"},"data":{"type":"object"}},"required":["action"]}', 30),
    ('f0000000-0000-0000-0000-000000000005', 'a0000000-0000-0000-0000-000000000001', 'http', 'HTTP Client', 'Make HTTP requests to external APIs', 'custom', 'active', true, '{"type":"object","properties":{"url":{"type":"string"},"method":{"type":"string","enum":["GET","POST","PUT","PATCH","DELETE"]},"headers":{"type":"object"},"body":{"type":"object"}},"required":["url","method"]}', 60),
    ('f0000000-0000-0000-0000-000000000006', 'a0000000-0000-0000-0000-000000000001', 'sql', 'SQL Query', 'Execute read-only SQL queries', 'data', 'active', true, '{"type":"object","properties":{"query":{"type":"string"},"database":{"type":"string"}},"required":["query"]}', 30),
    ('f0000000-0000-0000-0000-000000000007', 'a0000000-0000-0000-0000-000000000001', 'kubernetes', 'Kubernetes', 'Manage Kubernetes resources', 'devops', 'active', true, '{"type":"object","properties":{"action":{"type":"string","enum":["get","list","restart","scale","logs"]},"namespace":{"type":"string"},"resource":{"type":"string"},"name":{"type":"string"}},"required":["action","namespace"]}', 60),
    ('f0000000-0000-0000-0000-000000000008', 'a0000000-0000-0000-0000-000000000001', 'webhook', 'Webhook', 'Send webhook notifications', 'custom', 'active', true, '{"type":"object","properties":{"url":{"type":"string"},"method":{"type":"string"},"payload":{"type":"object"},"headers":{"type":"object"}},"required":["url","payload"]}', 30);
