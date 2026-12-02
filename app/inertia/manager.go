package inertia

import (
	"context"
	"io/fs"
	stdhttp "net/http"
	"sync"

	contractshttp "github.com/goravel/framework/contracts/http"
	petaki "github.com/petaki/inertia-go"
)

const (
	// SessionFlashKey stores one-time flash notifications in session.
	SessionFlashKey = "_inertia_flash"
	// SessionErrorsKey stores validation error bags in session.
	SessionErrorsKey = "_inertia_errors"
	// ContextKey holds the enriched Go context carrying Inertia props.
	ContextKey = "_inertia_ctx"
)

// Config configures the Inertia manager.
type Config struct {
	URL             string
	RootTemplate    string
	IsDev           bool
	ViteDevURL      string
	ManifestPath    string
	Entry           string
	AppName         string
	AppEnv          string
}

var (
	mu            sync.RWMutex
	manager       *petaki.Inertia
	viteHelper    *Vite
	embeddedViews fs.FS
	embeddedBuild fs.FS
)

// SetEmbeddedFS registers go:embed filesystems for views and built frontend assets.
func SetEmbeddedFS(views fs.FS, build fs.FS) {
	mu.Lock()
	defer mu.Unlock()
	embeddedViews = views
	embeddedBuild = build
}

// BuildFS returns the embedded production build filesystem (public/build).
func BuildFS() fs.FS {
	mu.RLock()
	defer mu.RUnlock()
	return embeddedBuild
}

// Init initializes the global petaki/inertia-go instance and Vite asset resolver.
func Init(cfg Config) *petaki.Inertia {
	mu.Lock()
	defer mu.Unlock()

	viteHelper = NewVite(cfg.IsDev, cfg.ViteDevURL, cfg.ManifestPath, cfg.Entry, embeddedBuild)
	version := viteHelper.Version()

	var inst *petaki.Inertia
	if !cfg.IsDev && embeddedViews != nil {
		inst = petaki.New(cfg.URL, cfg.RootTemplate, version, embeddedViews)
	} else {
		inst = petaki.New(cfg.URL, cfg.RootTemplate, version)
	}

	inst.ShareViewData("viteTags", viteHelper.Tags())
	inst.ShareViewData("appName", cfg.AppName)
	inst.Share("app", map[string]any{
		"name": cfg.AppName,
		"env":  cfg.AppEnv,
	})

	manager = inst
	return inst
}

// Instance returns the initialized *petaki.Inertia instance.
func Instance() *petaki.Inertia {
	mu.RLock()
	defer mu.RUnlock()
	return manager
}

// SetContext stores an Inertia-enriched context.Context onto Goravel's http.Context.
func SetContext(ctx contractshttp.Context, goCtx context.Context) {
	ctx.WithValue(ContextKey, goCtx)
}

// GetContext retrieves the Inertia-enriched context.Context from Goravel's http.Context.
func GetContext(ctx contractshttp.Context) context.Context {
	if v := ctx.Value(ContextKey); v != nil {
		if goCtx, ok := v.(context.Context); ok {
			return goCtx
		}
	}
	return ctx.Request().Origin().Context()
}

// WithProp attaches a request-scoped Inertia prop to the current Goravel context.
func WithProp(ctx contractshttp.Context, key string, value any) {
	inst := Instance()
	if inst == nil {
		return
	}
	goCtx := inst.WithProp(GetContext(ctx), key, value)
	SetContext(ctx, goCtx)
}

// WithFlash attaches flash data to the current Goravel context.
func WithFlash(ctx contractshttp.Context, data map[string]any) {
	inst := Instance()
	if inst == nil {
		return
	}
	goCtx := inst.WithFlash(GetContext(ctx), data)
	SetContext(ctx, goCtx)
}

// WithError attaches a validation error key/value to the current Goravel context.
func WithError(ctx contractshttp.Context, key string, value any) {
	inst := Instance()
	if inst == nil {
		return
	}
	goCtx := inst.WithErrorProp(GetContext(ctx), key, value)
	SetContext(ctx, goCtx)
}

// Render returns a Goravel http.Response that renders the given Inertia component and props.
func Render(ctx contractshttp.Context, component string, props map[string]any) contractshttp.Response {
	return &inertiaResponse{
		ctx:       ctx,
		component: component,
		props:     props,
		status:    stdhttp.StatusOK,
	}
}

// RenderWithStatus renders an Inertia component with a custom HTTP status code (e.g. 403/404/500).
func RenderWithStatus(ctx contractshttp.Context, status int, component string, props map[string]any) contractshttp.Response {
	return &inertiaResponse{
		ctx:       ctx,
		component: component,
		props:     props,
		status:    status,
	}
}

// Location triggers a full client-side redirect (409 + X-Inertia-Location for XHR, 302 otherwise).
func Location(ctx contractshttp.Context, url string) contractshttp.Response {
	return &locationResponse{ctx: ctx, url: url}
}

// RedirectBackWithErrors flashes validation errors to session and redirects back with 303 See Other.
func RedirectBackWithErrors(ctx contractshttp.Context, errs map[string]string, bag ...string) contractshttp.Response {
	if ctx.Request().HasSession() {
		payload := map[string]any{}
		if len(bag) > 0 && bag[0] != "" {
			payload[bag[0]] = errs
		} else {
			for k, v := range errs {
				payload[k] = v
			}
		}
		ctx.Request().Session().Flash(SessionErrorsKey, payload)
	}
	target := ctx.Request().Header("Referer", "/")
	return ctx.Response().Redirect(stdhttp.StatusSeeOther, target)
}

// RedirectWithFlash flashes a notification message and redirects with 303 See Other.
func RedirectWithFlash(ctx contractshttp.Context, location, level, message string) contractshttp.Response {
	if ctx.Request().HasSession() {
		ctx.Request().Session().Flash(SessionFlashKey, map[string]any{
			level: message,
		})
	}
	return ctx.Response().Redirect(stdhttp.StatusSeeOther, location)
}

type inertiaResponse struct {
	ctx       contractshttp.Context
	component string
	props     map[string]any
	status    int
}

func (r *inertiaResponse) Render() error {
	inst := Instance()
	if inst == nil {
		return r.ctx.Response().String(stdhttp.StatusInternalServerError, "inertia manager not initialized").Render()
	}

	req := r.ctx.Request().Origin().WithContext(GetContext(r.ctx))
	w := r.ctx.Response().Writer()
	if r.status != 0 && r.status != stdhttp.StatusOK {
		w.WriteHeader(r.status)
	}
	return inst.Render(w, req, r.component, r.props)
}

type locationResponse struct {
	ctx contractshttp.Context
	url string
}

func (r *locationResponse) Render() error {
	inst := Instance()
	if inst == nil {
		return r.ctx.Response().Redirect(stdhttp.StatusFound, r.url).Render()
	}
	inst.Location(r.ctx.Response().Writer(), r.ctx.Request().Origin(), r.url)
	return nil
}
