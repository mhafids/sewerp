package controller

import (
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/hikuga/sewerp/backend/internal/config"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/http/middleware"
	"github.com/hikuga/sewerp/backend/internal/modules/iam/model"
	"github.com/hikuga/sewerp/backend/internal/modules/iam/usecases"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type AuthController struct {
	auth      usecases.AuthUsecase
	menus     usecases.MenuUsecase
	connector model.Connector
	validator sharedmodel.StrictValidator
	cfg       config.Config
}

func NewAuthController(auth usecases.AuthUsecase, menus usecases.MenuUsecase, connector model.Connector, validator sharedmodel.StrictValidator, cfg config.Config) AuthController {
	return AuthController{auth: auth, menus: menus, connector: connector, validator: validator, cfg: cfg}
}

func (ctl AuthController) Start(c *fiber.Ctx) error {
	url, err := ctl.auth.StartGoogle(c.UserContext(), c.Query("return_to"), c.IP(), c.Get(fiber.HeaderUserAgent))
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Redirect(url, fiber.StatusFound)
}

func (ctl AuthController) Callback(c *fiber.Ctx) error {
	state := c.Query("state")
	code := c.Query("code")
	if state == "" || code == "" {
		return c.Redirect(ctl.cfg.IAMFrontendURL+"/login?error=invalid_callback", fiber.StatusFound)
	}

	result, err := ctl.auth.CompleteGoogle(c.UserContext(), code, state, c.IP(), c.Get(fiber.HeaderUserAgent))
	if err != nil {
		return c.Redirect(ctl.cfg.IAMFrontendURL+"/login?error="+urlSafeError(err), fiber.StatusFound)
	}
	ctl.setRefreshCookie(c, result.RefreshToken)
	return c.Redirect(ctl.cfg.IAMFrontendURL+"/auth/callback", fiber.StatusFound)
}

func (ctl AuthController) Refresh(c *fiber.Ctx) error {
	raw := c.Cookies(ctl.cfg.IAMRefreshCookieName)
	if raw == "" {
		var body struct {
			RefreshToken string `json:"refresh_token"`
		}
		_ = c.BodyParser(&body)
		raw = strings.TrimSpace(body.RefreshToken)
	}

	result, err := ctl.auth.Refresh(c.UserContext(), raw, c.IP(), c.Get(fiber.HeaderUserAgent))
	if err != nil {
		ctl.clearRefreshCookie(c)
		return handleDomainError(c, err)
	}
	ctl.setRefreshCookie(c, result.RefreshToken)
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.RefreshResponse]{
		Data: model.RefreshResponse{
			Tokens: ctl.connector.ToTokens(result.AccessToken, "", ctl.cfg.IAMAccessTokenTTL, false),
			User:   ctl.connector.ToUserResponse(result.User),
		},
	})
}

func (ctl AuthController) Logout(c *fiber.Ctx) error {
	raw := c.Cookies(ctl.cfg.IAMRefreshCookieName)
	if raw == "" {
		var body struct {
			RefreshToken string `json:"refresh_token"`
		}
		_ = c.BodyParser(&body)
		raw = body.RefreshToken
	}
	if err := ctl.auth.Logout(c.UserContext(), raw); err != nil {
		return handleDomainError(c, err)
	}
	ctl.clearRefreshCookie(c)
	return c.SendStatus(fiber.StatusNoContent)
}

func (ctl AuthController) Me(c *fiber.Ctx) error {
	userID, err := currentUserID(c)
	if err != nil {
		return handleDomainError(c, err)
	}
	user, err := ctl.auth.Me(c.UserContext(), userID)
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.MeResponse]{
		Data: model.MeResponse{User: ctl.connector.ToUserResponse(user)},
	})
}

func (ctl AuthController) Navigation(c *fiber.Ctx) error {
	userID, err := currentUserID(c)
	if err != nil {
		return handleDomainError(c, err)
	}
	nav, err := ctl.menus.Navigation(c.UserContext(), userID)
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.NavigationResponse]{
		Data: ctl.connector.ToNavigation(nav),
	})
}

func (ctl AuthController) DevLogin(c *fiber.Ctx) error {
	var req model.DevLoginRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	roleIDs, err := parseUUIDv7List(req.RoleIDs)
	if err != nil {
		return handleDomainError(c, err)
	}
	result, err := ctl.auth.DevLogin(c.UserContext(), req.Email, req.FullName, roleIDs, c.IP(), c.Get(fiber.HeaderUserAgent))
	if err != nil {
		return handleDomainError(c, err)
	}
	ctl.setRefreshCookie(c, result.RefreshToken)
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.AuthResponse]{
		Data: model.AuthResponse{
			Tokens: ctl.connector.ToTokens(result.AccessToken, result.RefreshToken, ctl.cfg.IAMAccessTokenTTL, true),
			User:   ctl.connector.ToUserResponse(result.User),
		},
	})
}

func (ctl AuthController) setRefreshCookie(c *fiber.Ctx, raw string) {
	c.Cookie(&fiber.Cookie{
		Name:     ctl.cfg.IAMRefreshCookieName,
		Value:    raw,
		Path:     "/api/v1/iam",
		HTTPOnly: true,
		Secure:   ctl.cfg.IAMRefreshCookieSecure,
		SameSite: fiber.CookieSameSiteLaxMode,
		Expires:  time.Now().Add(ctl.cfg.IAMRefreshTokenTTL),
		MaxAge:   int(ctl.cfg.IAMRefreshTokenTTL.Seconds()),
	})
}

func (ctl AuthController) clearRefreshCookie(c *fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:     ctl.cfg.IAMRefreshCookieName,
		Value:    "",
		Path:     "/api/v1/iam",
		HTTPOnly: true,
		Secure:   ctl.cfg.IAMRefreshCookieSecure,
		SameSite: fiber.CookieSameSiteLaxMode,
		Expires:  time.Now().Add(-time.Hour),
		MaxAge:   -1,
	})
}

func currentUserID(c *fiber.Ctx) (uuid.UUID, error) {
	raw, _ := c.Locals(middleware.AuthUserIDKey).(uuid.UUID)
	if raw == uuid.Nil {
		return uuid.Nil, sharedentities.ErrUnauthorized
	}
	return raw, nil
}

func urlSafeError(err error) string {
	switch {
	case errors.Is(err, usecases.ErrUserPending):
		return "pending"
	case errors.Is(err, usecases.ErrUserRejected):
		return "rejected"
	case errors.Is(err, usecases.ErrUserSuspended):
		return "suspended"
	case errors.Is(err, usecases.ErrEmailNotAllowed):
		return "email_not_allowed"
	case errors.Is(err, usecases.ErrInvalidState):
		return "invalid_state"
	default:
		return "login_failed"
	}
}
