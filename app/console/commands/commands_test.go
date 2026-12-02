package commands_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"goravel/app/console/commands"
	"goravel/app/http/resources"
)

func TestGenerateTSDefinitions(t *testing.T) {
	out := commands.GenerateTSDefinitions(resources.UserResource{}, resources.RoleSummary{})
	assert.Contains(t, out, "export interface UserResource {")
	assert.Contains(t, out, "  id: number")
	assert.Contains(t, out, "  email: string")
	assert.Contains(t, out, "  roles: RoleSummary[]")
	assert.Contains(t, out, "  last_login_at: string | null")
	assert.NotContains(t, out, "password")
}

func TestScaffoldAdminModule(t *testing.T) {
	tmpDir := t.TempDir()
	files, err := commands.ScaffoldAdminModule(tmpDir, "Product")
	require.NoError(t, err)
	assert.Len(t, files, 4)

	expected := []string{
		filepath.Join(tmpDir, "app", "models", "product.go"),
		filepath.Join(tmpDir, "app", "http", "resources", "product.go"),
		filepath.Join(tmpDir, "app", "http", "controllers", "admin", "product_controller.go"),
		filepath.Join(tmpDir, "resources", "js", "pages", "Products", "Index.vue"),
	}
	for _, path := range expected {
		_, statErr := os.Stat(path)
		assert.NoError(t, statErr, "expected scaffolded file %s", path)
	}
}
