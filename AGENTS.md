# AGENTS.md — AI Agent Rules & Engineering Guidelines

This document defines the mandatory architecture rules, coding conventions, and verification workflow for AI coding agents working on **SingleAdmin** (`go-singleadmin`).

---

## 1. Architecture Overview

SingleAdmin is a **Modern Monolith** general-purpose admin panel that compiles into a single CGO-free binary:

- **Backend**: Go 1.25+, Goravel v1.18.1 (Gin driver), GORM (`glebarez/sqlite` / MySQL / PostgreSQL via `.env`), `github.com/petaki/inertia-go`
- **Frontend**: Vue 3 (`<script setup lang="ts">`), TypeScript, Inertia.js v3 (`@inertiajs/vue3`), Tailwind CSS v4, shadcn-vue (`reka-ui`), `vue-i18n`, `vue-sonner`, Lucide icons
- **Single-Binary Packaging**: `embed.go` embeds `resources/inertia/app.html` and `public/build/*` via `go:embed`; development uses Vite HMR (`APP_ENV=local`), production serves embedded assets (`APP_ENV=production`).

### Directory Map

```text
app/
├── cache/              # MemoryStore & RedisStore (RBAC cache + rate limiting)
├── console/commands/   # Artisan CLI: admin:init, ts:generate, make:admin-module
├── database/           # GORM multi-driver init (SQLite WAL / MySQL / PostgreSQL)
├── http/
│   ├── controllers/admin/  # Inertia controllers (auth, users, roles, menus, etc.)
│   ├── middleware/         # RequestID, CSRF, Auth, Permission, RateLimit, AuditLog, Inertia
│   └── resources/          # Sanitized DTO structs exposed to frontend
├── i18n/               # Backend i18n loader + embedded locales/{zh-CN,en-US}/*.json
├── inertia/            # petaki/inertia-go wrapper, Vite manifest resolver, test helpers
├── models/             # GORM models (User, Role, Permission, Media, Setting, etc.)
├── query/              # Generic allow-listed Paginator (search/sort/filter)
├── security/           # RFC 6238 TOTP (2FA) & env-driven password complexity policy
├── services/           # AuthService, RBACService, SchedulerService (robfig/cron)
└── session/            # Custom Redis session driver for multi-replica clusters
resources/
├── inertia/app.html    # Inertia root template (NEVER move into resources/views/)
└── js/
    ├── components/     # ui/ (shadcn-vue) and admin/ (DataTable, ImageLightbox, etc.)
    ├── composables/    # useAuth, useI18n, useTheme
    ├── layouts/        # AdminLayout, AuthLayout
    ├── locales/        # Auto-discovered {zh-CN,en-US}/<module>.json
    ├── pages/          # Inertia Vue 3 pages (Auth/, Dashboard/, Users/, etc.)
    └── types/          # inertia.d.ts, generated.d.ts (from artisan ts:generate)
```

---

## 2. Non-Negotiable Constraints

### 2.1 Inertia-First Architecture (No Ad-Hoc REST APIs)
- **DO** render admin pages via `inertia.Render(ctx, "Module/Index", props)` and handle mutations via `inertia.RedirectWithFlash` or `inertia.RedirectBackWithErrors`.
- **DO** use `@inertiajs/vue3`'s `useForm`, `router`, and `<Link>` on the frontend.
- **DO NOT** build separate `/api/*` JSON CRUD endpoints for admin pages. Plain JSON responses are reserved strictly for binary uploads (`/admin/media/upload`) or inline setup helpers (`/admin/profile/2fa/setup`).

### 2.2 Strict DTO Sanitization
- **NEVER** pass raw GORM models (`models.User`, etc.) directly to `inertia.Render`.
- **ALWAYS** map models through `app/http/resources/*` DTOs so sensitive columns (`Password`, `TwoFactorSecret`, etc.) can never leak into HTML `data-page` payloads.
- After modifying DTO structs in `app/http/resources/`, regenerate frontend types with `go run . artisan ts:generate`.

### 2.3 Zero Hardcoded Copy (Strict i18n)
- **Frontend**: Every user-visible string MUST live in `resources/js/locales/zh-CN/<module>.json` and `resources/js/locales/en-US/<module>.json` (auto-loaded by `resources/js/i18n.ts` via `import.meta.glob`) and be accessed via `useI18n().t(...)`.
- **Backend**: Every flash message, validation error, and error page message MUST live in `app/i18n/locales/zh-CN/<module>.json` and `app/i18n/locales/en-US/<module>.json` and be accessed via `i18n.TCtx(ctx, "key")`.
- **Menu Key Rule**: In `locales/*/menu.json`, always replace dots with underscores (e.g. `dashboard_view`, `audit_logs_view`) because `vue-i18n` treats `.` as a nested object path separator.

### 2.4 Database Portability & GORM Safety
- **DO NOT** write SQLite-only SQL syntax in controllers or services. All queries must remain compatible with SQLite, MySQL, and PostgreSQL.
- **ALWAYS** use `db.Session(&gorm.Session{})` — **NEVER** `db.Session(nil)` (causes a nil-pointer panic in GORM).
- **ALWAYS** use `app/query.Paginate` with explicit `AllowedSorts` and `SearchCols` allow-lists to prevent SQL injection.
- **ALWAYS** check and handle `.Error` on GORM write operations (`Create`, `Update`, `Updates`, `Delete`).

### 2.5 Security, RBAC & Middleware
- Every admin route under `/admin` MUST be behind `middleware.Authenticate()` and `middleware.AuditLog()`, and every resource route MUST enforce `middleware.RequirePermission("<module>.<action>")`.
- Call `services.InvalidateRBACCache()` whenever roles, permissions, menus, or role-user assignments are mutated.
- Never disable `middleware.VerifyCsrfToken()` or `middleware.LoginRateLimit(...)`.
- When accepting TOTP 6-digit codes, always strip whitespace and hyphens before verification.

### 2.6 Framework & Library Pitfalls (Do Not Regress)
- **Goravel v1.18.1 Middleware**: `contractshttp.Middleware` is an interface requiring both `Handle(contractshttp.Context)` and `Signature() string`.
- **Inertia Root Template (v3)**: Keep `resources/inertia/app.html` outside `resources/views/` (Gin automatically parses `resources/views/`). Inertia v3 requires `<script data-page="app" type="application/json">{{ marshal .page }}</script>` followed by `<div id="app"></div>` (and `<title data-inertia>` in `<head>`).
- **Session Stability**: Do NOT call `sess.Regenerate()` in `Login`/`Logout` after `StartSession()` has already issued the session cookie.
- **Toast Overlay**: Keep `import 'vue-sonner/style.css'` in `resources/js/app.ts` and render `<Toaster>` inside `<Teleport to="body">` so toasts never distort the sidebar layout.
- **HTTP Request Timeout**: Keep `HTTP_REQUEST_TIMEOUT` configurable via `.env` (default `60` seconds in `config/http.go`); never revert it to 3 seconds.

---

## 3. Scaffolding & Common Commands

```bash
# Scaffold a full-stack CRUD module (Model + Resource + Controller + Vue page)
go run . artisan make:admin-module Product

# Regenerate TypeScript types from Go DTOs
go run . artisan ts:generate

# Run migrations and idempotent RBAC/super-admin seeder
go run . artisan admin:init
```

---

## 4. Mandatory Verification Before Completing Changes

Run all relevant checks before finishing any task:

```bash
# 1. Backend unit & feature tests
go test ./app/... ./tests/feature/...

# 2. Frontend lint & typecheck + production bundle
npm run lint
npm run build

# 3. Single-file CGO-free binary build
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dist/go-singleadmin .
```

Never commit `.env`, `storage/`, `dist/`, `tmp/`, `node_modules/`, or `*.db` files.
