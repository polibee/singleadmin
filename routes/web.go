package routes

import (
	stdhttp "net/http"
	"time"

	contractshttp "github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/contracts/route"
	sessionmiddleware "github.com/goravel/framework/session/middleware"

	"goravel/app/database"
	"goravel/app/facades"
	"goravel/app/http/controllers/admin"
	"goravel/app/http/middleware"
	"goravel/app/i18n"
	"goravel/app/inertia"
)

func Web() {
	// Health check endpoint (for Docker / K8s / uptime probes).
	facades.Route().Get("/healthz", func(ctx contractshttp.Context) contractshttp.Response {
		dbStatus := "ok"
		statusCode := stdhttp.StatusOK
		if err := database.HealthCheck(ctx.Context()); err != nil {
			dbStatus = err.Error()
			statusCode = stdhttp.StatusServiceUnavailable
		}
		return ctx.Response().Json(statusCode, map[string]any{
			"status":   dbStatus,
			"database": facades.Config().GetString("gorm.connection", "sqlite"),
		})
	})

	// Serve embedded Vite production build assets under /build/*
	if buildFS := inertia.BuildFS(); buildFS != nil {
		facades.Route().StaticFS("/build", stdhttp.FS(buildFS))
	} else {
		facades.Route().Static("/build", "./public/build")
	}

	facades.Route().Static("/public", "./public")
	facades.Route().Static("/uploads", "./storage/uploads")

	authCtrl := admin.NewAuthController()
	dashboardCtrl := admin.NewDashboardController()
	profileCtrl := admin.NewProfileController()
	userCtrl := admin.NewUserController()
	roleCtrl := admin.NewRoleController()
	menuCtrl := admin.NewMenuController()
	settingCtrl := admin.NewSettingController()
	auditCtrl := admin.NewAuditLogController()
	mediaCtrl := admin.NewMediaController()
	dictCtrl := admin.NewDictionaryController()
	annCtrl := admin.NewAnnouncementController()
	loginLogCtrl := admin.NewLoginLogController()
	cronCtrl := admin.NewCronJobController()

	// Web + Inertia route group (RequestID + Session + CSRF + Shared Props).
	facades.Route().Middleware(
		middleware.RequestID(),
		sessionmiddleware.StartSession(),
		middleware.VerifyCsrfToken(),
		middleware.HandleInertiaRequests(),
	).Group(func(router route.Router) {
		router.Get("/", func(ctx contractshttp.Context) contractshttp.Response {
			return ctx.Response().Redirect(stdhttp.StatusFound, "/admin")
		})

		// Guest-only auth routes.
		router.Middleware(middleware.RedirectIfAuthenticated()).Group(func(guest route.Router) {
			guest.Get("/admin/login", authCtrl.ShowLogin)
			guest.Middleware(middleware.LoginRateLimit(10, time.Minute)).Post("/admin/login", authCtrl.Login)
			guest.Get("/admin/login/2fa", authCtrl.ShowTwoFactor)
			guest.Middleware(middleware.LoginRateLimit(10, time.Minute)).Post("/admin/login/2fa", authCtrl.VerifyTwoFactor)
		})

		// Authenticated admin routes with automatic AuditLog recording.
		router.Middleware(
			middleware.Authenticate(),
			middleware.AuditLog(),
		).Prefix("/admin").Group(func(protected route.Router) {
			protected.Post("/logout", authCtrl.Logout)
			protected.Get("", dashboardCtrl.Index)

			// Profile & 2FA
			protected.Get("/profile", profileCtrl.Edit)
			protected.Put("/profile", profileCtrl.UpdateProfile)
			protected.Put("/profile/password", profileCtrl.UpdatePassword)
			protected.Post("/profile/2fa/setup", profileCtrl.SetupTwoFactor)
			protected.Post("/profile/2fa/enable", profileCtrl.EnableTwoFactor)
			protected.Post("/profile/2fa/disable", profileCtrl.DisableTwoFactor)

			// Media library & upload
			protected.Middleware(middleware.RequirePermission("media.view")).Get("/media", mediaCtrl.Index)
			protected.Post("/media/upload", mediaCtrl.Upload)
			protected.Middleware(middleware.RequirePermission("media.delete")).Delete("/media/{id}", mediaCtrl.Destroy)

			// Users CRUD, Batch, Trash/Restore & CSV Export
			protected.Middleware(middleware.RequirePermission("users.view")).Get("/users", userCtrl.Index)
			protected.Middleware(middleware.RequirePermission("users.view")).Get("/users/export", userCtrl.Export)
			protected.Middleware(middleware.RequirePermission("users.create")).Post("/users", userCtrl.Store)
			protected.Middleware(middleware.RequirePermission("users.update")).Post("/users/batch", userCtrl.Batch)
			protected.Middleware(middleware.RequirePermission("users.update")).Put("/users/{id}", userCtrl.Update)
			protected.Middleware(middleware.RequirePermission("users.delete")).Delete("/users/{id}", userCtrl.Destroy)
			protected.Middleware(middleware.RequirePermission("users.delete")).Post("/users/{id}/restore", userCtrl.Restore)
			protected.Middleware(middleware.RequirePermission("users.delete")).Delete("/users/{id}/force", userCtrl.ForceDestroy)

			// Dictionaries
			protected.Middleware(middleware.RequirePermission("dictionaries.view")).Get("/dictionaries", dictCtrl.Index)
			protected.Middleware(middleware.RequirePermission("dictionaries.manage")).Post("/dictionaries", dictCtrl.Store)
			protected.Middleware(middleware.RequirePermission("dictionaries.manage")).Put("/dictionaries/{id}", dictCtrl.Update)
			protected.Middleware(middleware.RequirePermission("dictionaries.manage")).Delete("/dictionaries/{id}", dictCtrl.Destroy)
			protected.Middleware(middleware.RequirePermission("dictionaries.manage")).Post("/dictionary-items", dictCtrl.StoreItem)
			protected.Middleware(middleware.RequirePermission("dictionaries.manage")).Put("/dictionary-items/{id}", dictCtrl.UpdateItem)
			protected.Middleware(middleware.RequirePermission("dictionaries.manage")).Delete("/dictionary-items/{id}", dictCtrl.DestroyItem)

			// Announcements & Notifications
			protected.Post("/notifications/read-all", annCtrl.MarkAllRead)
			protected.Post("/notifications/{id}/read", annCtrl.MarkRead)
			protected.Middleware(middleware.RequirePermission("announcements.view")).Get("/announcements", annCtrl.Index)
			protected.Middleware(middleware.RequirePermission("announcements.manage")).Post("/announcements", annCtrl.Store)
			protected.Middleware(middleware.RequirePermission("announcements.manage")).Put("/announcements/{id}", annCtrl.Update)
			protected.Middleware(middleware.RequirePermission("announcements.manage")).Delete("/announcements/{id}", annCtrl.Destroy)

			// Login Logs
			protected.Middleware(middleware.RequirePermission("login_logs.view")).Get("/login-logs", loginLogCtrl.Index)

			// Cron Jobs Scheduler
			protected.Middleware(middleware.RequirePermission("cron_jobs.view")).Get("/cron-jobs", cronCtrl.Index)
			protected.Middleware(middleware.RequirePermission("cron_jobs.manage")).Post("/cron-jobs", cronCtrl.Store)
			protected.Middleware(middleware.RequirePermission("cron_jobs.manage")).Put("/cron-jobs/{id}", cronCtrl.Update)
			protected.Middleware(middleware.RequirePermission("cron_jobs.manage")).Post("/cron-jobs/{id}/toggle", cronCtrl.Toggle)
			protected.Middleware(middleware.RequirePermission("cron_jobs.manage")).Post("/cron-jobs/{id}/run", cronCtrl.RunNow)
			protected.Middleware(middleware.RequirePermission("cron_jobs.manage")).Delete("/cron-jobs/{id}", cronCtrl.Destroy)

			// Roles CRUD
			protected.Middleware(middleware.RequirePermission("roles.view")).Get("/roles", roleCtrl.Index)
			protected.Middleware(middleware.RequirePermission("roles.create")).Post("/roles", roleCtrl.Store)
			protected.Middleware(middleware.RequirePermission("roles.update")).Put("/roles/{id}", roleCtrl.Update)
			protected.Middleware(middleware.RequirePermission("roles.delete")).Delete("/roles/{id}", roleCtrl.Destroy)

			// Menus & Permissions CRUD
			protected.Middleware(middleware.RequirePermission("menus.view")).Get("/menus", menuCtrl.Index)
			protected.Middleware(middleware.RequirePermission("menus.create")).Post("/menus", menuCtrl.Store)
			protected.Middleware(middleware.RequirePermission("menus.update")).Put("/menus/{id}", menuCtrl.Update)
			protected.Middleware(middleware.RequirePermission("menus.delete")).Delete("/menus/{id}", menuCtrl.Destroy)

			// Settings
			protected.Middleware(middleware.RequirePermission("settings.view")).Get("/settings", settingCtrl.Index)
			protected.Middleware(middleware.RequirePermission("settings.update")).Put("/settings", settingCtrl.Update)

			// Audit Logs
			protected.Middleware(middleware.RequirePermission("audit_logs.view")).Get("/audit-logs", auditCtrl.Index)
		})
	})

	// Unified Inertia 404 fallback page.
	facades.Route().Fallback(func(ctx contractshttp.Context) contractshttp.Response {
		return inertia.RenderWithStatus(ctx, stdhttp.StatusNotFound, "Errors/ErrorPage", map[string]any{
			"status":  stdhttp.StatusNotFound,
			"message": i18n.TCtx(ctx, "errors.not_found"),
		})
	})
}
