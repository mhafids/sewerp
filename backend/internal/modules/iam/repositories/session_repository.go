package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/modules/iam/entities"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
)

type sessionBunModel struct {
	bun.BaseModel `bun:"table:iam.sessions,alias:s"`

	ID            uuid.UUID  `bun:"id,pk,type:uuid"`
	UserID        uuid.UUID  `bun:"user_id,notnull,type:uuid"`
	AccessHash    string     `bun:"access_token_hash,notnull"`
	RefreshHash   string     `bun:"refresh_token_hash,notnull"`
	PreviousHash  *string    `bun:"previous_refresh_hash"`
	PreviousUntil *time.Time `bun:"previous_refresh_expires_at"`

	AccessExpiresAt  time.Time `bun:"access_expires_at,notnull"`
	RefreshExpiresAt time.Time `bun:"refresh_expires_at,notnull"`

	GoogleAccessTokenEnc  string     `bun:"google_access_token_enc,notnull"`
	GoogleRefreshTokenEnc string     `bun:"google_refresh_token_enc,notnull"`
	GoogleIDTokenEnc      string     `bun:"google_id_token_enc,notnull"`
	GoogleTokenExpiresAt  *time.Time `bun:"google_token_expires_at"`

	EncryptedDEK string `bun:"encrypted_dek,notnull"`
	KEKVersion   int16  `bun:"kek_version,notnull"`

	IPAddress string `bun:"ip_address,nullzero"`
	UserAgent string `bun:"user_agent,nullzero"`

	LastUsedAt    *time.Time `bun:"last_used_at"`
	RevokedAt     *time.Time `bun:"revoked_at"`
	RevokedReason string     `bun:"revoked_reason,nullzero"`
	CreatedAt     time.Time  `bun:"created_at,notnull"`
}

type oauthStateBunModel struct {
	bun.BaseModel `bun:"table:iam.oauth_states,alias:os"`

	StateHash       string     `bun:"state_hash,pk"`
	CodeVerifierEnc string     `bun:"code_verifier_enc,notnull"`
	RedirectURI     string     `bun:"redirect_uri,notnull"`
	ReturnTo        string     `bun:"return_to,nullzero"`
	EncryptedDEK    string     `bun:"encrypted_dek,notnull"`
	KEKVersion      int16      `bun:"kek_version,notnull"`
	ExpiresAt       time.Time  `bun:"expires_at,notnull"`
	ConsumedAt      *time.Time `bun:"consumed_at"`
	CreatedAt       time.Time  `bun:"created_at,notnull"`
}

type endpointPolicyBunModel struct {
	bun.BaseModel `bun:"table:iam.endpoint_permissions,alias:ep"`

	ID             uuid.UUID `bun:"id,pk,type:uuid"`
	Method         string    `bun:"method,notnull"`
	PathPattern    string    `bun:"path_pattern,notnull"`
	PermissionCode string    `bun:"permission_code,nullzero"`
	IsPublic       bool      `bun:"is_public,notnull"`
}

type authEventBunModel struct {
	bun.BaseModel `bun:"table:iam.auth_events,alias:ae"`

	ID            uuid.UUID  `bun:"id,pk,type:uuid"`
	ActorUserID   *uuid.UUID `bun:"actor_user_id"`
	SubjectUserID *uuid.UUID `bun:"subject_user_id"`
	Event         string     `bun:"event,notnull"`
	IPAddress     string     `bun:"ip_address,nullzero"`
	UserAgent     string     `bun:"user_agent,nullzero"`
	MetadataEnc   string     `bun:"metadata_enc,notnull"`
	EncryptedDEK  string     `bun:"encrypted_dek,nullzero"`
	KEKVersion    int16      `bun:"kek_version,notnull"`
	CreatedAt     time.Time  `bun:"created_at,notnull"`
}

type SessionRepository struct {
	db *bun.DB
}

func NewSessionRepository(db *bun.DB) SessionRepository {
	return SessionRepository{db: db}
}

func (r SessionRepository) Create(ctx context.Context, s entities.Session) error {
	row := toSessionModel(s)
	if _, err := r.db.NewInsert().Model(&row).Exec(ctx); err != nil {
		return fmt.Errorf("insert session: %w", err)
	}
	return nil
}

func (r SessionRepository) FindByAccessHash(ctx context.Context, hash string) (entities.Session, error) {
	return r.findBy(ctx, "access_token_hash = ?", hash)
}

func (r SessionRepository) FindByRefreshHash(ctx context.Context, hash string) (entities.Session, error) {
	return r.findBy(ctx, "refresh_token_hash = ?", hash)
}

func (r SessionRepository) FindByPreviousRefreshHash(ctx context.Context, hash string) (entities.Session, error) {
	return r.findBy(ctx, "previous_refresh_hash = ?", hash)
}

func (r SessionRepository) findBy(ctx context.Context, condition string, arg any) (entities.Session, error) {
	var row sessionBunModel
	if err := r.db.NewSelect().Model(&row).Where(condition, arg).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.Session{}, sharedentities.ErrNotFound
		}
		return entities.Session{}, fmt.Errorf("find session: %w", err)
	}
	return toSession(row), nil
}

func (r SessionRepository) Rotate(ctx context.Context, s entities.Session) error {
	row := toSessionModel(s)
	_, err := r.db.NewUpdate().Model(&row).
		Column("access_token_hash", "refresh_token_hash", "previous_refresh_hash",
			"previous_refresh_expires_at", "access_expires_at", "refresh_expires_at",
			"google_access_token_enc", "google_refresh_token_enc", "google_id_token_enc",
			"google_token_expires_at", "last_used_at").
		Where("id = ?", s.ID).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("rotate session: %w", err)
	}
	return nil
}

func (r SessionRepository) Touch(ctx context.Context, id uuid.UUID, at time.Time) error {
	_, err := r.db.NewUpdate().Model((*sessionBunModel)(nil)).
		Set("last_used_at = ?", at).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("touch session: %w", err)
	}
	return nil
}

func (r SessionRepository) Revoke(ctx context.Context, id uuid.UUID, reason string) error {
	_, err := r.db.NewUpdate().Model((*sessionBunModel)(nil)).
		Set("revoked_at = NOW()").
		Set("revoked_reason = ?", reason).
		Where("id = ? AND revoked_at IS NULL", id).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}
	return nil
}

func (r SessionRepository) RevokeByUser(ctx context.Context, userID uuid.UUID, reason string) error {
	_, err := r.db.NewUpdate().Model((*sessionBunModel)(nil)).
		Set("revoked_at = NOW()").
		Set("revoked_reason = ?", reason).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("revoke user sessions: %w", err)
	}
	return nil
}

// OAuth state ----------------------------------------------------------------

func (r SessionRepository) CreateOAuthState(ctx context.Context, s entities.OAuthState) error {
	row := oauthStateBunModel{
		StateHash: s.StateHash, CodeVerifierEnc: s.CodeVerifierEnc, RedirectURI: s.RedirectURI,
		ReturnTo: s.ReturnTo, EncryptedDEK: s.EncryptedDEK, KEKVersion: s.KEKVersion,
		ExpiresAt: s.ExpiresAt, ConsumedAt: s.ConsumedAt, CreatedAt: s.CreatedAt,
	}
	if _, err := r.db.NewInsert().Model(&row).Exec(ctx); err != nil {
		return fmt.Errorf("insert oauth state: %w", err)
	}
	return nil
}

func (r SessionRepository) ConsumeOAuthState(ctx context.Context, stateHash string) (entities.OAuthState, error) {
	var row oauthStateBunModel
	if err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if err := tx.NewSelect().Model(&row).
			Where("state_hash = ?", stateHash).
			Where("consumed_at IS NULL").
			Where("expires_at > NOW()").
			For("UPDATE").
			Scan(ctx); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return sharedentities.ErrNotFound
			}
			return fmt.Errorf("load oauth state: %w", err)
		}
		if _, err := tx.NewUpdate().Model((*oauthStateBunModel)(nil)).
			Set("consumed_at = NOW()").
			Where("state_hash = ?", stateHash).
			Exec(ctx); err != nil {
			return fmt.Errorf("consume oauth state: %w", err)
		}
		return nil
	}); err != nil {
		return entities.OAuthState{}, err
	}
	return entities.OAuthState{
		StateHash: row.StateHash, CodeVerifierEnc: row.CodeVerifierEnc, RedirectURI: row.RedirectURI,
		ReturnTo: row.ReturnTo, EncryptedDEK: row.EncryptedDEK, KEKVersion: row.KEKVersion,
		ExpiresAt: row.ExpiresAt, ConsumedAt: row.ConsumedAt, CreatedAt: row.CreatedAt,
	}, nil
}

// Endpoint policies ----------------------------------------------------------

type EndpointPolicyRepository struct {
	db *bun.DB
}

func NewEndpointPolicyRepository(db *bun.DB) EndpointPolicyRepository {
	return EndpointPolicyRepository{db: db}
}

func (r EndpointPolicyRepository) List(ctx context.Context) ([]entities.EndpointPolicy, error) {
	var rows []endpointPolicyBunModel
	if err := r.db.NewSelect().Model(&rows).Scan(ctx); err != nil {
		return nil, fmt.Errorf("list endpoint policies: %w", err)
	}
	out := make([]entities.EndpointPolicy, 0, len(rows))
	for _, row := range rows {
		out = append(out, entities.EndpointPolicy{Method: row.Method, PathPattern: row.PathPattern, PermissionCode: row.PermissionCode, IsPublic: row.IsPublic})
	}
	return out, nil
}

// Auth events ----------------------------------------------------------------

type AuthEventRepository struct {
	db *bun.DB
}

func NewAuthEventRepository(db *bun.DB) AuthEventRepository {
	return AuthEventRepository{db: db}
}

func (r AuthEventRepository) Create(ctx context.Context, event entities.AuthEvent) error {
	row := authEventBunModel{
		ID: event.ID, ActorUserID: event.ActorUserID, SubjectUserID: event.SubjectUserID,
		Event: event.Event, IPAddress: event.IPAddress, UserAgent: event.UserAgent,
		MetadataEnc: event.MetadataEnc, EncryptedDEK: event.EncryptedDEK,
		KEKVersion: event.KEKVersion, CreatedAt: event.CreatedAt,
	}
	if _, err := r.db.NewInsert().Model(&row).Exec(ctx); err != nil {
		return fmt.Errorf("insert auth event: %w", err)
	}
	return nil
}

// Mappers --------------------------------------------------------------------

func toSession(row sessionBunModel) entities.Session {
	return entities.Session{
		ID: row.ID, UserID: row.UserID,
		AccessHash: row.AccessHash, RefreshHash: row.RefreshHash,
		PreviousHash: row.PreviousHash, PreviousUntil: row.PreviousUntil,
		AccessExpiresAt: row.AccessExpiresAt, RefreshExpiresAt: row.RefreshExpiresAt,
		GoogleAccessTokenEnc: row.GoogleAccessTokenEnc, GoogleRefreshTokenEnc: row.GoogleRefreshTokenEnc,
		GoogleIDTokenEnc: row.GoogleIDTokenEnc, GoogleTokenExpiresAt: row.GoogleTokenExpiresAt,
		EncryptedDEK: row.EncryptedDEK, KEKVersion: row.KEKVersion,
		IPAddress: row.IPAddress, UserAgent: row.UserAgent,
		LastUsedAt: row.LastUsedAt, RevokedAt: row.RevokedAt, RevokedReason: row.RevokedReason,
		CreatedAt: row.CreatedAt,
	}
}

func toSessionModel(s entities.Session) sessionBunModel {
	return sessionBunModel{
		ID: s.ID, UserID: s.UserID,
		AccessHash: s.AccessHash, RefreshHash: s.RefreshHash,
		PreviousHash: s.PreviousHash, PreviousUntil: s.PreviousUntil,
		AccessExpiresAt: s.AccessExpiresAt, RefreshExpiresAt: s.RefreshExpiresAt,
		GoogleAccessTokenEnc: s.GoogleAccessTokenEnc, GoogleRefreshTokenEnc: s.GoogleRefreshTokenEnc,
		GoogleIDTokenEnc: s.GoogleIDTokenEnc, GoogleTokenExpiresAt: s.GoogleTokenExpiresAt,
		EncryptedDEK: s.EncryptedDEK, KEKVersion: s.KEKVersion,
		IPAddress: s.IPAddress, UserAgent: s.UserAgent,
		LastUsedAt: s.LastUsedAt, RevokedAt: s.RevokedAt, RevokedReason: s.RevokedReason,
		CreatedAt: s.CreatedAt,
	}
}
