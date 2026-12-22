package security_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/config"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/database"
	infrahttp "github.com/hikuga/sewerp/backend/internal/infrastructure/http"
	authmw "github.com/hikuga/sewerp/backend/internal/infrastructure/http/middleware"
	custctl "github.com/hikuga/sewerp/backend/internal/modules/customers/controller"
	custmodel "github.com/hikuga/sewerp/backend/internal/modules/customers/model"
	custrepo "github.com/hikuga/sewerp/backend/internal/modules/customers/repositories"
	custuc "github.com/hikuga/sewerp/backend/internal/modules/customers/usecases"
	iamctl "github.com/hikuga/sewerp/backend/internal/modules/iam/controller"
	"github.com/hikuga/sewerp/backend/internal/modules/iam/entities"
	iammodel "github.com/hikuga/sewerp/backend/internal/modules/iam/model"
	iamrepo "github.com/hikuga/sewerp/backend/internal/modules/iam/repositories"
	iamuc "github.com/hikuga/sewerp/backend/internal/modules/iam/usecases"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
	"github.com/hikuga/sewerp/backend/tests/testdb"
)

// fakeGoogle is a deterministic stand-in for the Google OIDC integration so the
// SSO flow can be exercised without network access.
type fakeGoogle struct {
	identity entities.GoogleIdentity
	err      error
}

func (f fakeGoogle) AuthCodeURL(state, codeVerifier string) string {
	return "https://accounts.google.com/o/oauth2/v2/auth?state=" + state + "&code_verifier=" + codeVerifier
}

func (f fakeGoogle) Exchange(ctx context.Context, code, codeVerifier string) (entities.GoogleIdentity, error) {
	if f.err != nil {
		return entities.GoogleIdentity{}, f.err
	}
	return f.identity, nil
}

type iamFixture struct {
	app        *fiber.App
	db         *bun.DB
	cfg        config.Config
	envelope   crypto.EnvelopeCrypto
	authorizer *authmw.Authorizer
	cleanup    func()
}

type iamOptions struct {
	identity       entities.GoogleIdentity
	devLogin       bool
	bootstrapOwner string
}

func setupIAMApp(t *testing.T, opts iamOptions) iamFixture {
	t.Helper()
	require.NoError(t, testdb.Configure("security"))
	if os.Getenv("APP_KEK_V1") == "" {
		_ = os.Setenv("APP_KEK_V1", "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	}
	if os.Getenv("APP_ACTIVE_KEK_VERSION") == "" {
		_ = os.Setenv("APP_ACTIVE_KEK_VERSION", "1")
	}
	if os.Getenv("APP_BLIND_INDEX_SECRET") == "" {
		_ = os.Setenv("APP_BLIND_INDEX_SECRET", "ZmVkY2JhOTg3NjU0MzIxMGZlZGNiYTk4NzY1NDMyMTA=")
	}

	setEnv := func(key, value string) {
		_ = os.Setenv(key, value)
		t.Cleanup(func() { _ = os.Setenv(key, "") })
	}
	setEnv("IAM_DEV_LOGIN_ENABLED", boolString(opts.devLogin))
	setEnv("IAM_BOOTSTRAP_OWNER_EMAILS", opts.bootstrapOwner)
	setEnv("GOOGLE_ALLOWED_DOMAINS", "")
	setEnv("IAM_DEV_DEFAULT_ROLE_SLUGS", "")

	cfg, err := config.Load()
	require.NoError(t, err)
	db, err := database.NewBunDB(cfg.DatabaseURL, cfg.DBPool())
	require.NoError(t, err)
	require.NoError(t, database.MigrateUp(context.Background(), db))
	t.Cleanup(func() { _ = db.Close() })
	resetIAMData(t, db)

	envelope, err := crypto.NewEnvelopeCrypto(cfg.KEKs, cfg.ActiveKEKVer)
	require.NoError(t, err)

	userRepo := iamrepo.NewUserRepository(db)
	roleRepo := iamrepo.NewRoleRepository(db)
	menuRepo := iamrepo.NewMenuRepository(db)
	sessionRepo := iamrepo.NewSessionRepository(db)
	eventRepo := iamrepo.NewAuthEventRepository(db)
	policyRepo := iamrepo.NewEndpointPolicyRepository(db)

	authUC := mustAuth(t, userRepo, sessionRepo, eventRepo, roleRepo, envelope, cfg, opts)
	menuUC := iamuc.NewMenuUsecase(menuRepo, roleRepo, authUC)
	connector := iammodel.NewConnector()
	validator := sharedmodel.NewStrictValidator()

	authCtl := iamctl.NewAuthController(authUC, menuUC, connector, validator, cfg)
	userCtl := iamctl.NewUserController(iamuc.NewUserUsecase(userRepo, roleRepo, eventRepo, authUC), connector, validator)
	roleCtl := iamctl.NewRoleController(iamuc.NewRoleUsecase(roleRepo), connector, validator)
	menuCtl := iamctl.NewMenuController(menuUC, connector, validator)
	authorizer := authmw.NewAuthorizer(policyRepo, sessionRepo, userRepo, cfg)

	app := infrahttp.NewFiberApp(cfg)
	app.Use("/api/v1", authorizer.Handler())
	infrahttp.RegisterIAMRoutes(app, authCtl)
	infrahttp.RegisterIAMAdminRoutes(app, userCtl, roleCtl, menuCtl)

	custRepo := custrepo.NewCustomerRepository(db)
	idempRepo := custrepo.NewIdempotencyRepository(db)
	custCtl := custctl.NewCustomerController(custuc.NewCustomerUsecase(custRepo, envelope, cfg.BlindIndexKey), custmodel.NewCustomerModelConnector(), validator)
	infrahttp.RegisterCustomerRoutes(app, custCtl, idempRepo)

	return iamFixture{app: app, db: db, cfg: cfg, envelope: envelope, authorizer: authorizer, cleanup: func() { _ = db.Close() }}
}

func mustAuth(
	t *testing.T,
	userRepo iamrepo.UserRepository,
	sessionRepo iamrepo.SessionRepository,
	eventRepo iamrepo.AuthEventRepository,
	roleRepo iamrepo.RoleRepository,
	envelope crypto.EnvelopeCrypto,
	cfg config.Config,
	opts iamOptions,
) iamuc.AuthUsecase {
	t.Helper()
	return iamuc.NewAuthUsecase(userRepo, sessionRepo, eventRepo, roleRepo, envelope, cfg.BlindIndexKey,
		fakeGoogle{identity: opts.identity},
		iamuc.AuthConfig{
			AccessTTL:            cfg.IAMAccessTokenTTL,
			RefreshTTL:           cfg.IAMRefreshTokenTTL,
			BootstrapOwnerEmails: cfg.IAMBootstrapOwnerEmails,
			AllowedDomains:       cfg.GoogleAllowedDomains,
			DevLoginEnabled:      cfg.IAMDevLoginEnabled,
			DevDefaultRoleSlugs:  cfg.IAMDevDefaultRoleSlugs,
			AppEnv:               cfg.AppEnv,
		})
}

func boolString(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func doIAM(t *testing.T, app *fiber.App, method, target string, body []byte, headers map[string]string, cookies []*http.Cookie) (*http.Response, []byte) {
	t.Helper()
	var reader io.Reader
	if len(body) > 0 {
		reader = strings.NewReader(string(body))
	}
	req := httptest.NewRequest(method, target, reader)
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	for _, ck := range cookies {
		req.AddCookie(ck)
	}
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	b, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	_ = resp.Body.Close()
	return resp, b
}

// devLogin authenticates through the opt-in dev endpoint. Without explicit role
// ids the first user becomes owner (there is no owner guard in dev mode).
func devLogin(t *testing.T, f iamFixture, email string, roleIDs []string) (string, []*http.Cookie, iammodel.UserResponse) {
	t.Helper()
	body := map[string]any{"email": email}
	if len(roleIDs) > 0 {
		body["role_ids"] = roleIDs
	}
	raw, _ := json.Marshal(body)
	resp, out := doIAM(t, f.app, http.MethodPost, "/api/v1/iam/dev/login", raw, nil, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(out))
	var env struct {
		Data iammodel.AuthResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(out, &env))
	require.NotEmpty(t, env.Data.Tokens.AccessToken)
	return env.Data.Tokens.AccessToken, resp.Cookies(), env.Data.User
}

func bearer(token string) map[string]string {
	return map[string]string{"Authorization": "Bearer " + token}
}

func rolesOf(t *testing.T, f iamFixture, token string) []iammodel.RoleResponse {
	t.Helper()
	resp, raw := doIAM(t, f.app, http.MethodGet, "/api/v1/iam/roles", nil, bearer(token), nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))
	var out struct {
		Data []iammodel.RoleResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(raw, &out))
	return out.Data
}

func roleIDBySlug(t *testing.T, f iamFixture, ownerToken, slug string) string {
	t.Helper()
	for _, r := range rolesOf(t, f, ownerToken) {
		if r.Slug == slug {
			return r.ID
		}
	}
	t.Fatalf("role %q not seeded", slug)
	return ""
}

func TestIAMFailClosedOnUnpolicydRoute(t *testing.T) {
	f := setupIAMApp(t, iamOptions{})

	resp, raw := doIAM(t, f.app, http.MethodGet, "/api/v1/iam/does-not-exist", nil, nil, nil)
	require.Equal(t, http.StatusForbidden, resp.StatusCode, string(raw))
	require.Contains(t, string(raw), "ROUTE_NOT_ALLOWED")
}

func TestIAMProtectedRouteRequiresValidToken(t *testing.T) {
	f := setupIAMApp(t, iamOptions{})

	resp, raw := doIAM(t, f.app, http.MethodGet, "/api/v1/crm/customers", nil, nil, nil)
	require.Equal(t, http.StatusUnauthorized, resp.StatusCode, string(raw))

	resp, raw = doIAM(t, f.app, http.MethodGet, "/api/v1/crm/customers", nil, bearer("sat_garbage"), nil)
	require.Equal(t, http.StatusUnauthorized, resp.StatusCode, string(raw))

	resp, raw = doIAM(t, f.app, http.MethodGet, "/api/v1/iam/me", nil, nil, nil)
	require.Equal(t, http.StatusUnauthorized, resp.StatusCode, string(raw))
}

func TestIAMDevLoginDisabledReturnsNotFound(t *testing.T) {
	f := setupIAMApp(t, iamOptions{devLogin: false})

	body, _ := json.Marshal(map[string]any{"email": "siapa@example.test"})
	resp, raw := doIAM(t, f.app, http.MethodPost, "/api/v1/iam/dev/login", body, nil, nil)
	require.Equal(t, http.StatusNotFound, resp.StatusCode, string(raw))
}

func TestIAMOwnerWildcardSeesEverything(t *testing.T) {
	f := setupIAMApp(t, iamOptions{devLogin: true})

	ownerToken, _, owner := devLogin(t, f, "owner-tes@example.test", nil)
	require.True(t, owner.IsOwner)

	resp, raw := doIAM(t, f.app, http.MethodGet, "/api/v1/iam/users", nil, bearer(ownerToken), nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))

	resp, raw = doIAM(t, f.app, http.MethodGet, "/api/v1/crm/customers", nil, bearer(ownerToken), nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))

	resp, raw = doIAM(t, f.app, http.MethodGet, "/api/v1/iam/navigation", nil, bearer(ownerToken), nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))
	var nav struct {
		Data iammodel.NavigationResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(raw, &nav))
	require.NotEmpty(t, nav.Data.Sections)
	require.True(t, hasSection(nav.Data.Sections, "admin"), "owner must see the admin section")

	resp, raw = doIAM(t, f.app, http.MethodGet, "/api/v1/iam/me", nil, bearer(ownerToken), nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))
	require.Contains(t, string(raw), `"is_owner":true`)
}

func TestIAMNonOwnerIsDeniedAdminEndpoints(t *testing.T) {
	f := setupIAMApp(t, iamOptions{devLogin: true})

	ownerToken, _, _ := devLogin(t, f, "owner-guard@example.test", nil)
	staffRole := roleIDBySlug(t, f, ownerToken, "production_staff")

	staffToken, _, staff := devLogin(t, f, "staff-guard@example.test", []string{staffRole})
	require.False(t, staff.IsOwner)

	resp, raw := doIAM(t, f.app, http.MethodGet, "/api/v1/iam/users", nil, bearer(staffToken), nil)
	require.Equal(t, http.StatusForbidden, resp.StatusCode, string(raw))

	payload, _ := json.Marshal(map[string]any{"slug": "kasir", "name": "Kasir"})
	resp, raw = doIAM(t, f.app, http.MethodPost, "/api/v1/iam/roles", payload, bearer(staffToken), nil)
	require.Equal(t, http.StatusForbidden, resp.StatusCode, string(raw))

	// Staff navigation excludes admin and finance sections but keeps orders.
	resp, raw = doIAM(t, f.app, http.MethodGet, "/api/v1/iam/navigation", nil, bearer(staffToken), nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))
	var nav struct {
		Data iammodel.NavigationResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(raw, &nav))
	for _, s := range nav.Data.Sections {
		require.NotEqual(t, "admin", s.ID)
		require.NotEqual(t, "finance", s.ID)
	}
}

func TestIAMRefreshRotationAndRevoke(t *testing.T) {
	f := setupIAMApp(t, iamOptions{devLogin: true})

	access, cookies, _ := devLogin(t, f, "refresh-tes@example.test", nil)
	require.NotEmpty(t, cookies)

	resp, raw := doIAM(t, f.app, http.MethodPost, "/api/v1/iam/refresh", nil, nil, cookies)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))
	var refreshed struct {
		Data iammodel.RefreshResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(raw, &refreshed))
	require.NotEmpty(t, refreshed.Data.Tokens.AccessToken)
	newCookies := resp.Cookies()
	require.NotEmpty(t, newCookies)

	// The previous refresh token stays valid inside the short grace window so a
	// second browser tab is not logged out by the first one's rotation.
	resp, _ = doIAM(t, f.app, http.MethodPost, "/api/v1/iam/refresh", nil, nil, cookies)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	// Logout revokes the session; the refresh cookie stops working afterwards.
	resp, _ = doIAM(t, f.app, http.MethodPost, "/api/v1/iam/logout", nil, nil, newCookies)
	require.Equal(t, http.StatusNoContent, resp.StatusCode)

	resp, raw = doIAM(t, f.app, http.MethodPost, "/api/v1/iam/refresh", nil, nil, newCookies)
	require.Equal(t, http.StatusUnauthorized, resp.StatusCode, string(raw))

	// The access token of the revoked session is rejected too.
	resp, raw = doIAM(t, f.app, http.MethodGet, "/api/v1/iam/me", nil, bearer(access), nil)
	require.Equal(t, http.StatusUnauthorized, resp.StatusCode, string(raw))
}

func TestIAMAccessTokenExpiryIsHonoured(t *testing.T) {
	f := setupIAMApp(t, iamOptions{devLogin: true})

	access, _, _ := devLogin(t, f, "expiry-tes@example.test", nil)

	_, err := f.db.NewUpdate().Table("iam.sessions").
		Set("access_expires_at = ?", time.Now().UTC().Add(-time.Minute)).
		Where("access_token_hash = ?", crypto.HashToken(access)).
		Exec(context.Background())
	require.NoError(t, err)

	resp, raw := doIAM(t, f.app, http.MethodGet, "/api/v1/iam/me", nil, bearer(access), nil)
	require.Equal(t, http.StatusUnauthorized, resp.StatusCode, string(raw))
}

func TestIAMUserPIIIsEncryptedAtRest(t *testing.T) {
	f := setupIAMApp(t, iamOptions{devLogin: true})

	const secretEmail = "rahasia-sso@example.test"
	devLogin(t, f, secretEmail, nil)

	var rows []struct {
		EmailEnc    string `bun:"email_enc"`
		FullNameEnc string `bun:"full_name_enc"`
		Blind       string `bun:"email_blind_index"`
	}
	err := f.db.NewSelect().Table("iam.users").
		Column("email_enc", "full_name_enc", "email_blind_index").
		Where("email_enc <> ''").
		Scan(context.Background(), &rows)
	require.NoError(t, err)
	require.NotEmpty(t, rows)

	for _, row := range rows {
		require.NotContains(t, row.EmailEnc, "rahasia-sso", "email must never be stored in plaintext")
		require.NotEmpty(t, row.Blind, "blind index must exist for lookup without decryption")
		require.NotEqual(t, crypto.HashToken(secretEmail), row.Blind, "blind index must be HMAC, not a bare hash")
	}
}

func TestIAMSessionsStoreOnlyTokenHashes(t *testing.T) {
	f := setupIAMApp(t, iamOptions{devLogin: true})

	access, cookies, _ := devLogin(t, f, "hash-tes@example.test", nil)
	refresh := cookieValue(cookies, f.cfg.IAMRefreshCookieName)
	require.NotEmpty(t, refresh)

	var raw int
	err := f.db.NewSelect().Table("iam.sessions").ColumnExpr("count(*)").
		Where("access_token_hash = ? OR refresh_token_hash = ?", access, refresh).
		Scan(context.Background(), &raw)
	require.NoError(t, err)
	require.Equal(t, 0, raw, "raw tokens must never be persisted")

	var hashed int
	err = f.db.NewSelect().Table("iam.sessions").ColumnExpr("count(*)").
		Where("access_token_hash = ? AND refresh_token_hash = ?", crypto.HashToken(access), crypto.HashToken(refresh)).
		Scan(context.Background(), &hashed)
	require.NoError(t, err)
	require.Equal(t, 1, hashed)
}

func TestIAMSSOFailurePaths(t *testing.T) {
	unverified := entities.GoogleIdentity{
		Sub: "sub-unverified", Email: "belum-verify@example.test", EmailVerified: false, Name: "Belum Verify",
	}
	f := setupIAMApp(t, iamOptions{identity: unverified})

	state := startGoogle(t, f)
	resp, raw := doIAM(t, f.app, http.MethodGet, "/api/v1/iam/auth/google/callback?code=fake&state="+state, nil, nil, nil)
	require.Equal(t, http.StatusFound, resp.StatusCode, string(raw))
	require.Contains(t, resp.Header.Get("Location"), "error=email_not_allowed")

	// Unknown or already-consumed state is rejected.
	resp, raw = doIAM(t, f.app, http.MethodGet, "/api/v1/iam/auth/google/callback?code=fake&state=st_bogus", nil, nil, nil)
	require.Equal(t, http.StatusFound, resp.StatusCode, string(raw))
	require.Contains(t, resp.Header.Get("Location"), "error=")
}

func TestIAMSSOProvisionsPendingUserAndOwnerApproval(t *testing.T) {
	identity := entities.GoogleIdentity{
		Sub: "sub-pending", Email: "pending-sso@example.test", EmailVerified: true, Name: "Pending Sso",
	}
	f := setupIAMApp(t, iamOptions{identity: identity, devLogin: true})

	state := startGoogle(t, f)
	resp, raw := doIAM(t, f.app, http.MethodGet, "/api/v1/iam/auth/google/callback?code=fake&state="+state, nil, nil, nil)
	require.Equal(t, http.StatusFound, resp.StatusCode, string(raw))
	require.Contains(t, resp.Header.Get("Location"), "/auth/callback")
	cookies := resp.Cookies()
	require.NotEmpty(t, cookies)

	resp, raw = doIAM(t, f.app, http.MethodPost, "/api/v1/iam/refresh", nil, nil, cookies)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))
	var refreshed struct {
		Data iammodel.RefreshResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(raw, &refreshed))
	require.Equal(t, "pending", refreshed.Data.User.Status)
	require.Empty(t, refreshed.Data.User.Permissions)
	access := refreshed.Data.Tokens.AccessToken

	// Pending user may read their own profile and navigation, but nothing else.
	resp, raw = doIAM(t, f.app, http.MethodGet, "/api/v1/iam/me", nil, bearer(access), nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))

	resp, raw = doIAM(t, f.app, http.MethodGet, "/api/v1/iam/navigation", nil, bearer(access), nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))
	var nav struct {
		Data iammodel.NavigationResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(raw, &nav))
	require.Empty(t, nav.Data.Sections, "pending user must get an empty navigation, never a fallback menu")

	resp, raw = doIAM(t, f.app, http.MethodGet, "/api/v1/crm/customers", nil, bearer(access), nil)
	require.Equal(t, http.StatusForbidden, resp.StatusCode, string(raw))

	// Owner approves with production_staff; access is scoped, not blanket.
	ownerToken, _, _ := devLogin(t, f, "owner-approve@example.test", nil)
	var pendingList struct {
		Data []iammodel.UserResponse `json:"data"`
	}
	resp, raw = doIAM(t, f.app, http.MethodGet, "/api/v1/iam/users?status=pending", nil, bearer(ownerToken), nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))
	require.NoError(t, json.Unmarshal(raw, &pendingList))
	targetID := ""
	for _, u := range pendingList.Data {
		if u.ID == refreshed.Data.User.ID {
			targetID = u.ID
		}
	}
	require.NotEmpty(t, targetID, "pending user must appear in the owner approval queue")

	staffRole := roleIDBySlug(t, f, ownerToken, "production_staff")
	approveBody, _ := json.Marshal(map[string]any{"role_ids": []string{staffRole}})
	resp, raw = doIAM(t, f.app, http.MethodPost, "/api/v1/iam/users/"+targetID+"/approve", approveBody, bearer(ownerToken), nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))

	resp, raw = doIAM(t, f.app, http.MethodGet, "/api/v1/iam/navigation", nil, bearer(access), nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))
	var staffNav struct {
		Data iammodel.NavigationResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(raw, &staffNav))
	require.NotEmpty(t, staffNav.Data.Sections)
	require.False(t, hasSection(staffNav.Data.Sections, "admin"))

	resp, raw = doIAM(t, f.app, http.MethodGet, "/api/v1/iam/users", nil, bearer(access), nil)
	require.Equal(t, http.StatusForbidden, resp.StatusCode, string(raw))
}

func TestIAMBootstrapOwnerEmailBecomesOwner(t *testing.T) {
	identity := entities.GoogleIdentity{
		Sub: "sub-bootstrap", Email: "bos@example.test", EmailVerified: true, Name: "Bos Toko",
	}
	f := setupIAMApp(t, iamOptions{identity: identity, bootstrapOwner: "bos@example.test"})

	state := startGoogle(t, f)
	resp, raw := doIAM(t, f.app, http.MethodGet, "/api/v1/iam/auth/google/callback?code=fake&state="+state, nil, nil, nil)
	require.Equal(t, http.StatusFound, resp.StatusCode, string(raw))
	cookies := resp.Cookies()
	require.NotEmpty(t, cookies)

	resp, raw = doIAM(t, f.app, http.MethodPost, "/api/v1/iam/refresh", nil, nil, cookies)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))
	var refreshed struct {
		Data iammodel.RefreshResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(raw, &refreshed))
	require.True(t, refreshed.Data.User.IsOwner, "allowlisted email must become owner without approval")
	require.Equal(t, "active", refreshed.Data.User.Status)
}

func TestIAMRejectedAndSuspendedUsersCannotRefresh(t *testing.T) {
	identity := entities.GoogleIdentity{
		Sub: "sub-reject", Email: "buang@example.test", EmailVerified: true, Name: "Buang",
	}
	f := setupIAMApp(t, iamOptions{identity: identity, devLogin: true})

	state := startGoogle(t, f)
	resp, raw := doIAM(t, f.app, http.MethodGet, "/api/v1/iam/auth/google/callback?code=fake&state="+state, nil, nil, nil)
	require.Equal(t, http.StatusFound, resp.StatusCode, string(raw))
	cookies := resp.Cookies()

	resp, raw = doIAM(t, f.app, http.MethodPost, "/api/v1/iam/refresh", nil, nil, cookies)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))
	var refreshed struct {
		Data iammodel.RefreshResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(raw, &refreshed))
	userID := refreshed.Data.User.ID

	ownerToken, _, _ := devLogin(t, f, "owner-reject@example.test", nil)
	rejectBody, _ := json.Marshal(map[string]any{"reason": "bukan staf kami"})
	resp, raw = doIAM(t, f.app, http.MethodPost, "/api/v1/iam/users/"+userID+"/reject", rejectBody, bearer(ownerToken), nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))

	// The rejected session is terminated on the next refresh attempt.
	resp, raw = doIAM(t, f.app, http.MethodPost, "/api/v1/iam/refresh", nil, nil, cookies)
	require.Equal(t, http.StatusForbidden, resp.StatusCode, string(raw))
	require.Contains(t, string(raw), "USER_REJECTED")
}

func TestIAMRoleSystemAndOwnerCannotBeDeleted(t *testing.T) {
	f := setupIAMApp(t, iamOptions{devLogin: true})
	ownerToken, _, _ := devLogin(t, f, "owner-delrole@example.test", nil)

	ownerID := ""
	for _, r := range rolesOf(t, f, ownerToken) {
		if r.IsOwner {
			ownerID = r.ID
		}
	}
	require.NotEmpty(t, ownerID)

	resp, raw := doIAM(t, f.app, http.MethodDelete, "/api/v1/iam/roles/"+ownerID, nil, bearer(ownerToken), nil)
	require.Equal(t, http.StatusConflict, resp.StatusCode, string(raw))

	// A non-system role can be created and deleted by the owner.
	payload, _ := json.Marshal(map[string]any{"slug": "kasir", "name": "Kasir", "description": "Kasir toko"})
	resp, raw = doIAM(t, f.app, http.MethodPost, "/api/v1/iam/roles", payload, bearer(ownerToken), nil)
	require.Equal(t, http.StatusCreated, resp.StatusCode, string(raw))
	var created struct {
		Data iammodel.RoleResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(raw, &created))
	require.False(t, created.Data.IsSystem)

	resp, raw = doIAM(t, f.app, http.MethodDelete, "/api/v1/iam/roles/"+created.Data.ID, nil, bearer(ownerToken), nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))
}

func TestIAMMenuManagement(t *testing.T) {
	f := setupIAMApp(t, iamOptions{devLogin: true})
	ownerToken, _, _ := devLogin(t, f, "owner-menu@example.test", nil)

	resp, raw := doIAM(t, f.app, http.MethodGet, "/api/v1/iam/menu-sections", nil, bearer(ownerToken), nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))
	var sections struct {
		Data []iammodel.MenuSectionResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(raw, &sections))
	require.NotEmpty(t, sections.Data)

	resp, raw = doIAM(t, f.app, http.MethodGet, "/api/v1/iam/menus", nil, bearer(ownerToken), nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))
	var menus struct {
		Data []iammodel.MenuResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(raw, &menus))
	require.NotEmpty(t, menus.Data)

	// Creating a menu requires a real permission id from the catalog.
	resp, raw = doIAM(t, f.app, http.MethodGet, "/api/v1/iam/permissions", nil, bearer(ownerToken), nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))
	var perms struct {
		Data []iammodel.PermissionResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(raw, &perms))
	require.NotEmpty(t, perms.Data)

	menuBody, _ := json.Marshal(map[string]any{
		"section_id": sections.Data[0].ID, "key": "menu-baru", "label": "Menu Baru",
		"href": "/menu-baru", "icon": "circle", "sort_order": 9, "is_active": true,
	})
	resp, raw = doIAM(t, f.app, http.MethodPost, "/api/v1/iam/menus", menuBody, bearer(ownerToken), nil)
	require.Equal(t, http.StatusCreated, resp.StatusCode, string(raw))
	var newMenu struct {
		Data iammodel.MenuResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(raw, &newMenu))

	actionBody, _ := json.Marshal(map[string]any{
		"key": "create", "label": "Tambah", "sort_order": 0, "permission_id": perms.Data[0].ID,
	})
	resp, raw = doIAM(t, f.app, http.MethodPost, "/api/v1/iam/menus/"+newMenu.Data.ID+"/actions", actionBody, bearer(ownerToken), nil)
	require.Equal(t, http.StatusCreated, resp.StatusCode, string(raw))

	resp, raw = doIAM(t, f.app, http.MethodGet, "/api/v1/iam/menus/"+newMenu.Data.ID+"/actions", nil, bearer(ownerToken), nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))
	require.Contains(t, string(raw), `"key":"create"`)

	resp, raw = doIAM(t, f.app, http.MethodDelete, "/api/v1/iam/menus/"+newMenu.Data.ID, nil, bearer(ownerToken), nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))
}

func TestIAMValidationRejectsMalformedInput(t *testing.T) {
	f := setupIAMApp(t, iamOptions{devLogin: true})
	ownerToken, _, _ := devLogin(t, f, "owner-validasi@example.test", nil)

	// Unknown query parameter is rejected by the strict validator.
	resp, raw := doIAM(t, f.app, http.MethodGet, "/api/v1/iam/users?status=pending&hack=1", nil, bearer(ownerToken), nil)
	require.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode, string(raw))

	// Non-UUID path parameter.
	resp, raw = doIAM(t, f.app, http.MethodPost, "/api/v1/iam/users/bukan-uuid/approve", []byte(`{"role_ids":["x"]}`), bearer(ownerToken), nil)
	require.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode, string(raw))

	// Empty role_ids on approve.
	resp, raw = doIAM(t, f.app, http.MethodPost, "/api/v1/iam/users/00000000-0000-7000-8000-000000000001/approve", []byte(`{"role_ids":[]}`), bearer(ownerToken), nil)
	require.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode, string(raw))

	// Dev login requires a valid email.
	body, _ := json.Marshal(map[string]any{"email": "bukan-email"})
	resp, raw = doIAM(t, f.app, http.MethodPost, "/api/v1/iam/dev/login", body, nil, nil)
	require.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode, string(raw))
}

// helpers -------------------------------------------------------------------

// iamSeedRoleIDs are the deterministic ids inserted by the IAM seed migration.
var iamSeedRoleIDs = []string{
	"00000000-0000-7000-8000-000000000001",
	"00000000-0000-7000-8000-000000000002",
	"00000000-0000-7000-8000-000000000003",
	"00000000-0000-7000-8000-000000000004",
}

var iamSeedSectionIDs = []string{
	"10000000-0000-7000-8000-000000000001",
	"10000000-0000-7000-8000-000000000002",
	"10000000-0000-7000-8000-000000000003",
	"10000000-0000-7000-8000-000000000004",
	"10000000-0000-7000-8000-000000000005",
}

var iamSeedMenuIDs = []string{
	"20000000-0000-7000-8000-000000000001", "20000000-0000-7000-8000-000000000002",
	"20000000-0000-7000-8000-000000000003", "20000000-0000-7000-8000-000000000004",
	"20000000-0000-7000-8000-000000000005", "20000000-0000-7000-8000-000000000006",
	"20000000-0000-7000-8000-000000000007", "20000000-0000-7000-8000-000000000008",
	"20000000-0000-7000-8000-000000000009", "20000000-0000-7000-8000-000000000010",
	"20000000-0000-7000-8000-000000000011", "20000000-0000-7000-8000-000000000012",
	"20000000-0000-7000-8000-000000000013",
}

// resetIAMData clears everything a test may have created so the shared security
// database stays deterministic: users/sessions are truncated and ad-hoc roles,
// sections, menus, and actions are removed, leaving only the seed rows.
func resetIAMData(t *testing.T, db *bun.DB) {
	t.Helper()
	ctx := context.Background()

	_, err := db.ExecContext(ctx, "TRUNCATE TABLE iam.users, iam.sessions, iam.oauth_states, iam.auth_events CASCADE")
	require.NoError(t, err)

	_, err = db.NewDelete().Table("iam.roles").
		Where("id NOT IN (?)", bun.In(iamSeedRoleIDs)).Exec(ctx)
	require.NoError(t, err)

	_, err = db.NewDelete().Table("iam.menus").
		Where("id NOT IN (?)", bun.In(iamSeedMenuIDs)).Exec(ctx)
	require.NoError(t, err)

	_, err = db.NewDelete().Table("iam.menu_sections").
		Where("id NOT IN (?)", bun.In(iamSeedSectionIDs)).Exec(ctx)
	require.NoError(t, err)

	// Restore the seeded sections/menus to their original shape in case a test
	// renamed, reordered, or deactivated them.
	type sectionSeed struct {
		ID, Key, Title string
		Sort           int
	}
	for _, s := range []sectionSeed{
		{iamSeedSectionIDs[0], "main", "Utama", 0},
		{iamSeedSectionIDs[1], "transactions", "Transaksi & Pelanggan", 1},
		{iamSeedSectionIDs[2], "master", "Master Data", 2},
		{iamSeedSectionIDs[3], "finance", "Keuangan & Laporan", 3},
		{iamSeedSectionIDs[4], "admin", "Administrasi", 4},
	} {
		_, err = db.NewUpdate().Table("iam.menu_sections").
			Set("key = ?", s.Key).Set("title = ?", s.Title).
			Set("sort_order = ?", s.Sort).Set("is_active = true").
			Where("id = ?", s.ID).Exec(ctx)
		require.NoError(t, err)
	}

	_, err = db.NewUpdate().Table("iam.menus").
		Set("is_active = true").
		Where("id IN (?)", bun.In(iamSeedMenuIDs)).Exec(ctx)
	require.NoError(t, err)
}

func startGoogle(t *testing.T, f iamFixture) string {
	t.Helper()
	resp, raw := doIAM(t, f.app, http.MethodGet, "/api/v1/iam/auth/google/start", nil, nil, nil)
	require.Equal(t, http.StatusFound, resp.StatusCode, string(raw))
	location := resp.Header.Get("Location")
	require.Contains(t, location, "state=")
	return strings.Split(strings.Split(location, "state=")[1], "&")[0]
}

func hasSection(sections []iammodel.NavigationSectionResponse, id string) bool {
	for _, s := range sections {
		if s.ID == id {
			return true
		}
	}
	return false
}

func cookieValue(cookies []*http.Cookie, name string) string {
	for _, ck := range cookies {
		if ck.Name == name {
			return ck.Value
		}
	}
	return ""
}

func TestIAMAllRegisteredRoutesHavePolicies(t *testing.T) {
	f := setupIAMApp(t, iamOptions{})

	// Mount the same route surface the API binary uses. Zero-value controllers
	// are enough because only route registration happens here; no handler runs.
	covered := infrahttp.NewFiberApp(f.cfg)
	coverAuthorizer := authmw.NewAuthorizer(
		iamrepo.NewEndpointPolicyRepository(f.db),
		iamrepo.NewSessionRepository(f.db),
		iamrepo.NewUserRepository(f.db),
		f.cfg,
	)
	covered.Use("/api/v1", coverAuthorizer.Handler())
	infrahttp.RegisterRoutes(covered, infrahttp.Routes{})

	missing := coverAuthorizer.UncoveredRoutes(covered)
	require.Empty(t, missing, "every registered /api/v1 route must have an iam.endpoint_permissions row")
}

func TestIAMMatchPath(t *testing.T) {
	tests := []struct {
		pattern string
		path    string
		want    bool
	}{
		{"/api/v1/crm/customers/", "/api/v1/crm/customers", true},
		{"/api/v1/crm/customers/:id", "/api/v1/crm/customers/0193", true},
		{"/api/v1/crm/customers/:id", "/api/v1/crm/customers/0193/archive", false},
		{"/api/v1/crm/customers/:id", "/api/v1/crm/surcharges/0193", false},
		{"/api/v1/iam/menus/:id/actions/:action_id", "/api/v1/iam/menus/abc/actions/def", true},
		{"/api/v1/iam/menus/:id/actions/:action_id", "/api/v1/iam/menus/abc/actions/", false},
	}
	for _, tt := range tests {
		require.Equal(t, tt.want, authmw.MatchPath(tt.pattern, tt.path), "%s vs %s", tt.pattern, tt.path)
	}
}

func TestIAMPreviousRefreshTokenExpiresAfterGraceWindow(t *testing.T) {
	f := setupIAMApp(t, iamOptions{devLogin: true})

	_, cookies, _ := devLogin(t, f, "grace-tes@example.test", nil)
	resp, raw := doIAM(t, f.app, http.MethodPost, "/api/v1/iam/refresh", nil, nil, cookies)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))

	// Expire the grace window for the previous token.
	_, err := f.db.NewUpdate().Table("iam.sessions").
		Set("previous_refresh_expires_at = ?", time.Now().UTC().Add(-time.Minute)).
		Where("previous_refresh_hash IS NOT NULL").
		Exec(context.Background())
	require.NoError(t, err)

	resp, raw = doIAM(t, f.app, http.MethodPost, "/api/v1/iam/refresh", nil, nil, cookies)
	require.Equal(t, http.StatusUnauthorized, resp.StatusCode, string(raw))
}

func TestIAMLastOwnerCannotBeDemotedOrSuspended(t *testing.T) {
	f := setupIAMApp(t, iamOptions{devLogin: true})

	ownerToken, _, owner := devLogin(t, f, "owner-last@example.test", nil)
	require.True(t, owner.IsOwner)
	auth := bearer(ownerToken)

	// Removing the only owner's roles must be refused.
	resp, raw := doIAM(t, f.app, http.MethodPut, "/api/v1/iam/users/"+owner.ID+"/roles",
		[]byte(`{"role_ids":[]}`), auth, nil)
	require.Equal(t, http.StatusConflict, resp.StatusCode, string(raw))

	// Suspending the only owner must be refused.
	resp, raw = doIAM(t, f.app, http.MethodPatch, "/api/v1/iam/users/"+owner.ID+"/status",
		[]byte(`{"status":"suspended"}`), auth, nil)
	require.Equal(t, http.StatusConflict, resp.StatusCode, string(raw))

	// The owner can still act, i.e. the rejection did not revoke the session.
	resp, raw = doIAM(t, f.app, http.MethodGet, "/api/v1/iam/me", nil, auth, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))
	require.Contains(t, string(raw), `"is_owner":true`)
}
