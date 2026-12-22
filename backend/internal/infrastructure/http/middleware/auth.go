package middleware

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/hikuga/sewerp/backend/internal/config"
	infracrypto "github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	"github.com/hikuga/sewerp/backend/internal/modules/iam/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

const (
	AuthUserIDKey    = "iam.user_id"
	AuthSessionIDKey = "iam.session_id"
)

const policyCacheTTL = 30 * time.Second

// Authorizer enforces the DB-driven endpoint policies on every /api/v1 route.
// It is fail-closed: a route without a matching policy is denied.
type Authorizer struct {
	policies entities.EndpointPolicyRepository
	sessions entities.SessionRepository
	users    entities.UserRepository
	cfg      config.Config

	mu       sync.RWMutex
	cached   []entities.EndpointPolicy
	cachedAt time.Time
}

func NewAuthorizer(
	policies entities.EndpointPolicyRepository,
	sessions entities.SessionRepository,
	users entities.UserRepository,
	cfg config.Config,
) *Authorizer {
	return &Authorizer{policies: policies, sessions: sessions, users: users, cfg: cfg}
}

func (a *Authorizer) Handler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		policy, ok := a.findPolicy(c.Method(), c.Path())
		if !ok {
			return deny(c, "ROUTE_NOT_ALLOWED", "Rute ini tidak memiliki kebijakan akses.")
		}
		if policy.IsPublic {
			return c.Next()
		}

		raw := bearerToken(c.Get(fiber.HeaderAuthorization))
		if raw == "" {
			return unauthorized(c)
		}

		session, err := a.sessions.FindByAccessHash(c.Context(), infracrypto.HashToken(raw))
		if err != nil {
			return unauthorized(c)
		}
		now := time.Now().UTC()
		if session.RevokedAt != nil || now.After(session.AccessExpiresAt) {
			return unauthorized(c)
		}

		roles, err := a.users.FindRoles(c.Context(), session.UserID)
		if err != nil {
			return unauthorized(c)
		}
		isOwner := false
		for _, role := range roles {
			if role.IsOwner {
				isOwner = true
				break
			}
		}

		if policy.PermissionCode != "" && !isOwner {
			perms, err := a.users.FindPermissionCodes(c.Context(), session.UserID)
			if err != nil {
				return unauthorized(c)
			}
			if !contains(perms, policy.PermissionCode) {
				return deny(c, "FORBIDDEN", "Anda tidak memiliki izin untuk aksi ini.")
			}
		}

		c.Locals(AuthUserIDKey, session.UserID)
		c.Locals(AuthSessionIDKey, session.ID)
		_ = a.sessions.Touch(c.Context(), session.ID, now)
		return c.Next()
	}
}

func (a *Authorizer) findPolicy(method, path string) (entities.EndpointPolicy, bool) {
	policies := a.snapshot()
	for _, p := range policies {
		if p.Method == method && matchPath(p.PathPattern, path) {
			return p, true
		}
	}
	return entities.EndpointPolicy{}, false
}

func (a *Authorizer) snapshot() []entities.EndpointPolicy {
	a.mu.RLock()
	if a.cached != nil && time.Since(a.cachedAt) < policyCacheTTL {
		policies := a.cached
		a.mu.RUnlock()
		return policies
	}
	a.mu.RUnlock()

	loaded, err := a.policies.List(context.Background())
	if err != nil {
		return a.cached
	}

	a.mu.Lock()
	a.cached = loaded
	a.cachedAt = time.Now()
	a.mu.Unlock()
	return loaded
}

// FindPolicy resolves the DB policy that governs a method + path. Tests use it
// to assert that every registered route has a policy, which is what keeps the
// middleware fail-closed behaviour from locking out a new endpoint by accident.
func (a *Authorizer) FindPolicy(method, path string) (entities.EndpointPolicy, bool) {
	return a.findPolicy(method, path)
}

// UncoveredRoutes reports /api/v1 routes registered on app that have no row in
// iam.endpoint_permissions. Under a fail-closed authorizer such a route would
// answer 403 for everyone, so this is a silent outage rather than a visible
// mistake and callers should treat a non-empty result as a startup error.
func (a *Authorizer) UncoveredRoutes(app *fiber.App) []string {
	missing := make([]string, 0)
	for _, route := range app.GetRoutes(true) {
		if !strings.HasPrefix(route.Path, "/api/v1") {
			continue
		}
		method := route.Method
		// Fiber registers HEAD automatically alongside every GET. Reuse the GET
		// policy for it instead of requiring a duplicate row.
		if method == fiber.MethodHead {
			method = fiber.MethodGet
		}
		if _, ok := a.findPolicy(method, route.Path); !ok {
			missing = append(missing, route.Method+" "+route.Path)
		}
	}
	return missing
}

// matchPath compares a concrete request path with a policy pattern where any
// segment beginning with ':' matches exactly one non-empty segment.
func matchPath(pattern, path string) bool {
	return MatchPath(pattern, path)
}

// MatchPath is the path matcher used by the authorizer. It is exported so the
// matching rules can be tested directly.
func MatchPath(pattern, path string) bool {
	pp := strings.Split(strings.Trim(pattern, "/"), "/")
	ap := strings.Split(strings.Trim(path, "/"), "/")
	if len(pp) != len(ap) {
		return false
	}
	for i := range pp {
		if strings.HasPrefix(pp[i], ":") {
			if ap[i] == "" {
				return false
			}
			continue
		}
		if pp[i] != ap[i] {
			return false
		}
	}
	return true
}

func bearerToken(header string) string {
	header = strings.TrimSpace(header)
	if len(header) < 7 || !strings.EqualFold(header[:7], "Bearer ") {
		return ""
	}
	return strings.TrimSpace(header[7:])
}

func contains(values []string, target string) bool {
	for _, v := range values {
		if v == target {
			return true
		}
	}
	return false
}

func unauthorized(c *fiber.Ctx) error {
	return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
		Type: "https://sewerp.app/errors/unauthorized", Title: "Unauthorized",
		Status: fiber.StatusUnauthorized, Detail: "Sesi tidak valid atau sudah kedaluwarsa.",
		Code: "UNAUTHORIZED",
	})
}

func deny(c *fiber.Ctx, code, detail string) error {
	return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
		Type: "https://sewerp.app/errors/forbidden", Title: "Forbidden",
		Status: fiber.StatusForbidden, Detail: detail, Code: code,
	})
}
