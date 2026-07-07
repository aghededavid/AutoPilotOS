package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/autopilot-ai/autopilot/internal/domain"
	"github.com/autopilot-ai/autopilot/pkg/crypto"
)

// SecretService handles business logic for encrypted secrets.
type SecretService struct {
	secretRepo domain.SecretRepository
	kms        crypto.KMS // Inject a KMS wrapper for envelope encryption
}

// NewSecretService creates a new SecretService.
func NewSecretService(secretRepo domain.SecretRepository, kms crypto.KMS) *SecretService {
	return &SecretService{
		secretRepo: secretRepo,
		kms:        kms,
	}
}

// StoreSecret encrypts and stores a new secret.
func (s *SecretService) StoreSecret(ctx context.Context, secret *domain.Secret, plaintextValue string) error {
	// Encrypt the value using KMS
	encrypted, keyID, err := s.kms.Encrypt(ctx, []byte(plaintextValue))
	if err != nil {
		return fmt.Errorf("failed to encrypt secret: %w", err)
	}

	secret.EncryptedValue = encrypted
	secret.KMSKeyID = keyID
	secret.Version = 1

	return s.secretRepo.Create(secret)
}

// GetDecryptedSecret retrieves and decrypts a secret.
func (s *SecretService) GetDecryptedSecret(ctx context.Context, id uuid.UUID) (string, error) {
	secret, err := s.secretRepo.GetByID(id)
	if err != nil {
		return "", err
	}

	// Decrypt the value
	plaintext, err := s.kms.Decrypt(ctx, secret.EncryptedValue, secret.KMSKeyID)
	if err != nil {
		return "", fmt.Errorf("failed to decrypt secret: %w", err)
	}

	// Fire-and-forget record usage
	_ = s.secretRepo.RecordUsage(id)

	return string(plaintext), nil
}

// ListSecrets retrieves metadata for secrets (without values).
func (s *SecretService) ListSecrets(ctx context.Context, filter domain.ListFilter) ([]*domain.Secret, int64, error) {
	return s.secretRepo.List(filter)
}

// DeleteSecret removes a secret.
func (s *SecretService) DeleteSecret(ctx context.Context, id uuid.UUID) error {
	return s.secretRepo.Delete(id)
}
