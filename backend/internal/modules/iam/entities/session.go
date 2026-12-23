package entities

import (
	"time"

	"github.com/google/uuid"
)

// Session stores one login. Own tokens are hash-only; Google tokens are
// envelope-encrypted with the per-session DEK.
type Session struct {
	ID            uuid.UUID
	UserID        uuid.UUID
	AccessHash    string
	RefreshHash   string
	PreviousHash  *string
	PreviousUntil *time.Time

	AccessExpiresAt  time.Time
	RefreshExpiresAt time.Time

	GoogleAccessTokenEnc  string
	GoogleRefreshTokenEnc string
	GoogleIDTokenEnc      string
	GoogleTokenExpiresAt  *time.Time

	EncryptedDEK string
	KEKVersion   int16

	IPAddress string
	UserAgent string

	LastUsedAt    *time.Time
	RevokedAt     *time.Time
	RevokedReason string
	CreatedAt     time.Time
}

// OAuthState is a single-use OAuth login attempt.
type OAuthState struct {
	StateHash       string
	CodeVerifierEnc string
	RedirectURI     string
	ReturnTo        string
	EncryptedDEK    string
	KEKVersion      int16
	ExpiresAt       time.Time
	ConsumedAt      *time.Time
	CreatedAt       time.Time
}

// AuthEvent is an append-only audit record for IAM activity.
type AuthEvent struct {
	ID            uuid.UUID
	ActorUserID   *uuid.UUID
	SubjectUserID *uuid.UUID
	Event         string
	IPAddress     string
	UserAgent     string
	MetadataEnc   string
	EncryptedDEK  string
	KEKVersion    int16
	CreatedAt     time.Time
}

// EndpointPolicy maps an HTTP method + path pattern to a required permission.
// IsPublic bypasses authentication; a nil PermissionID means "authenticated only".
type EndpointPolicy struct {
	Method         string
	PathPattern    string
	PermissionCode string
	IsPublic       bool
}

// GoogleIdentity is the normalized result of a Google OAuth exchange.
type GoogleIdentity struct {
	Sub           string
	Email         string
	EmailVerified bool
	Name          string
	Picture       string

	AccessToken  string
	RefreshToken string
	IDToken      string
	TokenExpiry  time.Time
}
