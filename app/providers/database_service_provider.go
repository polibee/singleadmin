package providers

import (
	"fmt"

	"github.com/goravel/framework/contracts/foundation"

	appcache "goravel/app/cache"
	"goravel/app/database"
	"goravel/app/facades"
	"goravel/app/models"
	"goravel/app/services"
	"goravel/database/seeders"
)

type DatabaseServiceProvider struct{}

func (p *DatabaseServiceProvider) Register(app foundation.Application) {
	database.RegisterModels(
		&models.User{},
		&models.Role{},
		&models.Permission{},
		&models.Setting{},
		&models.AuditLog{},
		&models.Media{},
		&models.Dictionary{},
		&models.DictionaryItem{},
		&models.Announcement{},
		&models.AnnouncementRead{},
		&models.LoginLog{},
		&models.ScheduledTask{},
	)
}

func (p *DatabaseServiceProvider) Boot(app foundation.Application) {
	appcache.InitFromEnv()

	cfg := database.ConfigFromEnv()
	db, err := database.Init(cfg)
	if err != nil {
		facades.Log().Errorf("failed to initialize GORM database (%s): %v", cfg.Connection, err)
		panic(fmt.Sprintf("failed to initialize GORM database: %v", err))
	}

	if cfg.AutoMigrate {
		envCfg := facades.Config()
		if err := seeders.SeedDefaultAdmin(db, seeders.AdminInitConfig{
			Name:     envCfg.Env("ADMIN_INIT_NAME", "Super Admin").(string),
			Email:    envCfg.Env("ADMIN_INIT_EMAIL", "admin@example.com").(string),
			Password: envCfg.Env("ADMIN_INIT_PASSWORD", "password").(string),
		}); err != nil {
			facades.Log().Errorf("failed to seed default admin: %v", err)
		}
	}

	services.StartScheduler(db)
}
