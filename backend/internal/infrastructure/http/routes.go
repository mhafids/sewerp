package http

import (
	"github.com/gofiber/fiber/v2"

	assetctl "github.com/hikuga/sewerp/backend/internal/modules/assets/controller"
	auditctl "github.com/hikuga/sewerp/backend/internal/modules/auditlogs/controller"
	bilctl "github.com/hikuga/sewerp/backend/internal/modules/billing/controller"
	calctl "github.com/hikuga/sewerp/backend/internal/modules/calendar/controller"
	curctl "github.com/hikuga/sewerp/backend/internal/modules/couriers/controller"
	custctl "github.com/hikuga/sewerp/backend/internal/modules/customers/controller"
	custrepo "github.com/hikuga/sewerp/backend/internal/modules/customers/repositories"
	iamctl "github.com/hikuga/sewerp/backend/internal/modules/iam/controller"
	notifctl "github.com/hikuga/sewerp/backend/internal/modules/notifications/controller"
	ordctl "github.com/hikuga/sewerp/backend/internal/modules/orders/controller"
	plctl "github.com/hikuga/sewerp/backend/internal/modules/pricelists/controller"
	repctl "github.com/hikuga/sewerp/backend/internal/modules/reporting/controller"
	ssctl "github.com/hikuga/sewerp/backend/internal/modules/sitesettings/controller"
	srgctl "github.com/hikuga/sewerp/backend/internal/modules/surcharges/controller"
)

// Routes is the set of controllers the HTTP layer mounts. Keeping the full
// surface in one place lets the API binary and the route/policy tests mount
// exactly the same routes, so a new endpoint can never slip past the
// iam.endpoint_permissions coverage check.
type Routes struct {
	Idempotency custrepo.IdempotencyRepository

	Auth  iamctl.AuthController
	Users iamctl.UserController
	Roles iamctl.RoleController
	Menus iamctl.MenuController

	Customers     custctl.CustomerController
	Surcharges    srgctl.SurchargeController
	PriceLists    plctl.PriceListController
	Assets        assetctl.AssetController
	Couriers      curctl.CourierController
	Biteship      curctl.BiteshipController
	Kalog         curctl.KalogController
	Tracking      curctl.TrackingController
	Shipping      curctl.ShippingController
	Orders        ordctl.OrderController
	Calendar      calctl.CalendarController
	Billing       bilctl.BillingController
	AuditLogs     auditctl.AuditLogController
	Notifications notifctl.NotificationController
	Reporting     repctl.ReportingController
	SiteSettings  ssctl.SiteSettingsController
}

// RegisterRoutes mounts every module route. The caller is responsible for
// installing the authorization middleware on /api/v1 before this call.
func RegisterRoutes(app *fiber.App, r Routes) {
	RegisterIAMRoutes(app, r.Auth)
	RegisterIAMAdminRoutes(app, r.Users, r.Roles, r.Menus)

	RegisterCustomerRoutes(app, r.Customers, r.Idempotency)
	RegisterSurchargeRoutes(app, r.Surcharges, r.Idempotency)
	RegisterPriceListRoutes(app, r.PriceLists, r.Idempotency)
	RegisterAssetRoutes(app, r.Assets, r.Idempotency)
	RegisterCourierRoutes(app, r.Couriers, r.Idempotency)
	RegisterBiteshipRoutes(app, r.Biteship)
	RegisterKalogRoutes(app, r.Kalog)
	RegisterTrackingRoutes(app, r.Tracking)
	RegisterShippingRoutes(app, r.Shipping)
	RegisterOrderRoutes(app, r.Orders, r.Idempotency)
	RegisterCalendarRoutes(app, r.Calendar)
	RegisterBillingRoutes(app, r.Billing, r.Idempotency)
	RegisterAuditLogRoutes(app, r.AuditLogs)
	RegisterNotificationRoutes(app, r.Notifications)
	RegisterReportingRoutes(app, r.Reporting)
	RegisterSiteSettingsRoutes(app, r.SiteSettings)
}
