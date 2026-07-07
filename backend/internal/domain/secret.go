package domain

import (
	"time"

	"github.com/google/uuid"
)

// Secret stores encrypted credentials for tool integrations.
type Secret struct {
	ID             uuid.UUID `json:"id" db:"id"`
	OrganizationID uuid.UUID `json:"organization_id" db:"organization_id"`
	Name           string    `json:"name" db:"name"`
	Description    string    `json:"description" db:"description"`
	EncryptedValue string    `json:"-" db:"encrypted_value"`
	Version        int       `json:"version" db:"version"`
	Provider       string    `json:"provider" db:"provider"`
	ExpiresAt      *time.Time `json:"expires_at" db:"expires_at"`
	RotatedAt      *time.Time `json:"rotated_at" db:"rotated_at"`
	CreatedBy      uuid.UUID `json:"created_by" db:"created_by"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

// SecretRepository defines data access for secrets.
type SecretRepository interface {
	Create(secret *Secret) error
	GetByID(id uuid.UUID) (*Secret, error)
	GetByName(orgID uuid.UUID, name string) (*Secret, error)
	Update(secret *Secret) error
	Delete(id uuid.UUID) error
	List(filter ListFilter) ([]*Secret, int64, error)
	GetDecryptedValue(id uuid.UUID) (string, error)
}
