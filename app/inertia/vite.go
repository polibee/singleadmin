package inertia

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"strings"
	"sync"
)

type viteManifestEntry struct {
	File    string   `json:"file"`
	CSS     []string `json:"css"`
	IsEntry bool     `json:"isEntry"`
	Src     string   `json:"src"`
}

// Vite resolves frontend script and style tags for both Dev (Vite HMR) and Prod (manifest + go:embed).
type Vite struct {
	isDev        bool
	devServerURL string
	manifestPath string
	entry        string
	buildFS      fs.FS

	mu       sync.RWMutex
	manifest map[string]viteManifestEntry
	version  string
}

// NewVite creates a Vite asset helper.
func NewVite(isDev bool, devServerURL, manifestPath, entry string, buildFS fs.FS) *Vite {
	v := &Vite{
		isDev:        isDev,
		devServerURL: strings.TrimRight(devServerURL, "/"),
		manifestPath: manifestPath,
		entry:        entry,
		buildFS:      buildFS,
	}
	if !isDev {
		_ = v.loadManifest()
	}
	return v
}

// Version returns the asset version hash (manifest SHA-256 in production, "dev" in local mode).
func (v *Vite) Version() string {
	if v.isDev {
		return "dev"
	}
	v.mu.RLock()
	ver := v.version
	v.mu.RUnlock()
	if ver != "" {
		return ver
	}
	_ = v.loadManifest()
	v.mu.RLock()
	defer v.mu.RUnlock()
	if v.version == "" {
		return "1"
	}
	return v.version
}

// Tags returns HTML tags to include Vite assets in the root template.
func (v *Vite) Tags() template.HTML {
	if v.isDev {
		return template.HTML(fmt.Sprintf(
			`<script type="module" src="%s/@vite/client"></script>`+"\n"+
				`<script type="module" src="%s/%s"></script>`,
			v.devServerURL, v.devServerURL, v.entry,
		))
	}

	v.mu.RLock()
	entry, ok := v.manifest[v.entry]
	v.mu.RUnlock()
	if !ok {
		if err := v.loadManifest(); err == nil {
			v.mu.RLock()
			entry, ok = v.manifest[v.entry]
			v.mu.RUnlock()
		}
	}
	if !ok {
		return template.HTML(`<!-- vite manifest entry not found: run npm run build -->`)
	}

	var sb strings.Builder
	for _, cssFile := range entry.CSS {
		fmt.Fprintf(&sb, `<link rel="stylesheet" href="/build/%s">`+"\n", cssFile)
	}
	fmt.Fprintf(&sb, `<script type="module" src="/build/%s"></script>`, entry.File)
	return template.HTML(sb.String())
}

func (v *Vite) loadManifest() error {
	var raw []byte
	var err error

	if v.buildFS != nil {
		raw, err = fs.ReadFile(v.buildFS, ".vite/manifest.json")
	}
	if len(raw) == 0 {
		raw, err = os.ReadFile(v.manifestPath)
	}
	if err != nil {
		return err
	}

	var parsed map[string]viteManifestEntry
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return err
	}

	sum := sha256.Sum256(raw)
	v.mu.Lock()
	v.manifest = parsed
	v.version = hex.EncodeToString(sum[:8])
	v.mu.Unlock()
	return nil
}
