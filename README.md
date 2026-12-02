<div align="center">

# SingleAdmin

**Out-of-the-box Modern Monolith Admin Panel built with Go, Goravel, Inertia.js, Vue 3, Tailwind CSS v4 & shadcn-vue — compiled into a single CGO-free binary.**

[![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Vue 3](https://img.shields.io/badge/Vue-3.5-4FC08D?logo=vue.js&logoColor=white)](https://vuejs.org/)
[![Inertia.js](https://img.shields.io/badge/Inertia.js-v2-9553E9)](https://inertiajs.com/)
[![Tailwind CSS](https://img.shields.io/badge/Tailwind_CSS-v4-06B6D4?logo=tailwindcss&logoColor=white)](https://tailwindcss.com/)
[![License](https://img.shields.io/github/license/polibee/singleadmin)](./LICENSE)

English | [简体中文](./README_zh.md)

</div>

---

## Screenshots

### English UI (`en-US`)

| Dashboard | User Management (RBAC) |
| :---: | :---: |
| ![Dashboard (EN)](./docs/screenshots/en/dashboard.png) | ![Users (EN)](./docs/screenshots/en/users.png) |
| **Media Library** | **Sign In** |
| ![Media Library (EN)](./docs/screenshots/en/media.png) | ![Login (EN)](./docs/screenshots/en/login.png) |

<details>
<summary>View Chinese UI Screenshots (<code>zh-CN</code>)</summary>

| 仪表盘 | 用户管理（RBAC） |
| :---: | :---: |
| ![Dashboard (ZH)](./docs/screenshots/zh/dashboard.png) | ![Users (ZH)](./docs/screenshots/zh/users.png) |
| **媒体库** | **登录界面** |
| ![Media Library (ZH)](./docs/screenshots/zh/media.png) | ![Login (ZH)](./docs/screenshots/zh/login.png) |

</details>

---

## Highlights

- **Single-Binary Delivery (`go:embed` + `CGO_ENABLED=0`)**: Enjoy Vite HMR during development and embed all compiled frontend assets into a single cross-platform Go executable for production.
- **Zero-Glue Modern Monolith**: Powered by `petaki/inertia-go` + `@inertiajs/vue3`. Routing, authentication, RBAC, and validation live on the Go backend while Vue 3 consumes strongly-typed props directly — no separate REST/GraphQL boilerplate required.
- **Zero-Dependency Start, Seamless Scale-Up (`.env`-driven)**:
  - **Database**: Starts immediately with pure-Go CGO-free **SQLite (WAL mode)**; switch to **MySQL** or **PostgreSQL** via `.env` with zero code changes.
  - **Session, Cache & Rate Limiting**: Defaults to local file session & in-memory cache; switch to **Redis** via `.env` for multi-replica horizontal scaling.
- **Full-Stack i18n (`zh-CN` / `en-US`)**: Per-feature JSON translation bundles on both frontend (`vue-i18n` with Vite `import.meta.glob` auto-discovery) and backend (`app/i18n`), synchronized live across menus, forms, and flash messages.
- **AI-Friendly Codebase**: Includes [AGENTS.md](./AGENTS.md) and `.agents/rules/project-standards.md` so AI coding assistants follow the project's architecture and conventions out of the box.

---

## Built-in Modules

| Category | Features |
| --- | --- |
| **Dashboard & UX** | KPI cards, 7-day trend visualization, recursive multi-level collapsible sidebar, dark/light theme, `Ctrl+K` global command palette, bilingual switcher |
| **Access Control (RBAC)** | Users CRUD, soft-delete trash bin & one-click restore / force delete, batch actions, CSV export, Roles & dynamic Permission/Menu tree with cached checks |
| **Security & Compliance** | Session auth, double-submit CSRF protection, login rate limiting, **2FA / TOTP** (RFC 6238 + scannable QR code), configurable password complexity policy, sanitized Audit Logs, Login Logs |
| **Operations & Content** | **Media Library** (upload, preview, Fancybox-style fullscreen lightbox with zoom/rotate/pan/thumbnails), **Data Dictionaries**, **Announcements & Notification Bell**, **Cron Jobs UI** (`robfig/cron` with live toggle & manual trigger), **System Settings** |
| **Developer Experience** | `artisan admin:init`, `artisan ts:generate` (Go DTO → TypeScript), `artisan make:admin-module <Name>` (full-stack CRUD scaffolder), `/healthz` health probe |

---

## Tech Stack

- **Backend**: Go 1.25+, [Goravel](https://www.goravel.dev/) v1.18 (Gin), [GORM](https://gorm.io/), [petaki/inertia-go](https://github.com/petaki/inertia-go), [robfig/cron](https://github.com/robfig/cron), [go-redis](https://github.com/redis/go-redis)
- **Frontend**: Vue 3 (`<script setup lang="ts">`), TypeScript, Inertia.js v2, Tailwind CSS v4, shadcn-vue (`reka-ui`), TanStack Table, `vue-i18n`, `vue-sonner`, Lucide Icons

---

## Quick Start

### Prerequisites

- **Go** 1.25+
- **Node.js** 22+ (npm)

### 1. Clone & Configure

```bash
git clone https://github.com/polibee/singleadmin.git
cd singleadmin
cp .env.example .env
```

### 2. Install Dependencies & Run in Development

```bash
go mod download
npm install

# Terminal 1 — Go backend (auto-migrates SQLite & seeds super admin on first boot)
go run .

# Terminal 2 — Vite dev server with HMR
npm run dev
```

Visit `http://127.0.0.1:3000/admin/login` and sign in with the default seeded super admin (configured in `.env`):

- **Email**: `admin@example.com`
- **Password**: `password`

> If [Task](https://taskfile.dev/) is installed, you can run `task setup && task dev`.

---

## Database & Cluster Configuration (`.env`)

### Switch Database (`sqlite` | `mysql` | `postgres`)

```dotenv
# MySQL
DB_CONNECTION=mysql
DB_HOST=127.0.0.1
DB_PORT=3306
DB_DATABASE=singleadmin
DB_USERNAME=root
DB_PASSWORD=secret

# PostgreSQL
DB_CONNECTION=postgres
DB_HOST=127.0.0.1
DB_PORT=5432
DB_DATABASE=singleadmin
DB_USERNAME=postgres
DB_PASSWORD=secret
DB_SSLMODE=disable
```

### Enable Redis for Multi-Replica Deployments

```dotenv
SESSION_DRIVER=redis
CACHE_STORE=redis
RATE_LIMIT_DRIVER=redis
REDIS_HOST=127.0.0.1
REDIS_PORT=6379
REDIS_PASSWORD=
```

---

## Developer CLI Commands

```bash
# Generate a new full-stack CRUD module (Model + Resource + Controller + Vue page)
go run . artisan make:admin-module Product

# Export Go DTO structs to resources/js/types/generated.d.ts
go run . artisan ts:generate

# Run migrations and idempotent RBAC/super-admin seeding
go run . artisan admin:init

# Run tests, linter, and typecheck
go test ./app/... ./tests/feature/...
npm run lint
npm run typecheck
```

---

## Production Build & Deployment

### Single-Binary Build (CGO-Free)

```bash
npm run build
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dist/singleadmin .
```

Copy `dist/singleadmin` and `.env` (with `APP_ENV=production`) to your server and run `./singleadmin`. SQLite files and uploaded media are stored under `./storage/`.

### Docker

```bash
docker build -t singleadmin:latest .
docker run -d \
  -p 3000:3000 \
  -v $(pwd)/storage:/app/storage \
  --env-file .env \
  singleadmin:latest
```

---

## AI Coding Guidelines

If you use AI coding agents (Antigravity, Claude Code, Cursor, Codex, Copilot) on this repository, see [AGENTS.md](./AGENTS.md) for the complete architecture constraints and verification workflow.

---

## License

Released under the [MIT License](./LICENSE).
