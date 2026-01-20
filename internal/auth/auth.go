// Package auth provides unified authentication for JWT and API Key based access.
package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// AuthType defines the type of authentication used
type AuthType string

const (
	AuthTypeJWT    AuthType = "jwt"
	AuthTypeAPIKey AuthType = "api_key"
)

// AuthContext holds the authenticated principal's information
type AuthContext struct {
	Type        AuthType  `json:"type"`
	UserID      string    `json:"user_id,omitempty"`      // For JWT auth
	DeveloperID string    `json:"developer_id,omitempty"` // For API Key auth
	TenantIDs   []string  `json:"tenant_ids"`             // Authorized school IDs
	Scopes      []string  `json:"scopes"`                 // Permissions
	ExpiresAt   time.Time `json:"expires_at,omitempty"`
}

// Service provides authentication operations
type Service struct {
	jwtSecret   []byte
	apiKeyStore APIKeyStore
}

// APIKeyStore defines the interface for API key lookups
type APIKeyStore interface {
	GetByPrefix(ctx context.Context, prefix string) (*APIKeyRecord, error)
	ValidateHash(ctx context.Context, keyHash string) (*APIKeyRecord, error)
}

// APIKeyRecord represents a stored API key
type APIKeyRecord struct {
	ID              uuid.UUID `json:"id"`
	DeveloperID     uuid.UUID `json:"developer_id"`
	KeyHash         string    `json:"key_hash"`
	KeyPrefix       string    `json:"key_prefix"`
	Name            string    `json:"name"`
	RateLimitPerMin int       `json:"rate_limit_per_min"`
	CreditBalance   int       `json:"credit_balance"`
	TenantIDs       []string  `json:"tenant_ids"`
	Scopes          []string  `json:"scopes"`
	ExpiresAt       time.Time `json:"expires_at"`
	CreatedAt       time.Time `json:"created_at"`
}

// NewAuthService creates a new authentication service
func NewAuthService() *Service {
	return &Service{
		jwtSecret: []byte("your-secret-key"), // TODO: Load from env
	}
}

// ValidateJWT validates a JWT token and returns the auth context
func (s *Service) ValidateJWT(ctx context.Context, token string) (*AuthContext, error) {
	// TODO: Implement actual JWT validation
	// This is a placeholder implementation
	if token == "" {
		return nil, errors.New("empty token")
	}

	// Parse and validate JWT claims
	// In production, use a proper JWT library like golang-jwt/jwt
	return &AuthContext{
		Type:      AuthTypeJWT,
		UserID:    "user_123",
		TenantIDs: []string{"tenant_abc"},
		Scopes:    []string{"read:own", "write:own"},
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}, nil
}

// ValidateAPIKey validates an API key and returns the auth context
func (s *Service) ValidateAPIKey(ctx context.Context, apiKey string) (*AuthContext, error) {
	if apiKey == "" {
		return nil, errors.New("empty API key")
	}

	// Validate key format: sk_live_xxxxx or sk_test_xxxxx
	if !strings.HasPrefix(apiKey, "sk_live_") && !strings.HasPrefix(apiKey, "sk_test_") {
		return nil, errors.New("invalid API key format")
	}

	// Extract prefix for lookup
	parts := strings.SplitN(apiKey, "_", 3)
	if len(parts) < 3 {
		return nil, errors.New("invalid API key format")
	}
	prefix := parts[0] + "_" + parts[1] + "_" + parts[2][:8]

	// Hash the full key for secure comparison
	hash := sha256.Sum256([]byte(apiKey))
	keyHash := hex.EncodeToString(hash[:])

	// TODO: Lookup in Redis/DB using prefix, then compare hash
	_ = prefix
	_ = keyHash

	// Placeholder response
	return &AuthContext{
		Type:        AuthTypeAPIKey,
		DeveloperID: "dev_456",
		TenantIDs:   []string{"tenant_abc", "tenant_xyz"},
		Scopes:      []string{"read:all", "write:all"},
		ExpiresAt:   time.Now().Add(365 * 24 * time.Hour),
	}, nil
}

// HasScope checks if the auth context has a specific scope
func (ac *AuthContext) HasScope(scope string) bool {
	for _, s := range ac.Scopes {
		if s == scope || s == "*" {
			return true
		}
	}
	return false
}

// HasTenantAccess checks if the auth context has access to a specific tenant
func (ac *AuthContext) HasTenantAccess(tenantID string) bool {
	for _, t := range ac.TenantIDs {
		if t == tenantID || t == "*" {
			return true
		}
	}
	return false
}

// IsExpired checks if the auth context has expired
func (ac *AuthContext) IsExpired() bool {
	if ac.ExpiresAt.IsZero() {
		return false
	}
	return time.Now().After(ac.ExpiresAt)
}
