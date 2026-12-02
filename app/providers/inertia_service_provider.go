package providers

import (
	"strings"

	"github.com/goravel/framework/contracts/foundation"

	"goravel/app/facades"
	"goravel/app/inertia"
)

type InertiaServiceProvider struct{}

func (p *InertiaServiceProvider) Register(app foundation.Application) {}

func (p *InertiaServiceProvider) Boot(app foundation.Application) {
	cfg := facades.Config()
	appEnv := strings.ToLower(cfg.GetString("app.env", "local"))
	isDev := appEnv == "local" || appEnv == "development"

	inertia.Init(inertia.Config{
		URL:          cfg.GetString("inertia.url", "http://127.0.0.1:3000"),
		RootTemplate: cfg.GetString("inertia.root_template", "resources/inertia/app.html"),
		IsDev:        isDev,
		ViteDevURL:   cfg.GetString("inertia.vite_dev_server_url", "http://localhost:5173"),
		ManifestPath: cfg.GetString("inertia.manifest_path", "public/build/.vite/manifest.json"),
		Entry:        cfg.GetString("inertia.entry", "resources/js/app.ts"),
		AppName:      cfg.GetString("app.name", "Go SingleAdmin"),
		AppEnv:       appEnv,
	})
}
