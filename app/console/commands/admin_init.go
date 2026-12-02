package commands

import (
	"fmt"

	"github.com/goravel/framework/contracts/console"
	"github.com/goravel/framework/contracts/console/command"

	"goravel/app/database"
	"goravel/app/facades"
	"goravel/app/models"
	"goravel/database/seeders"
)

// AdminInit runs GORM auto-migration and idempotent RBAC/admin seeding.
type AdminInit struct{}

func (c *AdminInit) Signature() string {
	return "admin:init"
}

func (c *AdminInit) Description() string {
	return "Migrate GORM tables and seed default RBAC roles, menus, settings, and super admin"
}

func (c *AdminInit) Extend() command.Extend {
	return command.Extend{Category: "admin"}
}

func (c *AdminInit) Handle(ctx console.Context) error {
	db := database.DB()
	if db == nil {
		return fmt.Errorf("gorm database is not initialized")
	}

	ctx.Info("Running GORM AutoMigrate...")
	if err := db.AutoMigrate(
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
	); err != nil {
		return fmt.Errorf("auto-migrate failed: %w", err)
	}

	envCfg := facades.Config()
	ctx.Info("Seeding default permissions, roles, settings, and super admin...")
	if err := seeders.SeedDefaultAdmin(db, seeders.AdminInitConfig{
		Name:     envCfg.Env("ADMIN_INIT_NAME", "Super Admin").(string),
		Email:    envCfg.Env("ADMIN_INIT_EMAIL", "admin@example.com").(string),
		Password: envCfg.Env("ADMIN_INIT_PASSWORD", "password").(string),
	}); err != nil {
		return err
	}

	ctx.Success("go-singleadmin initialized successfully.")
	return nil
}
