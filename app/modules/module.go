package modules

import (
	"github.com/goravel/framework/contracts/route"
)

// AdminModule defines a pluggable business module that registers its own GORM models and admin routes.
type AdminModule interface {
	Name() string
	Models() []any
	RegisterRoutes(router route.Router)
}

var registered []AdminModule

// Register adds an AdminModule to the application registry.
func Register(m AdminModule) {
	registered = append(registered, m)
}

// All returns all registered AdminModules.
func All() []AdminModule {
	return registered
}
