package main

import (
	"github.com/rs/zerolog"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/config"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/storages"
	assetctl "github.com/hikuga/sewerp/backend/internal/modules/assets/controller"
	assetrepo "github.com/hikuga/sewerp/backend/internal/modules/assets/repositories"
	auditctl "github.com/hikuga/sewerp/backend/internal/modules/auditlogs/controller"
	bilctl "github.com/hikuga/sewerp/backend/internal/modules/billing/controller"
	calctl "github.com/hikuga/sewerp/backend/internal/modules/calendar/controller"
	couriersctl "github.com/hikuga/sewerp/backend/internal/modules/couriers/controller"
	couriersuc "github.com/hikuga/sewerp/backend/internal/modules/couriers/usecases"
	"github.com/hikuga/sewerp/backend/internal/modules/customers/controller"
	custrepo "github.com/hikuga/sewerp/backend/internal/modules/customers/repositories"
	custuc "github.com/hikuga/sewerp/backend/internal/modules/customers/usecases"
	notifctl "github.com/hikuga/sewerp/backend/internal/modules/notifications/controller"
	notifuc "github.com/hikuga/sewerp/backend/internal/modules/notifications/usecases"
	ordctl "github.com/hikuga/sewerp/backend/internal/modules/orders/controller"
	plctl "github.com/hikuga/sewerp/backend/internal/modules/pricelists/controller"
	repctl "github.com/hikuga/sewerp/backend/internal/modules/reporting/controller"
	sitesettingsctl "github.com/hikuga/sewerp/backend/internal/modules/sitesettings/controller"
	srgctl "github.com/hikuga/sewerp/backend/internal/modules/surcharges/controller"
	srguc "github.com/hikuga/sewerp/backend/internal/modules/surcharges/usecases"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"

	infrahttp "github.com/hikuga/sewerp/backend/internal/infrastructure/http/middleware"
	iamctl "github.com/hikuga/sewerp/backend/internal/modules/iam/controller"
)

// dependencies is the fully wired application graph: every controller the HTTP
// layer needs, plus the shared usecases and infrastructure they were built from.
type dependencies struct {
	cfg  *config.Config
	boot *zerolog.Logger
	db   *bun.DB

	validator   sharedmodel.StrictValidator
	envelope    crypto.EnvelopeCrypto
	storage     storages.Manager
	idempotency custrepo.IdempotencyRepository
	assetRepo   assetrepo.AssetRepository

	// Usecases shared across module groups (CRM -> ordering).
	customerUC     custuc.CustomerUsecase
	surchargeUC    srguc.SurchargeUsecase
	courierUC      couriersuc.CourierUsecase
	biteshipUC     couriersuc.BiteshipUsecase
	kalogUC        couriersuc.KalogUsecase
	shippingUC     couriersuc.ShippingUsecase
	notificationUC notifuc.NotificationUsecase

	customers     controller.CustomerController
	surcharges    srgctl.SurchargeController
	priceLists    plctl.PriceListController
	assets        assetctl.AssetController
	couriers      couriersctl.CourierController
	biteship      couriersctl.BiteshipController
	kalog         couriersctl.KalogController
	tracking      couriersctl.TrackingController
	shipping      couriersctl.ShippingController
	orders        ordctl.OrderController
	calendar      calctl.CalendarController
	billing       bilctl.BillingController
	auditLogs     auditctl.AuditLogController
	notifications notifctl.NotificationController
	reporting     repctl.ReportingController
	siteSettings  sitesettingsctl.SiteSettingsController

	auth       iamctl.AuthController
	users      iamctl.UserController
	roles      iamctl.RoleController
	menus      iamctl.MenuController
	authorizer *infrahttp.Authorizer
}

// buildDependencies constructs the object graph from the outside in. Module
// groups live in dependencies_*.go; the call order below is the dependency
// order (notifications first because ordering and billing both use them).
func buildDependencies(cfg *config.Config, boot *zerolog.Logger, db *bun.DB) *dependencies {
	envelope, err := crypto.NewEnvelopeCrypto(cfg.KEKs, cfg.ActiveKEKVer)
	if err != nil {
		boot.Fatal().Err(err).Msg("crypto error")
	}

	storageMgr, err := storages.NewManager(*cfg)
	if err != nil {
		boot.Fatal().Err(err).Msg("storage error")
	}

	d := &dependencies{
		cfg:         cfg,
		boot:        boot,
		db:          db,
		validator:   sharedmodel.NewStrictValidator(),
		envelope:    envelope,
		storage:     storageMgr,
		idempotency: custrepo.NewIdempotencyRepository(db),
	}

	d.buildNotifications()
	d.buildCRM()
	d.buildSupporting()
	d.buildBilling()
	d.buildFulfillment()
	d.buildBackoffice()
	d.buildIAM()

	return d
}
