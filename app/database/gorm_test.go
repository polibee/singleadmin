package database_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"goravel/app/database"
	"goravel/app/models"
	"goravel/app/query"
)

type sampleItem struct {
	models.BaseModel
	Name   string `gorm:"size:100;not null"`
	Status string `gorm:"size:32;default:active"`
}

type sampleResource struct {
	ID     uint   `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

func TestOpenSQLiteInMemoryAndPaginate(t *testing.T) {
	db, err := database.Open(database.Config{
		Connection: "sqlite",
		Database:   ":memory:",
		LogLevel:   "silent",
	})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&sampleItem{}))

	items := []sampleItem{
		{Name: "Alpha Widget", Status: "active"},
		{Name: "Beta Widget", Status: "inactive"},
		{Name: "Gamma Gadget", Status: "active"},
	}
	require.NoError(t, db.Create(&items).Error)

	res, err := query.Paginate(
		db,
		query.PageRequest{
			Page:    1,
			PerPage: 2,
			Search:  "Widget",
			SortBy:  "name",
			SortDir: "asc",
		},
		query.Options{
			AllowedSorts: map[string]string{"name": "name", "id": "id"},
			SearchCols:   []string{"name"},
		},
		func(m sampleItem) sampleResource {
			return sampleResource{ID: m.ID, Name: m.Name, Status: m.Status}
		},
	)
	require.NoError(t, err)
	assert.Equal(t, int64(2), res.Meta.Total)
	assert.Len(t, res.Data, 2)
	assert.Equal(t, "Alpha Widget", res.Data[0].Name)
	assert.Equal(t, "Beta Widget", res.Data[1].Name)
}
