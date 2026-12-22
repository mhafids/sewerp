package main

import (
	infrahttp "github.com/hikuga/sewerp/backend/internal/infrastructure/http/middleware"
	"github.com/hikuga/sewerp/backend/internal/integrations/google"
	iamctl "github.com/hikuga/sewerp/backend/internal/modules/iam/controller"
	"github.com/hikuga/sewerp/backend/internal/modules/iam/model"
	iamrepo "github.com/hikuga/sewerp/backend/internal/modules/iam/repositories"
	iamuc "github.com/hikuga/sewerp/backend/internal/modules/iam/usecases"
)

func (d *dependencies) buildIAM() {
	userRepo := iamrepo.NewUserRepository(d.db)
	roleRepo := iamrepo.NewRoleRepository(d.db)
	menuRepo := iamrepo.NewMenuRepository(d.db)
	sessionRepo := iamrepo.NewSessionRepository(d.db)
	eventRepo := iamrepo.NewAuthEventRepository(d.db)
	policyRepo := iamrepo.NewEndpointPolicyRepository(d.db)

	provider := google.New(d.cfg.GoogleClientID, d.cfg.GoogleClientSecret, d.cfg.GoogleRedirectURL)

	authUC := iamuc.NewAuthUsecase(
		userRepo, sessionRepo, eventRepo, roleRepo,
		d.envelope, d.cfg.BlindIndexKey, provider,
		iamuc.AuthConfig{
			AccessTTL:            d.cfg.IAMAccessTokenTTL,
			RefreshTTL:           d.cfg.IAMRefreshTokenTTL,
			BootstrapOwnerEmails: d.cfg.IAMBootstrapOwnerEmails,
			AllowedDomains:       d.cfg.GoogleAllowedDomains,
			DevLoginEnabled:      d.cfg.IAMDevLoginEnabled,
			DevDefaultRoleSlugs:  d.cfg.IAMDevDefaultRoleSlugs,
			AppEnv:               d.cfg.AppEnv,
		},
	)
	userUC := iamuc.NewUserUsecase(userRepo, roleRepo, eventRepo, authUC)
	roleUC := iamuc.NewRoleUsecase(roleRepo)
	menuUC := iamuc.NewMenuUsecase(menuRepo, roleRepo, authUC)

	connector := model.NewConnector()

	d.auth = iamctl.NewAuthController(authUC, menuUC, connector, d.validator, *d.cfg)
	d.users = iamctl.NewUserController(userUC, connector, d.validator)
	d.roles = iamctl.NewRoleController(roleUC, connector, d.validator)
	d.menus = iamctl.NewMenuController(menuUC, connector, d.validator)
	d.authorizer = infrahttp.NewAuthorizer(policyRepo, sessionRepo, userRepo, *d.cfg)
}
