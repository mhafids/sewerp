package http

import (
	"github.com/gofiber/fiber/v2"

	iamctl "github.com/hikuga/sewerp/backend/internal/modules/iam/controller"
)

// RegisterIAMRoutes mounts the authentication surface. The endpoints under
// /auth, /refresh, /logout, and /dev/login are public and are declared as such
// in iam.endpoint_permissions; /me and /navigation only require a valid session.
func RegisterIAMRoutes(app *fiber.App, authCtl iamctl.AuthController) {
	iam := app.Group("/api/v1").Group("/iam")

	iam.Get("/auth/google/start", authCtl.Start)
	iam.Get("/auth/google/callback", authCtl.Callback)
	iam.Post("/refresh", authCtl.Refresh)
	iam.Post("/logout", authCtl.Logout)
	iam.Post("/dev/login", authCtl.DevLogin)

	iam.Get("/me", authCtl.Me)
	iam.Get("/navigation", authCtl.Navigation)
}

// RegisterIAMAdminRoutes mounts user, role, and menu administration. Every
// route here is gated by an api.iam.* permission in iam.endpoint_permissions.
func RegisterIAMAdminRoutes(app *fiber.App, userCtl iamctl.UserController, roleCtl iamctl.RoleController, menuCtl iamctl.MenuController) {
	iam := app.Group("/api/v1").Group("/iam")

	users := iam.Group("/users")
	users.Get("/", userCtl.List)
	users.Post("/:id/approve", userCtl.Approve)
	users.Post("/:id/reject", userCtl.Reject)
	users.Put("/:id/roles", userCtl.AssignRoles)
	users.Patch("/:id/status", userCtl.UpdateStatus)

	roles := iam.Group("/roles")
	roles.Get("/", roleCtl.List)
	roles.Post("/", roleCtl.Create)
	roles.Put("/:id", roleCtl.Update)
	roles.Delete("/:id", roleCtl.Delete)
	roles.Put("/:id/permissions", roleCtl.SetPermissions)

	iam.Get("/permissions", roleCtl.Permissions)

	sections := iam.Group("/menu-sections")
	sections.Get("/", menuCtl.ListSections)
	sections.Post("/", menuCtl.CreateSection)
	sections.Put("/:id", menuCtl.UpdateSection)
	sections.Delete("/:id", menuCtl.DeleteSection)

	menus := iam.Group("/menus")
	menus.Get("/", menuCtl.List)
	menus.Post("/", menuCtl.Create)
	menus.Put("/:id", menuCtl.Update)
	menus.Delete("/:id", menuCtl.Delete)
	menus.Get("/:id/actions", menuCtl.ListActions)
	menus.Post("/:id/actions", menuCtl.CreateAction)
	menus.Put("/:id/actions/:action_id", menuCtl.UpdateAction)
	menus.Delete("/:id/actions/:action_id", menuCtl.DeleteAction)
}
