<div align="center">

# SingleAdmin

**开箱即用的现代单体通用后台管理面板 —— 基于 Go + Goravel + Inertia.js + Vue 3 + Tailwind CSS v4 + shadcn-vue，支持无 CGO 单文件二进制部署。**

[![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Vue 3](https://img.shields.io/badge/Vue-3.5-4FC08D?logo=vue.js&logoColor=white)](https://vuejs.org/)
[![Inertia.js](https://img.shields.io/badge/Inertia.js-v2-9553E9)](https://inertiajs.com/)
[![Tailwind CSS](https://img.shields.io/badge/Tailwind_CSS-v4-06B6D4?logo=tailwindcss&logoColor=white)](https://tailwindcss.com/)
[![License](https://img.shields.io/github/license/polibee/singleadmin)](./LICENSE)

[English](./README.md) | 简体中文

</div>

---

## 界面预览

### 中文界面（`zh-CN`）

| 仪表盘 | 用户管理（RBAC） |
| :---: | :---: |
| ![仪表盘](./docs/screenshots/zh/dashboard.png) | ![用户管理](./docs/screenshots/zh/users.png) |
| **媒体库** | **登录界面** |
| ![媒体库](./docs/screenshots/zh/media.png) | ![登录界面](./docs/screenshots/zh/login.png) |

<details>
<summary>查看英文界面截图（<code>en-US</code>）</summary>

| Dashboard | User Management (RBAC) |
| :---: | :---: |
| ![Dashboard (EN)](./docs/screenshots/en/dashboard.png) | ![Users (EN)](./docs/screenshots/en/users.png) |
| **Media Library** | **Sign In** |
| ![Media Library (EN)](./docs/screenshots/en/media.png) | ![Login (EN)](./docs/screenshots/en/login.png) |

</details>

---

## 核心特性

- **单文件极简交付（`go:embed` + `CGO_ENABLED=0`）**：开发态享受 Vite HMR 热更新，生产态将所有前端静态资源打包进单个跨平台 Go 可执行文件，拷贝即可运行。
- **零 API 胶水代码的现代单体架构**：基于 `petaki/inertia-go` + `@inertiajs/vue3`，路由、认证、权限与表单校验统一在后端完成，前端直接消费强类型 Props，大幅减少前后端联调成本。
- **零外部依赖起步，改 `.env` 平滑扩容**：
  - **多数据库支持**：默认内置纯 Go 无 CGO **SQLite（WAL 模式）**，修改 `.env` 即可无缝切换 **MySQL** 或 **PostgreSQL**。
  - **分布式集群支持**：默认使用本地文件 Session 与内存缓存；修改 `.env` 即可切换为 **Redis Session / 分布式缓存 / 分布式限流**，满足多副本水平扩容。
- **前后端完整国际化（`zh-CN` / `en-US`）**：按业务模块拆分的 JSON 多语言包（前端 `vue-i18n` + `import.meta.glob` 自动发现，后端 `app/i18n` 内嵌），侧边栏菜单、表单校验与提示语实时同步切换。
- **AI 协作友好**：内置 [AGENTS.md](./AGENTS.md) 与 `.agents/rules/project-standards.md`，让 AI 编程助手自动遵守项目架构约束与工程规范。

---

## 内置功能模块

| 模块分类 | 核心能力 |
| --- | --- |
| **仪表盘与交互体验** | 核心指标卡片、近 7 日趋势图表、多级递归折叠侧边栏、暗黑/浅色主题、`Ctrl+K` 全局命令面板、中英文一键切换 |
| **权限与用户管理（RBAC）** | 用户 CRUD、软删除回收站与一键恢复/彻底清除、批量操作、CSV 导出、角色管理、动态菜单与按钮级权限树（带缓存自动失效） |
| **安全与合规** | Session 认证、双提交 CSRF 防护、登录速率限制、**双因素认证（2FA / TOTP + 离线二维码扫码绑定）**、环境变量驱动的密码复杂度策略、敏感字段自动脱敏的操作审计日志、登录日志 |
| **运维与通用业务** | **媒体库**（文件上传、类 Fancybox 全屏图片灯箱：缩放/滚轮/旋转/拖拽平移/缩略图导航）、**数据字典管理**、**站内公告与顶栏未读通知铃铛**、**定时任务管理面板**（`robfig/cron` 可视化启停与立即执行）、**系统设置** |
| **开发者提效工具** | `artisan admin:init`（幂等建表与初始化）、`artisan ts:generate`（Go DTO 自动导出 TS 类型）、`artisan make:admin-module <Name>`（一键生成全栈 CRUD 模块）、`/healthz` 健康检查探针 |

---

## 技术栈

- **后端**：Go 1.25+、[Goravel](https://www.goravel.dev/) v1.18 (Gin)、[GORM](https://gorm.io/)、[petaki/inertia-go](https://github.com/petaki/inertia-go)、[robfig/cron](https://github.com/robfig/cron)、[go-redis](https://github.com/redis/go-redis)
- **前端**：Vue 3 (`<script setup lang="ts">`)、TypeScript、Inertia.js v2、Tailwind CSS v4、shadcn-vue (`reka-ui`)、TanStack Table、`vue-i18n`、`vue-sonner`、Lucide Icons

---

## 快速上手

### 环境要求

- **Go** 1.25+
- **Node.js** 22+（npm）

### 1. 克隆并初始化配置

```bash
git clone https://github.com/polibee/singleadmin.git
cd singleadmin
cp .env.example .env
```

### 2. 安装依赖并启动开发服务

```bash
go mod download
npm install

# 终端 1 — 启动 Go 后端（首次启动自动建表并初始化超管与基础菜单）
go run .

# 终端 2 — 启动 Vite 前端热更新服务
npm run dev
```

浏览器访问 `http://127.0.0.1:3000/admin/login`，使用 `.env` 中配置的默认超管账号登录：

- **邮箱**：`admin@example.com`
- **密码**：`password`

> 若本地安装了 [Task](https://taskfile.dev/)，可直接执行 `task setup && task dev`。

---

## 数据库与集群切换（`.env`）

### 切换数据库（`sqlite` | `mysql` | `postgres`）

```dotenv
# MySQL 示例
DB_CONNECTION=mysql
DB_HOST=127.0.0.1
DB_PORT=3306
DB_DATABASE=singleadmin
DB_USERNAME=root
DB_PASSWORD=secret

# PostgreSQL 示例
DB_CONNECTION=postgres
DB_HOST=127.0.0.1
DB_PORT=5432
DB_DATABASE=singleadmin
DB_USERNAME=postgres
DB_PASSWORD=secret
DB_SSLMODE=disable
```

### 开启 Redis 分布式 Session / 缓存 / 限流

```dotenv
SESSION_DRIVER=redis
CACHE_STORE=redis
RATE_LIMIT_DRIVER=redis
REDIS_HOST=127.0.0.1
REDIS_PORT=6379
REDIS_PASSWORD=
```

---

## 常用开发命令

```bash
# 一键生成新业务 CRUD 模块（Model + Resource + Controller + Vue 页面）
go run . artisan make:admin-module Product

# 将 Go DTO 结构体导出为 resources/js/types/generated.d.ts
go run . artisan ts:generate

# 手动执行建表与幂等种子数据初始化
go run . artisan admin:init

# 运行测试、代码规范与类型检查
go test ./app/... ./tests/feature/...
npm run lint
npm run typecheck
```

---

## 生产构建与部署

### 单文件二进制构建（无 CGO）

```bash
npm run build
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dist/singleadmin .
```

将 `dist/singleadmin` 与 `.env`（设置 `APP_ENV=production`）上传至服务器直接执行 `./singleadmin` 即可运行，数据库与上传媒体文件自动持久化在同级 `./storage/` 目录。

### Docker 部署

```bash
docker build -t singleadmin:latest .
docker run -d \
  -p 3000:3000 \
  -v $(pwd)/storage:/app/storage \
  --env-file .env \
  singleadmin:latest
```

---

## AI 编程协作规范

项目内置了完整的 AI 协作开发规范与防回归红线，详见 [AGENTS.md](./AGENTS.md)。

---

## 开源协议

基于 [MIT License](./LICENSE) 开源。
