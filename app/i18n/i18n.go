package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"sync"

	contractshttp "github.com/goravel/framework/contracts/http"
)

const (
	DefaultLocale = "zh-CN"
	LocaleCookie  = "singleadmin_locale"
	LocaleCtxKey  = "_locale"
)

//go:embed locales/*/*.json
var localeFS embed.FS

var (
	once     sync.Once
	catalogs = map[string]map[string]string{}
)

func loadCatalogs() {
	once.Do(func() {
		_ = fs.WalkDir(localeFS, "locales", func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".json") {
				return nil
			}
			// Expected path: locales/<locale>/<feature>.json
			parts := strings.Split(path.Clean(p), "/")
			if len(parts) < 3 {
				return nil
			}
			localeCode := parts[1]
			feature := strings.TrimSuffix(d.Name(), ".json")

			raw, readErr := localeFS.ReadFile(p)
			if readErr != nil {
				return nil
			}
			var m map[string]string
			if jsonErr := json.Unmarshal(raw, &m); jsonErr != nil {
				return nil
			}
			if catalogs[localeCode] == nil {
				catalogs[localeCode] = make(map[string]string)
			}
			for k, v := range m {
				if strings.Contains(k, ".") {
					catalogs[localeCode][k] = v
				} else {
					catalogs[localeCode][feature+"."+k] = v
				}
			}
			return nil
		})
	})
}

// NormalizeLocale maps arbitrary cookie / Accept-Language values to a supported locale code.
func NormalizeLocale(raw string) string {
	v := strings.ToLower(strings.TrimSpace(raw))
	if strings.HasPrefix(v, "en") {
		return "en-US"
	}
	if strings.HasPrefix(v, "zh") {
		return "zh-CN"
	}
	return DefaultLocale
}

// LocaleFromContext retrieves the resolved locale for the current HTTP request.
func LocaleFromContext(ctx contractshttp.Context) string {
	if ctx == nil {
		return DefaultLocale
	}
	if v := ctx.Value(LocaleCtxKey); v != nil {
		if s, ok := v.(string); ok && s != "" {
			return s
		}
	}
	if cookie := ctx.Request().Cookie(LocaleCookie); cookie != "" {
		return NormalizeLocale(cookie)
	}
	if accept := ctx.Request().Header("Accept-Language"); accept != "" {
		return NormalizeLocale(accept)
	}
	return DefaultLocale
}

// T translates a message key for the given locale with optional {key} replacements.
func T(locale, key string, args ...map[string]any) string {
	loadCatalogs()
	norm := NormalizeLocale(locale)

	msg := ""
	if cat, ok := catalogs[norm]; ok {
		msg = cat[key]
	}
	if msg == "" {
		if fallback, ok := catalogs[DefaultLocale]; ok {
			msg = fallback[key]
		}
	}
	if msg == "" {
		return key
	}

	if len(args) > 0 && args[0] != nil {
		for k, v := range args[0] {
			msg = strings.ReplaceAll(msg, "{"+k+"}", fmt.Sprint(v))
		}
	}
	return msg
}

// TCtx translates a message key using the locale resolved from Goravel's http.Context.
func TCtx(ctx contractshttp.Context, key string, args ...map[string]any) string {
	return T(LocaleFromContext(ctx), key, args...)
}
