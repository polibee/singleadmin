package inertia_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"goravel/app/inertia"
)

func TestInertiaRenderAndAssertHelper(t *testing.T) {
	views := fstest.MapFS{
		"resources/inertia/app.html": &fstest.MapFile{
			Data: []byte(`<!DOCTYPE html><html><head>{{ .viteTags }}</head><body><div id="app" data-page="{{ marshal .page }}"></div></body></html>`),
		},
	}
	build := fstest.MapFS{
		".vite/manifest.json": &fstest.MapFile{
			Data: []byte(`{"resources/js/app.ts":{"file":"assets/app-abc123.js","css":["assets/app-abc123.css"],"isEntry":true}}`),
		},
	}

	inertia.SetEmbeddedFS(views, build)
	inst := inertia.Init(inertia.Config{
		URL:          "http://127.0.0.1:3000",
		RootTemplate: "resources/inertia/app.html",
		IsDev:        false,
		Entry:        "resources/js/app.ts",
		AppName:      "Go SingleAdmin",
		AppEnv:       "production",
	})

	// 1. Verify X-Inertia JSON response with AssertInertia helper.
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Inertia", "true")
	rec := httptest.NewRecorder()

	err := inst.Render(rec, req, "Welcome", map[string]any{
		"dbDriver": "sqlite",
	})
	require.NoError(t, err)

	inertia.AssertInertia(t, rec).
		Component("Welcome").
		Has("app").
		Where("dbDriver", "sqlite")

	// 2. Verify full HTML response includes manifest JS & CSS tags.
	htmlReq := httptest.NewRequest(http.MethodGet, "/", nil)
	htmlRec := httptest.NewRecorder()
	require.NoError(t, inst.Render(htmlRec, htmlReq, "Welcome", map[string]any{}))
	assert.Contains(t, htmlRec.Body.String(), `/build/assets/app-abc123.js`)
	assert.Contains(t, htmlRec.Body.String(), `/build/assets/app-abc123.css`)
	assert.Contains(t, htmlRec.Body.String(), `id="app" data-page="`)
	assert.Contains(t, htmlRec.Body.String(), `Welcome`)
}
