package usecases

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	infracrypto "github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	"github.com/hikuga/sewerp/backend/internal/modules/iam/entities"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
)

var (
	ErrUserPending     = errors.New("user pending approval")
	ErrUserRejected    = errors.New("user rejected")
	ErrUserSuspended   = errors.New("user suspended")
	ErrInvalidState    = errors.New("invalid or expired oauth state")
	ErrEmailNotAllowed = errors.New("google account email is not allowed")
	ErrDevLoginOff     = errors.New("dev login is disabled")
)

const oauthStateTTL = 10 * time.Minute
const refreshGrace = 10 * time.Second

// GoogleProvider abstracts the Google OIDC integration so it can be faked in tests.
type GoogleProvider interface {
	AuthCodeURL(state, codeVerifier string) string
	Exchange(ctx context.Context, code, codeVerifier string) (entities.GoogleIdentity, error)
}

type AuthConfig struct {
	AccessTTL            time.Duration
	RefreshTTL           time.Duration
	BootstrapOwnerEmails []string
	AllowedDomains       []string
	DevLoginEnabled      bool
	DevDefaultRoleSlugs  []string
	AppEnv               string
}

type LoginResult struct {
	AccessToken  string
	RefreshToken string
	User         entities.User
	Status       entities.UserStatus
}

type AuthUsecase struct {
	users    entities.UserRepository
	sessions entities.SessionRepository
	events   entities.AuthEventRepository
	roles    entities.RoleRepository
	envelope infracrypto.EnvelopeCrypto
	blindKey []byte
	provider GoogleProvider
	cfg      AuthConfig
}

func NewAuthUsecase(
	users entities.UserRepository,
	sessions entities.SessionRepository,
	events entities.AuthEventRepository,
	roles entities.RoleRepository,
	envelope infracrypto.EnvelopeCrypto,
	blindKey []byte,
	provider GoogleProvider,
	cfg AuthConfig,
) AuthUsecase {
	return AuthUsecase{
		users: users, sessions: sessions, events: events, roles: roles,
		envelope: envelope, blindKey: blindKey, provider: provider, cfg: cfg,
	}
}

// StartGoogle creates a single-use OAuth state + PKCE verifier and returns the consent URL.
func (u AuthUsecase) StartGoogle(ctx context.Context, returnTo, ip, ua string) (string, error) {
	stateRaw, err := randomURLSafe(32)
	if err != nil {
		return "", err
	}
	verifier := randomURLSafeMust(48)
	stateHash := infracrypto.HashToken(stateRaw)

	dek, err := u.envelope.GenerateDEK()
	if err != nil {
		return "", err
	}
	verifierEnc, err := u.envelope.EncryptField(dek, verifier, "state:"+stateHash+":verifier")
	if err != nil {
		return "", err
	}
	wrappedDEK, kekVer, err := u.envelope.WrapDEK(dek, "state:"+stateHash)
	if err != nil {
		return "", err
	}

	if err := u.sessions.CreateOAuthState(ctx, entities.OAuthState{
		StateHash: stateHash, CodeVerifierEnc: verifierEnc,
		ReturnTo: sanitizeReturnTo(returnTo), EncryptedDEK: wrappedDEK, KEKVersion: kekVer,
		ExpiresAt: time.Now().UTC().Add(oauthStateTTL), CreatedAt: time.Now().UTC(),
	}); err != nil {
		return "", err
	}
	_ = ip
	_ = ua
	return u.provider.AuthCodeURL(stateRaw, verifier), nil
}

// CompleteGoogle consumes the state, verifies the Google identity, provisions the
// user when needed, and creates a session with our own token pair.
func (u AuthUsecase) CompleteGoogle(ctx context.Context, code, stateRaw, ip, ua string) (LoginResult, error) {
	stateHash := infracrypto.HashToken(stateRaw)
	state, err := u.sessions.ConsumeOAuthState(ctx, stateHash)
	if err != nil {
		return LoginResult{}, ErrInvalidState
	}
	dek, err := u.envelope.UnwrapDEK(state.EncryptedDEK, state.KEKVersion, "state:"+stateHash)
	if err != nil {
		return LoginResult{}, ErrInvalidState
	}
	verifier, err := u.envelope.DecryptField(dek, state.CodeVerifierEnc, "state:"+stateHash+":verifier")
	if err != nil {
		return LoginResult{}, ErrInvalidState
	}

	identity, err := u.provider.Exchange(ctx, code, verifier)
	if err != nil {
		return LoginResult{}, err
	}
	if !identity.EmailVerified || identity.Email == "" || identity.Sub == "" {
		return LoginResult{}, ErrEmailNotAllowed
	}
	if !u.emailDomainAllowed(identity.Email) {
		return LoginResult{}, ErrEmailNotAllowed
	}

	user, err := u.provisionUser(ctx, identity)
	if err != nil {
		return LoginResult{}, err
	}
	if user.Status == entities.UserStatusRejected {
		u.logEvent(ctx, nil, &user.ID, entities.AuthEventLoginRejected, ip, ua)
		return LoginResult{}, ErrUserRejected
	}
	if user.Status == entities.UserStatusSuspended {
		u.logEvent(ctx, nil, &user.ID, entities.AuthEventLoginSuspended, ip, ua)
		return LoginResult{}, ErrUserSuspended
	}

	now := time.Now().UTC()
	if err := u.users.UpdateLoginAt(ctx, user.ID, now); err != nil {
		return LoginResult{}, err
	}
	user.LastLoginAt = &now

	result, err := u.createSession(ctx, user, identity, ip, ua)
	if err != nil {
		return LoginResult{}, err
	}
	event := entities.AuthEventSSOLoginSuccess
	if user.Status == entities.UserStatusPending {
		event = entities.AuthEventSSOLoginPending
	}
	u.logEvent(ctx, nil, &user.ID, event, ip, ua)
	return result, nil
}

// Refresh rotates the token pair. A previous refresh token is accepted for a
// short grace window to avoid multi-tab logout races.
func (u AuthUsecase) Refresh(ctx context.Context, rawRefresh, ip, ua string) (LoginResult, error) {
	if rawRefresh == "" {
		return LoginResult{}, sharedentities.ErrUnauthorized
	}
	hash := infracrypto.HashToken(rawRefresh)
	now := time.Now().UTC()

	session, err := u.sessions.FindByRefreshHash(ctx, hash)
	usedPrevious := false
	if err != nil {
		session, err = u.sessions.FindByPreviousRefreshHash(ctx, hash)
		if err != nil {
			return LoginResult{}, sharedentities.ErrUnauthorized
		}
		usedPrevious = true
	}
	if session.RevokedAt != nil || now.After(session.RefreshExpiresAt) {
		return LoginResult{}, sharedentities.ErrUnauthorized
	}
	// A rotated refresh token is only accepted inside the short grace window.
	if usedPrevious && (session.PreviousUntil == nil || now.After(*session.PreviousUntil)) {
		return LoginResult{}, sharedentities.ErrUnauthorized
	}

	user, err := u.loadUser(ctx, session.UserID)
	if err != nil {
		return LoginResult{}, err
	}
	if user.Status == entities.UserStatusRejected {
		_ = u.sessions.Revoke(ctx, session.ID, "user_rejected")
		return LoginResult{}, ErrUserRejected
	}
	if user.Status == entities.UserStatusSuspended {
		_ = u.sessions.Revoke(ctx, session.ID, "user_suspended")
		return LoginResult{}, ErrUserSuspended
	}

	accessRaw, err := infracrypto.NewOpaqueToken("sat")
	if err != nil {
		return LoginResult{}, err
	}
	refreshRaw, err := infracrypto.NewOpaqueToken("srt")
	if err != nil {
		return LoginResult{}, err
	}

	previousHash := session.RefreshHash
	previousUntil := now.Add(refreshGrace)
	session.PreviousHash = &previousHash
	session.PreviousUntil = &previousUntil
	session.AccessHash = infracrypto.HashToken(accessRaw)
	session.RefreshHash = infracrypto.HashToken(refreshRaw)
	session.AccessExpiresAt = now.Add(u.cfg.AccessTTL)
	session.RefreshExpiresAt = now.Add(u.cfg.RefreshTTL)
	session.LastUsedAt = &now
	if err := u.sessions.Rotate(ctx, session); err != nil {
		return LoginResult{}, err
	}

	u.logEvent(ctx, &user.ID, &user.ID, entities.AuthEventTokenRefresh, ip, ua)
	return LoginResult{AccessToken: accessRaw, RefreshToken: refreshRaw, User: user, Status: user.Status}, nil
}

// Logout revokes the session identified by the refresh token.
func (u AuthUsecase) Logout(ctx context.Context, rawRefresh string) error {
	if rawRefresh == "" {
		return nil
	}
	hash := infracrypto.HashToken(rawRefresh)
	session, err := u.sessions.FindByRefreshHash(ctx, hash)
	if err != nil {
		if session, err = u.sessions.FindByPreviousRefreshHash(ctx, hash); err != nil {
			return nil
		}
	}
	return u.sessions.Revoke(ctx, session.ID, "logout")
}

// Me returns the current user with roles and permissions.
func (u AuthUsecase) Me(ctx context.Context, userID uuid.UUID) (entities.User, error) {
	return u.loadUser(ctx, userID)
}

// DevLogin creates/activates a user without Google SSO. It is refused in production.
func (u AuthUsecase) DevLogin(ctx context.Context, email, fullName string, roleIDs []uuid.UUID, ip, ua string) (LoginResult, error) {
	if !u.cfg.DevLoginEnabled || strings.EqualFold(u.cfg.AppEnv, "production") {
		return LoginResult{}, ErrDevLoginOff
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return LoginResult{}, sharedentities.ErrValidation
	}
	if fullName == "" {
		fullName = strings.Split(email, "@")[0]
	}

	subIndex := infracrypto.ComputeBlindIndex(u.blindKey, "dev:"+email)
	emailIndex := infracrypto.ComputeBlindIndex(u.blindKey, email)

	record, err := u.users.FindByEmail(ctx, emailIndex)
	if err != nil {
		if !errors.Is(err, sharedentities.ErrNotFound) {
			return LoginResult{}, err
		}
		record, err = u.createUser(ctx, subIndex, emailIndex, email, fullName, "")
		if err != nil {
			return LoginResult{}, err
		}
	}

	if len(roleIDs) == 0 {
		roleIDs, err = u.defaultDevRoleIDs(ctx)
		if err != nil {
			return LoginResult{}, err
		}
	}
	if len(roleIDs) > 0 {
		if err := u.users.ReplaceRoles(ctx, record.ID, roleIDs); err != nil {
			return LoginResult{}, err
		}
	}
	record.Status = entities.UserStatusActive
	now := time.Now().UTC()
	record.ApprovedAt = &now
	record.UpdatedAt = now
	if err := u.users.Update(ctx, record); err != nil {
		return LoginResult{}, err
	}

	user, err := u.loadUser(ctx, record.ID)
	if err != nil {
		return LoginResult{}, err
	}
	result, err := u.createSession(ctx, user, entities.GoogleIdentity{}, ip, ua)
	if err != nil {
		return LoginResult{}, err
	}
	u.logEvent(ctx, &user.ID, &user.ID, entities.AuthEventDevLogin, ip, ua)
	return result, nil
}

func (u AuthUsecase) provisionUser(ctx context.Context, identity entities.GoogleIdentity) (entities.User, error) {
	subIndex := infracrypto.ComputeBlindIndex(u.blindKey, identity.Sub)
	emailIndex := infracrypto.ComputeBlindIndex(u.blindKey, identity.Email)

	record, err := u.users.FindByGoogleSub(ctx, subIndex)
	if err == nil {
		return u.loadUser(ctx, record.ID)
	}
	if !errors.Is(err, sharedentities.ErrNotFound) {
		return entities.User{}, err
	}

	// Same verified email from a re-linked Google account: update the sub.
	if existing, eerr := u.users.FindByEmail(ctx, emailIndex); eerr == nil {
		existing.GoogleSubBlindIndex = subIndex
		existing.UpdatedAt = time.Now().UTC()
		if err := u.users.Update(ctx, existing); err != nil {
			return entities.User{}, err
		}
		return u.loadUser(ctx, existing.ID)
	} else if !errors.Is(eerr, sharedentities.ErrNotFound) {
		return entities.User{}, eerr
	}

	record, err = u.createUser(ctx, subIndex, emailIndex, identity.Email, identity.Name, identity.Picture)
	if err != nil {
		return entities.User{}, err
	}

	status := entities.UserStatusPending
	if u.isBootstrapOwner(identity.Email) {
		if owner, oerr := u.roles.FindOwner(ctx); oerr == nil {
			if err := u.users.ReplaceRoles(ctx, record.ID, []uuid.UUID{owner.ID}); err != nil {
				return entities.User{}, err
			}
			status = entities.UserStatusActive
		}
	}
	if status == entities.UserStatusActive {
		now := time.Now().UTC()
		record.Status = status
		record.ApprovedAt = &now
		record.UpdatedAt = now
		if err := u.users.Update(ctx, record); err != nil {
			return entities.User{}, err
		}
	}
	return u.loadUser(ctx, record.ID)
}

func (u AuthUsecase) createUser(ctx context.Context, subIndex, emailIndex, email, fullName, avatar string) (entities.UserRecord, error) {
	id, err := sharedentities.NewUUIDv7()
	if err != nil {
		return entities.UserRecord{}, err
	}
	now := time.Now().UTC()

	dek, err := u.envelope.GenerateDEK()
	if err != nil {
		return entities.UserRecord{}, err
	}
	emailEnc, err := u.envelope.EncryptField(dek, email, "user:"+id.String()+":email")
	if err != nil {
		return entities.UserRecord{}, err
	}
	nameEnc, err := u.envelope.EncryptField(dek, fullName, "user:"+id.String()+":full_name")
	if err != nil {
		return entities.UserRecord{}, err
	}
	avatarEnc, err := u.envelope.EncryptField(dek, avatar, "user:"+id.String()+":avatar")
	if err != nil {
		return entities.UserRecord{}, err
	}
	wrappedDEK, kekVer, err := u.envelope.WrapDEK(dek, "user:"+id.String())
	if err != nil {
		return entities.UserRecord{}, err
	}

	record := entities.UserRecord{
		ID: id, GoogleSubBlindIndex: subIndex, EmailBlindIndex: emailIndex,
		EmailEnc: emailEnc, FullNameEnc: nameEnc, AvatarURLEnc: avatarEnc,
		EncryptedDEK: wrappedDEK, KEKVersion: kekVer,
		Status: entities.UserStatusPending, CreatedAt: now, UpdatedAt: now,
	}
	if err := u.users.Create(ctx, record); err != nil {
		return entities.UserRecord{}, err
	}
	return record, nil
}

func (u AuthUsecase) createSession(ctx context.Context, user entities.User, identity entities.GoogleIdentity, ip, ua string) (LoginResult, error) {
	sessionID, err := sharedentities.NewUUIDv7()
	if err != nil {
		return LoginResult{}, err
	}
	now := time.Now().UTC()

	accessRaw, err := infracrypto.NewOpaqueToken("sat")
	if err != nil {
		return LoginResult{}, err
	}
	refreshRaw, err := infracrypto.NewOpaqueToken("srt")
	if err != nil {
		return LoginResult{}, err
	}

	dek, err := u.envelope.GenerateDEK()
	if err != nil {
		return LoginResult{}, err
	}
	googleAccessEnc, err := u.envelope.EncryptField(dek, identity.AccessToken, "session:"+sessionID.String()+":google_access")
	if err != nil {
		return LoginResult{}, err
	}
	googleRefreshEnc, err := u.envelope.EncryptField(dek, identity.RefreshToken, "session:"+sessionID.String()+":google_refresh")
	if err != nil {
		return LoginResult{}, err
	}
	googleIDEnc, err := u.envelope.EncryptField(dek, identity.IDToken, "session:"+sessionID.String()+":google_id")
	if err != nil {
		return LoginResult{}, err
	}
	wrappedDEK, kekVer, err := u.envelope.WrapDEK(dek, "session:"+sessionID.String())
	if err != nil {
		return LoginResult{}, err
	}

	var googleExpiry *time.Time
	if !identity.TokenExpiry.IsZero() {
		googleExpiry = &identity.TokenExpiry
	}

	session := entities.Session{
		ID: sessionID, UserID: user.ID,
		AccessHash: infracrypto.HashToken(accessRaw), RefreshHash: infracrypto.HashToken(refreshRaw),
		AccessExpiresAt: now.Add(u.cfg.AccessTTL), RefreshExpiresAt: now.Add(u.cfg.RefreshTTL),
		GoogleAccessTokenEnc: googleAccessEnc, GoogleRefreshTokenEnc: googleRefreshEnc,
		GoogleIDTokenEnc: googleIDEnc, GoogleTokenExpiresAt: googleExpiry,
		EncryptedDEK: wrappedDEK, KEKVersion: kekVer,
		IPAddress: ip, UserAgent: ua, CreatedAt: now,
	}
	if err := u.sessions.Create(ctx, session); err != nil {
		return LoginResult{}, err
	}
	return LoginResult{AccessToken: accessRaw, RefreshToken: refreshRaw, User: user, Status: user.Status}, nil
}

func (u AuthUsecase) loadUser(ctx context.Context, id uuid.UUID) (entities.User, error) {
	record, err := u.users.FindByID(ctx, id)
	if err != nil {
		return entities.User{}, err
	}
	dek, err := u.envelope.UnwrapDEK(record.EncryptedDEK, record.KEKVersion, "user:"+record.ID.String())
	if err != nil {
		return entities.User{}, err
	}
	email, err := u.envelope.DecryptField(dek, record.EmailEnc, "user:"+record.ID.String()+":email")
	if err != nil {
		return entities.User{}, err
	}
	fullName, err := u.envelope.DecryptField(dek, record.FullNameEnc, "user:"+record.ID.String()+":full_name")
	if err != nil {
		return entities.User{}, err
	}
	avatar, err := u.envelope.DecryptField(dek, record.AvatarURLEnc, "user:"+record.ID.String()+":avatar")
	if err != nil {
		return entities.User{}, err
	}
	roles, err := u.users.FindRoles(ctx, record.ID)
	if err != nil {
		return entities.User{}, err
	}
	isOwner := false
	for _, r := range roles {
		if r.IsOwner {
			isOwner = true
			break
		}
	}
	perms := make([]string, 0)
	if !isOwner {
		perms, err = u.users.FindPermissionCodes(ctx, record.ID)
		if err != nil {
			return entities.User{}, err
		}
	}
	return entities.User{
		ID: record.ID, Email: email, FullName: fullName, AvatarURL: avatar,
		Status: record.Status, IsOwner: isOwner, Roles: roles, Permissions: perms,
		ApprovedBy: record.ApprovedBy, ApprovedAt: record.ApprovedAt,
		RejectionReason: record.RejectionReason, LastLoginAt: record.LastLoginAt,
		CreatedAt: record.CreatedAt, UpdatedAt: record.UpdatedAt,
	}, nil
}

func (u AuthUsecase) defaultDevRoleIDs(ctx context.Context) ([]uuid.UUID, error) {
	// The very first dev login bootstraps the owner; later logins get only the
	// configured default roles so they stay non-owner by default.
	owners, err := u.users.CountOwners(ctx)
	if err != nil {
		return nil, err
	}
	if owners == 0 {
		owner, err := u.roles.FindOwner(ctx)
		if err != nil {
			return nil, nil
		}
		return []uuid.UUID{owner.ID}, nil
	}
	ids := make([]uuid.UUID, 0, len(u.cfg.DevDefaultRoleSlugs))
	for _, slug := range u.cfg.DevDefaultRoleSlugs {
		role, err := u.roles.FindBySlug(ctx, slug)
		if err != nil {
			return nil, err
		}
		ids = append(ids, role.ID)
	}
	return ids, nil
}

func (u AuthUsecase) isBootstrapOwner(email string) bool {
	email = strings.ToLower(strings.TrimSpace(email))
	for _, allowed := range u.cfg.BootstrapOwnerEmails {
		if strings.EqualFold(strings.TrimSpace(allowed), email) {
			return true
		}
	}
	return false
}

func (u AuthUsecase) emailDomainAllowed(email string) bool {
	if len(u.cfg.AllowedDomains) == 0 {
		return true
	}
	parts := strings.SplitN(email, "@", 2)
	if len(parts) != 2 {
		return false
	}
	domain := strings.ToLower(parts[1])
	for _, allowed := range u.cfg.AllowedDomains {
		if strings.EqualFold(strings.TrimSpace(allowed), domain) {
			return true
		}
	}
	return false
}

func (u AuthUsecase) logEvent(ctx context.Context, actor, subject *uuid.UUID, event, ip, ua string) {
	id, err := sharedentities.NewUUIDv7()
	if err != nil {
		return
	}
	_ = u.events.Create(ctx, entities.AuthEvent{
		ID: id, ActorUserID: actor, SubjectUserID: subject, Event: event,
		IPAddress: ip, UserAgent: ua, CreatedAt: time.Now().UTC(),
	})
}

func sanitizeReturnTo(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") {
		return ""
	}
	return raw
}

func randomURLSafe(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate random token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func randomURLSafeMust(n int) string {
	v, _ := randomURLSafe(n)
	return v
}
