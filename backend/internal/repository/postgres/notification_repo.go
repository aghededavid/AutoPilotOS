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

// NotificationRepository implements domain.NotificationRepository.
type NotificationRepository struct {
	db DBTX
}

// NewNotificationRepository creates a new NotificationRepository.
func NewNotificationRepository(db DBTX) *NotificationRepository {
	return &NotificationRepository{db: db}
}

// Create inserts a new notification.
func (r *NotificationRepository) Create(notification *domain.Notification) error {
	query := `
		INSERT INTO notifications (
			organization_id, user_id, type, title, message, link, 
			is_read, reference_type, reference_id
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9
		) RETURNING id, created_at
	`

	err := r.db.QueryRow(context.Background(), query,
		notification.OrganizationID, notification.UserID, notification.Type,
		notification.Title, notification.Message, notification.Link,
		notification.IsRead, notification.ReferenceType, notification.ReferenceID,
	).Scan(&notification.ID, &notification.CreatedAt)

	if err != nil {
		return fmt.Errorf("postgres: failed to create notification: %w", err)
	}

	return nil
}

// ListByUser retrieves a paginated list of notifications for a user.
func (r *NotificationRepository) ListByUser(userID uuid.UUID, filter domain.ListFilter) ([]*domain.Notification, int64, error) {
	ctx := context.Background()
	
	baseQuery := `FROM notifications WHERE user_id = $1`
	args := []interface{}{userID}
	argCounter := 2

	// Only filter unread if specified
	if filter.Search == "unread" {
		baseQuery += " AND is_read = false"
	}

	// Count query
	countQuery := "SELECT COUNT(*) " + baseQuery
	var total int64
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("postgres: failed to count notifications: %w", err)
	}

	// Select query
	selectQuery := fmt.Sprintf(`
		SELECT 
			id, organization_id, user_id, type, title, message, link, 
			is_read, reference_type, reference_id, created_at
		%s
		ORDER BY created_at DESC
	`, baseQuery)

	selectQuery = buildPaginationQuery(selectQuery, filter.Offset(), filter.Limit())

	rows, err := r.db.Query(ctx, selectQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("postgres: failed to query notifications: %w", err)
	}
	defer rows.Close()

	var notifications []*domain.Notification
	for rows.Next() {
		n := &domain.Notification{}
		err := rows.Scan(
			&n.ID, &n.OrganizationID, &n.UserID, &n.Type, &n.Title, &n.Message, &n.Link,
			&n.IsRead, &n.ReferenceType, &n.ReferenceID, &n.CreatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("postgres: failed to scan notification row: %w", err)
		}
		notifications = append(notifications, n)
	}

	return notifications, total, nil
}

// MarkAsRead marks a single notification as read.
func (r *NotificationRepository) MarkAsRead(id uuid.UUID) error {
	query := `UPDATE notifications SET is_read = true WHERE id = $1`

	tag, err := r.db.Exec(context.Background(), query, id)
	if err != nil {
		return fmt.Errorf("postgres: failed to mark notification as read: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return appErr.NewNotFound("Notification")
	}

	return nil
}

// MarkAllAsRead marks all notifications for a user as read.
func (r *NotificationRepository) MarkAllAsRead(userID uuid.UUID) error {
	query := `UPDATE notifications SET is_read = true WHERE user_id = $1 AND is_read = false`

	_, err := r.db.Exec(context.Background(), query, userID)
	if err != nil {
		return fmt.Errorf("postgres: failed to mark all notifications as read: %w", err)
	}

	return nil
}

// Delete logically deletes a notification (hard delete in this case since it's just a notification).
func (r *NotificationRepository) Delete(id uuid.UUID) error {
	query := `DELETE FROM notifications WHERE id = $1`

	tag, err := r.db.Exec(context.Background(), query, id)
	if err != nil {
		return fmt.Errorf("postgres: failed to delete notification: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return appErr.NewNotFound("Notification")
	}

	return nil
}

// GetUnreadCount returns the number of unread notifications for a user.
func (r *NotificationRepository) GetUnreadCount(userID uuid.UUID) (int64, error) {
	query := `SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND is_read = false`
	var count int64
	err := r.db.QueryRow(context.Background(), query, userID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("postgres: failed to count unread notifications: %w", err)
	}
	return count, nil
}

// CreateTemplate inserts a new notification template.
func (r *NotificationRepository) CreateTemplate(template *domain.NotificationTemplate) error {
	query := `
		INSERT INTO notification_templates (
			organization_id, name, description, type, channels, 
			subject_template, body_template, variables, is_active
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9
		) RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(context.Background(), query,
		template.OrganizationID, template.Name, template.Description, template.Type,
		template.Channels, template.SubjectTemplate, template.BodyTemplate,
		template.Variables, template.IsActive,
	).Scan(&template.ID, &template.CreatedAt, &template.UpdatedAt)

	if err != nil {
		if IsUniqueViolation(err) {
			return appErr.NewConflict(fmt.Sprintf("Template '%s' already exists", template.Name))
		}
		return fmt.Errorf("postgres: failed to create notification template: %w", err)
	}

	return nil
}

// GetTemplateByName retrieves a notification template by name.
func (r *NotificationRepository) GetTemplateByName(orgID uuid.UUID, name string) (*domain.NotificationTemplate, error) {
	query := `
		SELECT 
			id, organization_id, name, description, type, channels, 
			subject_template, body_template, variables, is_active, 
			created_at, updated_at
		FROM notification_templates 
		WHERE organization_id = $1 AND name = $2
	`

	var t domain.NotificationTemplate
	err := r.db.QueryRow(context.Background(), query, orgID, name).Scan(
		&t.ID, &t.OrganizationID, &t.Name, &t.Description, &t.Type, &t.Channels,
		&t.SubjectTemplate, &t.BodyTemplate, &t.Variables, &t.IsActive,
		&t.CreatedAt, &t.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, appErr.NewNotFound(fmt.Sprintf("Notification template '%s'", name))
		}
		return nil, fmt.Errorf("postgres: failed to get notification template by name: %w", err)
	}

	return &t, nil
}
