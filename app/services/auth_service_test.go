package services_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"goravel/app/database"
	"goravel/app/models"
	"goravel/app/services"
	"goravel/database/seeders"
)

func TestAuthServiceFlow(t *testing.T) {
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

	// Seed default admin twice to verify idempotency.
	seedCfg := seeders.AdminInitConfig{
		Name:     "Super Admin",
		Email:    "admin@example.com",
		Password: "password123",
	}
	require.NoError(t, seeders.SeedDefaultAdmin(db, seedCfg))
	require.NoError(t, seeders.SeedDefaultAdmin(db, seedCfg))

	var count int64
	db.Model(&models.User{}).Count(&count)
	assert.Equal(t, int64(1), count)

	authSvc := services.NewAuthService(db)

	// Invalid password fails.
	_, err = authSvc.Attempt("admin@example.com", "wrong")
	assert.ErrorIs(t, err, services.ErrInvalidCredentials)

	// Valid credentials succeed and update last_login_at.
	user, err := authSvc.Attempt("ADMIN@EXAMPLE.COM", "password123")
	require.NoError(t, err)
	assert.Equal(t, "Super Admin", user.Name)
	assert.NotNil(t, user.LastLoginAt)

	// Profile update works.
	updated, err := authSvc.UpdateProfile(user.ID, "Alice Admin", "alice@example.com")
	require.NoError(t, err)
	assert.Equal(t, "Alice Admin", updated.Name)
	assert.Equal(t, "alice@example.com", updated.Email)

	// Password update verifies current password.
	err = authSvc.UpdatePassword(user.ID, "wrong", "newpass123")
	assert.ErrorIs(t, err, services.ErrCurrentPassword)

	require.NoError(t, authSvc.UpdatePassword(user.ID, "password123", "newpass123"))
	_, err = authSvc.Attempt("alice@example.com", "newpass123")
	require.NoError(t, err)

	// Disabled account is rejected.
	require.NoError(t, db.Model(&models.User{}).Where("id = ?", user.ID).Update("is_active", false).Error)
	_, err = authSvc.Attempt("alice@example.com", "newpass123")
	assert.ErrorIs(t, err, services.ErrAccountDisabled)
}
