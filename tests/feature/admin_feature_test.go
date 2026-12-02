package feature

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"goravel/app/database"
	"goravel/app/http/resources"
	"goravel/app/models"
	"goravel/app/query"
	"goravel/app/services"
	"goravel/database/seeders"
)

func setupMemoryDB(t *testing.T) *services.RBACService {
	t.Helper()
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
	database.SetDB(db)
	require.NoError(t, seeders.SeedDefaultAdmin(db, seeders.AdminInitConfig{
		Name:     "Super Admin",
		Email:    "admin@example.com",
		Password: "password123",
	}))
	services.InvalidateRBACCache()
	return services.NewRBACService(db)
}

func TestFullAdminRBACAndResourceSanitization(t *testing.T) {
	rbac := setupMemoryDB(t)
	db := database.DB()

	// Verify seeded users paginate cleanly and UserResource never leaks password.
	pageRes, err := query.Paginate(
		db.Preload("Roles"),
		query.PageRequest{Page: 1, PerPage: 10, Search: "admin"},
		query.Options{
			AllowedSorts: map[string]string{"id": "id"},
			SearchCols:   []string{"name", "email"},
		},
		resources.NewUserResource,
	)
	require.NoError(t, err)
	require.Len(t, pageRes.Data, 1)

	rawJSON, err := json.Marshal(pageRes.Data[0])
	require.NoError(t, err)
	assert.Contains(t, string(rawJSON), "admin@example.com")
	assert.NotContains(t, string(rawJSON), "password")

	// Verify MediaResource correctly identifies image vs non-image MIME types.
	imgRes := resources.NewMediaResource(models.Media{
		OriginalName: "avatar.png",
		MimeType:     "image/png",
		URL:          "/uploads/202612/avatar.png",
	})
	assert.True(t, imgRes.IsImage)

	pdfRes := resources.NewMediaResource(models.Media{
		OriginalName: "report.pdf",
		MimeType:     "application/pdf",
		URL:          "/uploads/202612/report.pdf",
	})
	assert.False(t, pdfRes.IsImage)

	// Verify dynamic permission grant updates RBAC cache after invalidation.
	var opRole models.Role
	require.NoError(t, db.Preload("Permissions").Where("slug = ?", "operator").First(&opRole).Error)
	opUser := models.User{
		Name:     "Operator",
		Email:    "op-feature@example.com",
		Password: "hash",
		IsActive: true,
		Roles:    []models.Role{opRole},
	}
	require.NoError(t, db.Create(&opUser).Error)

	assert.False(t, rbac.HasPermission(&opUser, "media.view"))

	var mediaPerm models.Permission
	require.NoError(t, db.Where("code = ?", "media.view").First(&mediaPerm).Error)
	require.NoError(t, db.Model(&opRole).Association("Permissions").Append(&mediaPerm))
	services.InvalidateRBACCache()

	assert.True(t, rbac.HasPermission(&opUser, "media.view"))
}
