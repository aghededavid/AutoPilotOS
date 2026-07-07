package domain

import (
	"time"

	"github.com/google/uuid"
)

// Organization represents a tenant in the multi-tenant system.
type Organization struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	Name        string     `json:"name" db:"name"`
	Slug        string     `json:"slug" db:"slug"`
	Description string     `json:"description" db:"description"`
	LogoURL     string     `json:"logo_url" db:"logo_url"`
	Plan        string     `json:"plan" db:"plan"`
	IsActive    bool       `json:"is_active" db:"is_active"`
	Settings    JSONMap    `json:"settings" db:"settings"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
}

// OrganizationRepository defines the data access interface for organizations.
type OrganizationRepository interface {
	Create(org *Organization) error
	GetByID(id uuid.UUID) (*Organization, error)
	GetBySlug(slug string) (*Organization, error)
	Update(org *Organization) error
	Delete(id uuid.UUID) error
	List(filter ListFilter) ([]*Organization, int64, error)
}
