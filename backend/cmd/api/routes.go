package main

import (
	"github.com/gofiber/fiber/v2"

	infrahttp "github.com/hikuga/sewerp/backend/internal/infrastructure/http"
)

// registerRoutes mounts every module on the Fiber app. Route registration is
// kept separate from wiring so the API surface can be read in one place.
//
// The DB-driven authorizer is installed on /api/v1 before any route, so every
// request is matched against iam.endpoint_permissions (fail-closed).
func registerRoutes(app *fiber.App, d *dependencies) {
	app.Use("/api/v1", d.authorizer.Handler())

	infrahttp.RegisterRoutes(app, infrahttp.Routes{
		Idempotency:   d.idempotency,
		Auth:          d.auth,
		Users:         d.users,
		Roles:         d.roles,
		Menus:         d.menus,
		Customers:     d.customers,
		Surcharges:    d.surcharges,
		PriceLists:    d.priceLists,
		Assets:        d.assets,
		Couriers:      d.couriers,
		Biteship:      d.biteship,
		Kalog:         d.kalog,
		Tracking:      d.tracking,
		Shipping:      d.shipping,
		Orders:        d.orders,
		Calendar:      d.calendar,
		Billing:       d.billing,
		AuditLogs:     d.auditLogs,
		Notifications: d.notifications,
		Reporting:     d.reporting,
		SiteSettings:  d.siteSettings,
	})
}
