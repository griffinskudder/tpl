package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/bobbysciacchitano/thepartyline/internal/models"
	"github.com/bobbysciacchitano/thepartyline/internal/repository"
)

type AccessKeyService struct {
	repository repository.Repository
}

func NewAccessKeyService(repository repository.Repository) *AccessKeyService {
	return &AccessKeyService{
		repository: repository,
	}
}

// Create generates a new access key, stores a SHA-256 hash of it, and returns
// the plaintext key. The plaintext is only available at creation time — it
// cannot be recovered from the stored hash.
func (s *AccessKeyService) Create(ctx context.Context, name string) (*models.AccessKey, string, error) {
	raw := make([]byte, 32)

	if _, err := rand.Read(raw); err != nil {
		return nil, "", fmt.Errorf("generate key: %w", err)
	}

	plaintext := "tpl_" + base64.RawURLEncoding.EncodeToString(raw)

	sum := sha256.Sum256([]byte(plaintext))
	keyHash := hex.EncodeToString(sum[:])

	key := &models.AccessKey{
		Name:      name,
		KeyHash:   keyHash,
		CreatedAt: time.Now().UTC(),
	}

	if err := s.repository.CreateAccessKey(ctx, key); err != nil {
		return nil, "", fmt.Errorf("store access key: %w", err)
	}

	return key, plaintext, nil
}

// VerifyAccessKey checks a plaintext key against stored hashes and returns the
// matching key record. Returns an error if the key is not found.
func (s *AccessKeyService) VerifyAccessKey(ctx context.Context, plaintext string) (*models.AccessKey, error) {
	sum := sha256.Sum256([]byte(plaintext))
	hash := hex.EncodeToString(sum[:])

	key, err := s.repository.GetAccessKeyByHash(ctx, hash)

	if err != nil {
		return nil, fmt.Errorf("look up access key: %w", err)
	}

	if key == nil {
		return nil, fmt.Errorf("invalid access key")
	}

	return key, nil
}

// Delete removes an access key by ID.
func (s *AccessKeyService) Delete(ctx context.Context, id string) error {
	if err := s.repository.DeleteAccessKey(ctx, id); err != nil {
		return fmt.Errorf("delete access key: %w", err)
	}

	return nil
}
