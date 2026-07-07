package domain

import (
	"time"

	"github.com/google/uuid"
)

// NotificationType categorizes notifications.
type NotificationType string

const (
	NotificationInfo     NotificationType = "info"
	NotificationSuccess  NotificationType = "success"
	NotificationWarning  NotificationType = "warning"
	NotificationError    NotificationType = "error"
	NotificationApproval NotificationType = "approval"
)

// NotificationChannel defines delivery channels.
type NotificationChannel string

const (
	ChannelInApp NotificationChannel = "in_app"
	ChannelEmail NotificationChannel = "email"
	ChannelSlack NotificationChannel = "slack"
	ChannelTeams NotificationChannel = "teams"
)

// Notification represents a user notification.
type Notification struct {
	ID             uuid.UUID           `json:"id" db:"id"`
	OrganizationID uuid.UUID           `json:"organization_id" db:"organization_id"`
	UserID         uuid.UUID           `json:"user_id" db:"user_id"`
	Type           NotificationType    `json:"type" db:"type"`
	Channel        NotificationChannel `json:"channel" db:"channel"`
	Title          string              `json:"title" db:"title"`
	Message        string              `json:"message" db:"message"`
	Data           JSONMap             `json:"data" db:"data"`
	IsRead         bool                `json:"is_read" db:"is_read"`
	ReadAt         *time.Time          `json:"read_at" db:"read_at"`
	CreatedAt      time.Time           `json:"created_at" db:"created_at"`
}

// NotificationRepository defines data access for notifications.
type NotificationRepository interface {
	Create(notification *Notification) error
	GetByID(id uuid.UUID) (*Notification, error)
	MarkAsRead(id uuid.UUID) error
	MarkAllAsRead(userID uuid.UUID) error
	List(userID uuid.UUID, filter ListFilter) ([]*Notification, int64, error)
	GetUnreadCount(userID uuid.UUID) (int64, error)
	Delete(id uuid.UUID) error
}
