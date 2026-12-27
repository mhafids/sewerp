package http

import (
	"errors"
	"strings"
	"time"

	"github.com/gofiber/contrib/otelfiber"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/hikuga/sewerp/backend/internal/config"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/http/middleware"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/logging"
	assetctl "github.com/hikuga/sewerp/backend/internal/modules/assets/controller"
	auditctl "github.com/hikuga/sewerp/backend/internal/modules/auditlogs/controller"
	bilctl "github.com/hikuga/sewerp/backend/internal/modules/billing/controller"
	calctl "github.com/hikuga/sewerp/backend/internal/modules/calendar/controller"
	curctl "github.com/hikuga/sewerp/backend/internal/modules/couriers/controller"
	custctl "github.com/hikuga/sewerp/backend/internal/modules/customers/controller"
	custrepo "github.com/hikuga/sewerp/backend/internal/modules/customers/repositories"
	notifctl "github.com/hikuga/sewerp/backend/internal/modules/notifications/controller"
	ordctl "github.com/hikuga/sewerp/backend/internal/modules/orders/controller"
	plctl "github.com/hikuga/sewerp/backend/internal/modules/pricelists/controller"
	repctl "github.com/hikuga/sewerp/backend/internal/modules/reporting/controller"
	ssctl "github.com/hikuga/sewerp/backend/internal/modules/sitesettings/controller"
	srgctl "github.com/hikuga/sewerp/backend/internal/modules/surcharges/controller"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

func NewFiberApp(cfg config.Config) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:               "SewERP REST API",
		BodyLimit:             12 * 1024 * 1024, // 12MB to support 10MB multipart asset uploads
		DisableStartupMessage: cfg.AppEnv == "test",
		// Timeouts protect the server from slow clients holding connections
		// open. WriteTimeout must exceed the longest asset stream duration.
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 120 * time.Second,
		IdleTimeout:  120 * time.Second,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			var fe *fiber.Error
			if errors.As(err, &fe) {
				code = fe.Code
			}
			if code >= 500 {
				logging.Error(c.UserContext()).
					Err(err).
					Str("event", "http_error").
					Str("method", c.Method()).
					Str("path", c.Path()).
					Msg("fiber request error handled as 500")
			}
			return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
				Type:   "https://sewerp.app/errors/http_error",
				Title:  "Request Error",
				Status: code,
				Detail: "Permintaan tidak dapat diproses.",
				Code:   "HTTP_ERROR",
			})
		},
	})

	// Correlation order matters: RequestID first (logger reads it), then
	// otelfiber (so its span context is available to the access log), then
	// Logger (recovers panics + access log + request logger), then metrics,
	// then the rest of the security stack.
	app.Use(middleware.RequestID())
	if cfg.AppEnv != "test" {
		// otelfiber opens a server span per request (child of any inbound
		// trace context) and annotates it with method, route, status, ip.
		app.Use(otelfiber.Middleware(
			otelfiber.WithServerName(cfg.OTelServiceName),
		))
		app.Use(middleware.Logger("/healthz"))
		app.Use(middleware.Metrics())
	}
	app.Use(middleware.Recover())
	app.Use(middleware.SecurityHeaders())
	app.Use(middleware.CORS(cfg.CORSAllowOrigin))

	// gzip responses for clients that advertise Accept-Encoding: gzip. Asset
	// streams (PDF/PNG/images) are already compressed — skip them.
	app.Use(compress.New(compress.Config{
		Level: compress.LevelDefault,
		Next: func(c *fiber.Ctx) bool {
			p := c.Path()
			return strings.HasPrefix(p, "/api/v1/supporting/assets/")
		},
	}))
	if cfg.AppEnv != "test" {
		app.Use(middleware.RateLimiter())
	}

	// Enforce strict 1MB limit on non-multipart JSON requests
	app.Use(func(c *fiber.Ctx) error {
		ct := strings.ToLower(c.Get(fiber.HeaderContentType))
		if !strings.HasPrefix(ct, "multipart/form-data") && len(c.Body()) > 1*1024*1024 {
			return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
				Type:   "https://sewerp.app/errors/payload_too_large",
				Title:  "Payload Too Large",
				Status: fiber.StatusRequestEntityTooLarge,
				Detail: "JSON request body exceeds 1MB limit.",
				Code:   "PAYLOAD_TOO_LARGE",
			})
		}
		return c.Next()
	})

	app.Get("/healthz", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "ok"})
	})

	return app
}

// RegisterCustomerRoutes mounts CRM customer routes.
func RegisterCustomerRoutes(app *fiber.App, customerCtl custctl.CustomerController, idempRepo custrepo.IdempotencyRepository) {
	v1 := app.Group("/api/v1")
	crm := v1.Group("/crm")
	idemp := middleware.RequireIdempotency(idempRepo)

	customers := crm.Group("/customers")
	customers.Get("/", customerCtl.List)
	customers.Get("/search", customerCtl.Lookup)
	customers.Get("/:id", customerCtl.Detail)
	customers.Post("/", idemp, customerCtl.Create)
	customers.Put("/:id", idemp, customerCtl.Update)
	customers.Patch("/:id/archive", customerCtl.Archive)
	customers.Delete("/:id", customerCtl.Delete)
}

// RegisterSurchargeRoutes mounts CRM surcharge routes.
func RegisterSurchargeRoutes(app *fiber.App, surchargeCtl srgctl.SurchargeController, idempRepo custrepo.IdempotencyRepository) {
	v1 := app.Group("/api/v1")
	crm := v1.Group("/crm")
	idemp := middleware.RequireIdempotency(idempRepo)

	surcharges := crm.Group("/surcharges")
	surcharges.Get("/", surchargeCtl.List)
	surcharges.Get("/search", surchargeCtl.Lookup)
	surcharges.Get("/:id", surchargeCtl.Detail)
	surcharges.Post("/", idemp, surchargeCtl.Create)
	surcharges.Put("/:id", idemp, surchargeCtl.Update)
	surcharges.Patch("/:id/archive", surchargeCtl.Archive)
	surcharges.Delete("/:id", surchargeCtl.Delete)
}

// RegisterPriceListRoutes mounts CRM price-list routes.
func RegisterPriceListRoutes(app *fiber.App, priceListCtl plctl.PriceListController, idempRepo custrepo.IdempotencyRepository) {
	v1 := app.Group("/api/v1")
	crm := v1.Group("/crm")
	idemp := middleware.RequireIdempotency(idempRepo)

	priceLists := crm.Group("/price-lists")
	priceLists.Get("/", priceListCtl.List)
	priceLists.Get("/search", priceListCtl.Lookup)
	priceLists.Get("/available-customers", priceListCtl.AvailableCustomers)
	priceLists.Get("/:id", priceListCtl.Detail)
	priceLists.Post("/", idemp, priceListCtl.Create)
	priceLists.Put("/:id", idemp, priceListCtl.Update)
	priceLists.Patch("/:id/archive", priceListCtl.Archive)
	priceLists.Delete("/:id", priceListCtl.Delete)
}

// RegisterAssetRoutes mounts supporting asset upload and access routes.
func RegisterAssetRoutes(app *fiber.App, assetCtl assetctl.AssetController, idempRepo custrepo.IdempotencyRepository) {
	v1 := app.Group("/api/v1")
	idemp := middleware.RequireIdempotency(idempRepo)

	supporting := v1.Group("/supporting")
	assets := supporting.Group("/assets")
	assets.Post("/upload-keys", assetCtl.CreateUploadKey)
	assets.Post("/", idemp, assetCtl.Upload)
	assets.Get("/", assetCtl.List)
	assets.Get("/:id", assetCtl.Detail)
	assets.Post("/:id/access-links", assetCtl.CreateAccessLink)
	assets.Get("/:id/view", assetCtl.View)
	assets.Get("/:id/download", assetCtl.Download)
	assets.Delete("/:id", assetCtl.Delete)
}

// RegisterCourierRoutes mounts fulfillment courier and shipment routes.
func RegisterCourierRoutes(app *fiber.App, courierCtl curctl.CourierController, idempRepo custrepo.IdempotencyRepository) {
	v1 := app.Group("/api/v1")
	idemp := middleware.RequireIdempotency(idempRepo)

	fulfillment := v1.Group("/fulfillment")
	couriers := fulfillment.Group("/couriers")
	couriers.Get("/", courierCtl.List)
	couriers.Get("/search", courierCtl.Search)
	couriers.Get("/ongoing-counts", courierCtl.OngoingCounts)
	couriers.Get("/:id", courierCtl.Detail)
	couriers.Get("/:id/shipments", courierCtl.Shipments)
	couriers.Patch("/:id/status", courierCtl.UpdateStatus)
	couriers.Get("/:id/services", courierCtl.ListServices)
	couriers.Post("/:id/services", idemp, courierCtl.CreateService)
	couriers.Put("/:id/services/:service_id", idemp, courierCtl.UpdateService)
	couriers.Patch("/:id/services/:service_id/status", courierCtl.UpdateServiceStatus)

	shipments := fulfillment.Group("/shipments")
	shipments.Get("/", courierCtl.ListAllShipments)
	shipments.Post("/", idemp, courierCtl.CreateShipmentsBatch)
	shipments.Get("/:id", courierCtl.GetShipmentDetail)
	shipments.Patch("/:id/status", courierCtl.UpdateShipmentStatus)
	shipments.Put("/:id/status", courierCtl.UpdateShipmentStatus)
	shipments.Patch("/:id/receipt", courierCtl.UpdateShipmentReceipt)
	shipments.Put("/:id/receipt", courierCtl.UpdateShipmentReceipt)
	shipments.Patch("/:id/packages/:package_id/status", courierCtl.UpdatePackageStatus)
}

func RegisterBiteshipRoutes(app *fiber.App, ctl curctl.BiteshipController) {
	v1 := app.Group("/api/v1")
	fulfillment := v1.Group("/fulfillment")
	biteship := fulfillment.Group("/biteship")
	biteship.Get("/status", ctl.Status)
	biteship.Get("/settings", ctl.GetSettings)
	biteship.Get("/areas", ctl.SearchAreas)
	biteship.Post("/rates", ctl.GetRates)
	biteship.Post("/orders", ctl.CreateOrder)
	biteship.Post("/orders/:id/cancel", ctl.CancelOrder)
	biteship.Post("/sync-couriers", ctl.SyncCouriers)
	biteship.Post("/webhook", ctl.Webhook)
	fulfillment.Patch("/couriers/:id/services/:service_id/biteship-status", ctl.SetServiceExternalStatus)
}

// RegisterKalogRoutes mounts the KALOG tariff options and rate check routes.
func RegisterKalogRoutes(app *fiber.App, ctl curctl.KalogController) {
	v1 := app.Group("/api/v1")
	fulfillment := v1.Group("/fulfillment")
	kalog := fulfillment.Group("/kalog")
	kalog.Get("/options", ctl.Options)
	kalog.Post("/rates", ctl.GetRates)
}

// RegisterTrackingRoutes mounts shipment tracking dispatch (Biteship or KALOG
// depending on the shipment's courier provider).
func RegisterTrackingRoutes(app *fiber.App, ctl curctl.TrackingController) {
	v1 := app.Group("/api/v1")
	fulfillment := v1.Group("/fulfillment")
	fulfillment.Get("/shipments/:id/tracking", ctl.RefreshTracking)
}

// RegisterShippingRoutes mounts the merged Cek Ongkir and standalone Cek Resi
// endpoints.
func RegisterShippingRoutes(app *fiber.App, ctl curctl.ShippingController) {
	v1 := app.Group("/api/v1")
	fulfillment := v1.Group("/fulfillment")
	shipping := fulfillment.Group("/shipping")
	shipping.Post("/rates", ctl.GetRates)
	shipping.Post("/tracking", ctl.Track)
}

// RegisterBillingRoutes mounts Billing, Belibayar, and Payment Gateway routes.
func RegisterBillingRoutes(app *fiber.App, billingCtl bilctl.BillingController, idempRepo custrepo.IdempotencyRepository) {
	v1 := app.Group("/api/v1")
	idemp := middleware.RequireIdempotency(idempRepo)

	billing := v1.Group("/billing")

	// Public Belibayar webhook endpoint (verified via HMAC-SHA256).
	billing.Post("/belibayar/webhook", billingCtl.HandleBelibayarWebhook)

	payments := billing.Group("/payments")
	payments.Get("/", billingCtl.ListPayments)
	payments.Get("/:id", billingCtl.GetPaymentDetail)
	payments.Post("/", idemp, billingCtl.CreatePayment)
	payments.Post("/:id/verify", billingCtl.VerifyPayment)
	payments.Post("/:id/void", billingCtl.VoidPayment)

	belibayar := billing.Group("/belibayar")
	belibayar.Get("/status", billingCtl.BelibayarStatus)
	belibayar.Get("/balance", billingCtl.GetBelibayarBalance)
	belibayar.Get("/channels", billingCtl.ListBelibayarChannels)
	belibayar.Post("/gateways/sync", billingCtl.SyncBelibayarGateways)
	belibayar.Post("/payments", idemp, billingCtl.CreateBelibayarPayment)
	belibayar.Get("/payments/:id/status", billingCtl.GetBelibayarPaymentStatus)
	belibayar.Post("/payments/:id/cancel", billingCtl.CancelBelibayarPayment)
	belibayar.Post("/payments/:id/simulate", billingCtl.SimulateBelibayarPayment)
	belibayar.Get("/orders/:orderId/pending", billingCtl.GetPendingBelibayarPayment)
	belibayar.Get("/payment-links/", billingCtl.ListBelibayarPaymentLinks)
	belibayar.Post("/payment-links/", billingCtl.CreateBelibayarPaymentLink)
	belibayar.Post("/payment-links/:id/status", billingCtl.GetBelibayarPaymentLinkStatus)
	belibayar.Post("/payment-links/:id/cancel", billingCtl.CancelBelibayarPaymentLink)
	belibayar.Get("/qris-static/", billingCtl.ListBelibayarStaticQR)
	belibayar.Post("/qris-static/", billingCtl.CreateBelibayarStaticQR)
	belibayar.Get("/qris-static/:id", billingCtl.GetBelibayarStaticQRDetail)
	belibayar.Post("/qris-static/:id/deactivate", billingCtl.DeactivateBelibayarStaticQR)
	belibayar.Post("/qris-static/:id/simulate", billingCtl.SimulateBelibayarStaticQR)
	belibayar.Get("/withdraw/banks", billingCtl.GetBelibayarWithdrawBanks)
	belibayar.Post("/withdraw/inquiry", billingCtl.WithdrawInquiry)
	belibayar.Post("/withdraw", billingCtl.Withdraw)
	belibayar.Get("/withdraw/:reference/status", billingCtl.WithdrawStatus)
	belibayar.Get("/transactions", billingCtl.ListBelibayarTransactions)

	gateways := billing.Group("/payment-gateways")
	gateways.Get("/", billingCtl.ListPaymentGateways)
	// Static route must be registered before /:id.
	gateways.Get("/manual-transfer-accounts", billingCtl.ListManualTransferAccounts)
	gateways.Get("/:id", billingCtl.GetPaymentGatewayDetail)
	gateways.Patch("/:id/status", billingCtl.UpdatePaymentGatewayStatus)
	gateways.Patch("/:id/fee", billingCtl.UpdatePaymentGatewayFee)
	gateways.Get("/:id/accounts", billingCtl.ListGatewayAccounts)
	gateways.Post("/:id/accounts", billingCtl.CreateGatewayAccount)
	gateways.Patch("/:id/accounts/:account_id", billingCtl.UpdateGatewayAccount)
	gateways.Delete("/:id/accounts/:account_id", billingCtl.DeleteGatewayAccount)

	ordering := v1.Group("/ordering")
	orders := ordering.Group("/orders")
	orders.Get("/", billingCtl.ListBillingOrders)
	orders.Get("/:id", billingCtl.GetBillingOrderDetail)
}

// RegisterAuditLogRoutes mounts supporting audit log routes.
func RegisterAuditLogRoutes(app *fiber.App, auditLogCtl auditctl.AuditLogController) {
	v1 := app.Group("/api/v1")
	supporting := v1.Group("/supporting")
	auditLogs := supporting.Group("/audit-logs")
	auditLogs.Post("/", auditLogCtl.Create)
	auditLogs.Get("/", auditLogCtl.List)
}

// RegisterNotificationRoutes mounts Supporting in-app notification routes (broadcast model).
func RegisterNotificationRoutes(app *fiber.App, notificationCtl notifctl.NotificationController) {
	v1 := app.Group("/api/v1")
	notifications := v1.Group("/supporting/notifications")
	notifications.Get("/", notificationCtl.List)
	notifications.Put("/read-all", notificationCtl.MarkAllRead)
	notifications.Put("/:id/read", notificationCtl.MarkRead)
}

// RegisterOrderRoutes mounts full Order CRUD, workflow, encryption, and block-chaining routes.
func RegisterOrderRoutes(
	app *fiber.App,
	orderCtl ordctl.OrderController,
	idempRepo custrepo.IdempotencyRepository,
) {
	v1 := app.Group("/api/v1")
	idemp := middleware.RequireIdempotency(idempRepo)
	orders := v1.Group("/ordering/orders")
	orders.Get("/", orderCtl.List)
	orders.Get("/available-customers", orderCtl.AvailableCustomers)
	orders.Get("/calendar", orderCtl.Calendar)
	orders.Get("/:id", orderCtl.Detail)
	orders.Post("/", idemp, orderCtl.Create)
	orders.Put("/:id", idemp, orderCtl.Update)
	orders.Patch("/:id/archive", orderCtl.Archive)
	orders.Delete("/:id", orderCtl.Delete)
	orders.Post("/:id/process", idemp, orderCtl.Process)
	orders.Patch("/:id/qc", orderCtl.SubmitQC)
	orders.Post("/:id/ship", idemp, orderCtl.Ship)
	orders.Post("/:id/complete", idemp, orderCtl.Complete)
	orders.Post("/:id/pay", idemp, orderCtl.Pay)
	orders.Post("/:id/pause", orderCtl.Pause)
	orders.Post("/:id/resume", orderCtl.Resume)
}

// RegisterCalendarRoutes mounts working calendar configuration routes.
func RegisterCalendarRoutes(app *fiber.App, calendarCtl calctl.CalendarController) {
	v1 := app.Group("/api/v1")
	calendar := v1.Group("/calendar")
	calendar.Get("/holidays", calendarCtl.Holidays)
	calendar.Post("/holidays/sync", calendarCtl.SyncHolidays)
	calendar.Get("/weekend-days", calendarCtl.GetWeekendDays)
	calendar.Put("/weekend-days", calendarCtl.SetWeekendDays)
}

// RegisterReportingRoutes mounts Dashboard and Reporting (.xlsx export) routes.
func RegisterReportingRoutes(app *fiber.App, reportingCtl repctl.ReportingController) {
	v1 := app.Group("/api/v1")
	reporting := v1.Group("/reporting")
	reporting.Get("/dashboard", reportingCtl.Dashboard)
	reporting.Get("/preview", reportingCtl.Preview)
	reporting.Get("/export", reportingCtl.Export)
}

// RegisterSiteSettingsRoutes mounts website settings and public branding routes.
func RegisterSiteSettingsRoutes(app *fiber.App, siteSettingsCtl ssctl.SiteSettingsController) {
	v1 := app.Group("/api/v1")
	supporting := v1.Group("/supporting")
	settings := supporting.Group("/site-settings")
	settings.Get("/public", siteSettingsCtl.PublicSettings)
	settings.Get("/logo/:variant", siteSettingsCtl.PublicLogo)
	settings.Get("/", siteSettingsCtl.GetAdmin)
	settings.Put("/", siteSettingsCtl.Update)
	settings.Post("/logo/:variant", siteSettingsCtl.UploadLogo)
	settings.Delete("/logo/:variant", siteSettingsCtl.DeleteLogo)
}
