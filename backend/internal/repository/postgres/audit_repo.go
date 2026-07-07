package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/autopilot-ai/autopilot/internal/domain"
)

// AuditLogRepository implements domain.AuditLogRepository.
type AuditLogRepository struct {
	db DBTX
}

// NewAuditLogRepository creates a new AuditLogRepository.
func NewAuditLogRepository(db DBTX) *AuditLogRepository {
	return &AuditLogRepository{db: db}
}

// Create inserts a new audit log entry.
func (r *AuditLogRepository) Create(log *domain.AuditLog) error {
	query := `
		INSERT INTO audit_logs (
			organization_id, user_id, action, resource, resource_id, 
			details, ip_address, user_agent
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8
		) RETURNING id, created_at
	`

	err := r.db.QueryRow(context.Background(), query,
		log.OrganizationID, log.UserID, log.Action, log.Resource, log.ResourceID,
		log.Details, log.IPAddress, log.UserAgent,
	).Scan(&log.ID, &log.CreatedAt)

	if err != nil {
		return fmt.Errorf("postgres: failed to create audit log: %w", err)
	}

	return nil
}

// List retrieves a paginated list of audit logs.
func (r *AuditLogRepository) List(filter domain.ListFilter) ([]*domain.AuditLog, int64, error) {
	ctx := context.Background()
	
	baseQuery := `FROM audit_logs WHERE 1=1`
	var args []interface{}
	argCounter := 1

	if filter.OrgID != "" {
		baseQuery += fmt.Sprintf(" AND organization_id = $%d", argCounter)
		args = append(args, filter.OrgID)
		argCounter++
	}

	if filter.Search != "" {
		baseQuery += fmt.Sprintf(" AND (resource ILIKE $%d OR action = $%d OR resource_id = $%d)", argCounter, argCounter+1, argCounter+2)
		args = append(args, "%"+filter.Search+"%", filter.Search, filter.Search)
		argCounter += 3
	}

	// Count query
	countQuery := "SELECT COUNT(*) " + baseQuery
	var total int64
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("postgres: failed to count audit logs: %w", err)
	}

	// Select query
	selectQuery := fmt.Sprintf(`
		SELECT 
			id, organization_id, user_id, action, resource, resource_id, 
			details, ip_address, user_agent, created_at
		%s
		ORDER BY created_at DESC
	`, baseQuery)

	selectQuery = buildPaginationQuery(selectQuery, filter.Offset(), filter.Limit())

	rows, err := r.db.Query(ctx, selectQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("postgres: failed to query audit logs: %w", err)
	}
	defer rows.Close()

	var logs []*domain.AuditLog
	for rows.Next() {
		l := &domain.AuditLog{}
		err := rows.Scan(
			&l.ID, &l.OrganizationID, &l.UserID, &l.Action, &l.Resource, &l.ResourceID,
			&l.Details, &l.IPAddress, &l.UserAgent, &l.CreatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("postgres: failed to scan audit log row: %w", err)
		}
		logs = append(logs, l)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("postgres: error iterating audit log rows: %w", err)
	}

	return logs, total, nil
}

// BulkCreate inserts multiple audit log entries efficiently.
func (r *AuditLogRepository) BulkCreate(logs []*domain.AuditLog) error {
	if len(logs) == 0 {
		return nil
	}

	// Fast path using pgx.CopyFrom for high-throughput insertion
	rows := make([][]interface{}, len(logs))
	for i, log := range logs {
		rows[i] = []interface{}{
			log.OrganizationID,
			log.UserID,
			log.Action,
			log.Resource,
			log.ResourceID,
			log.Details,
			log.IPAddress,
			log.UserAgent,
		}
	}

	copyCount, err := r.db.(*DB).CopyFrom(
		context.Background(),
		pgx.Identifier{"audit_logs"},
		[]string{"organization_id", "user_id", "action", "resource", "resource_id", "details", "ip_address", "user_agent"},
		pgx.CopyFromRows(rows),
	)

	if err != nil {
		return fmt.Errorf("postgres: failed to bulk insert audit logs: %w", err)
	}

	if int(copyCount) != len(logs) {
		return fmt.Errorf("postgres: only inserted %d out of %d audit logs", copyCount, len(logs))
	}

	return nil
}
