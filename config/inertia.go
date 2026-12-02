package config

import (
	"goravel/app/facades"
)

func init() {
	config := facades.Config()
	config.Add("inertia", map[string]any{
		"url":                 config.Env("APP_URL", "http://127.0.0.1:3000"),
		"root_template":       "resources/inertia/app.html",
		"vite_dev_server_url": config.Env("VITE_DEV_SERVER_URL", "http://localhost:5173"),
		"manifest_path":       "public/build/.vite/manifest.json",
		"entry":               "resources/js/app.ts",
	})

	config.Add("gorm", map[string]any{
		"connection":   config.Env("DB_CONNECTION", "sqlite"),
		"database":     config.Env("DB_DATABASE", "./storage/database/app.db"),
		"host":         config.Env("DB_HOST", "127.0.0.1"),
		"port":         config.Env("DB_PORT", "3306"),
		"username":     config.Env("DB_USERNAME", "root"),
		"password":     config.Env("DB_PASSWORD", ""),
		"sslmode":      config.Env("DB_SSLMODE", "disable"),
		"sqlite_wal":   config.Env("DB_SQLITE_WAL", true),
		"auto_migrate": config.Env("DB_AUTO_MIGRATE", true),
		"log_level":    config.Env("DB_LOG_LEVEL", "warn"),
	})

	config.Add("security", map[string]any{
		"password_min_length":     config.Env("PASSWORD_MIN_LENGTH", 6),
		"password_require_upper":  config.Env("PASSWORD_REQUIRE_UPPER", false),
		"password_require_number": config.Env("PASSWORD_REQUIRE_NUMBER", false),
		"password_require_symbol": config.Env("PASSWORD_REQUIRE_SYMBOL", false),
	})
}
