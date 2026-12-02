package services_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"goravel/app/database"
	"goravel/app/http/middleware"
	"goravel/app/models"
	"goravel/app/services"
	"goravel/database/seeders"
)

func TestRBACPermissionsAndMenus(t *testing.T) {
	db, err := database.Open(database.Config{
		Connection: "sqlite",
		Database:   ":memory:",
		LogLevel:   "silent",
	})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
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
	))

	require.NoError(t, seeders.SeedDefaultAdmin(db, seeders.AdminInitConfig{
		Name:     "Super Admin",
		Email:    "admin@example.com",
		Password: "password123",
	}))
	services.InvalidateRBACCache()

	rbac := services.NewRBACService(db)

	// Super admin has all permissions and all visible menus.
	var superAdmin models.User
	require.NoError(t, db.Where("email = ?", "admin@example.com").First(&superAdmin).Error)
	assert.True(t, rbac.HasPermission(&superAdmin, "users.delete"))
	assert.True(t, rbac.HasPermission(&superAdmin, "roles.update"))
	_, superMenus, isSuper := rbac.GetUserAccess(&superAdmin)
	assert.True(t, isSuper)
	assert.GreaterOrEqual(t, len(superMenus), 6)

	// Operator role only has dashboard.view, users.view, profile.view.
	var opRole models.Role
	require.NoError(t, db.Where("slug = ?", "operator").First(&opRole).Error)
	opUser := models.User{
		Name:     "Op User",
		Email:    "op@example.com",
		Password: "hash",
		IsActive: true,
		Roles:    []models.Role{opRole},
	}
	require.NoError(t, db.Create(&opUser).Error)
	services.InvalidateRBACCache()

	assert.True(t, rbac.HasPermission(&opUser, "users.view"))
	assert.False(t, rbac.HasPermission(&opUser, "users.delete"))
	assert.False(t, rbac.HasPermission(&opUser, "roles.update"))
	_, opMenus, isOpSuper := rbac.GetUserAccess(&opUser)
	assert.False(t, isOpSuper)
	assert.Len(t, opMenus, 3)

	// Public settings loaded.
	settings := rbac.GetPublicSettings()
	assert.Equal(t, "Go SingleAdmin", settings["site_name"])
}

func TestAuditLogPayloadSanitization(t *testing.T) {
	raw := map[string]any{
		"name":                  "Bob",
		"password":              "secret123",
		"password_confirmation": "secret123",
		"nested": map[string]any{
			"token": "abc",
			"safe":  "ok",
		},
	}
	clean := middleware.SanitizePayload(raw)
	assert.Equal(t, "Bob", clean["name"])
	assert.Equal(t, "***", clean["password"])
	assert.Equal(t, "***", clean["password_confirmation"])
	nested := clean["nested"].(map[string]any)
	assert.Equal(t, "***", nested["token"])
	assert.Equal(t, "ok", nested["safe"])
}
