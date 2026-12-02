# SingleAdmin Workspace Rules

Follow all engineering rules and constraints defined in [AGENTS.md](../../AGENTS.md).

## Quick Checklist
1. **Inertia-first**: Use `inertia.Render`, `inertia.RedirectWithFlash`, `inertia.RedirectBackWithErrors`, and `@inertiajs/vue3` (`useForm`/`router`/`Link`). Do not add ad-hoc JSON CRUD APIs.
2. **DTO-only props**: Always map GORM models through `app/http/resources/*` before passing to Inertia. Never expose password hashes or 2FA secrets.
3. **Strict i18n**: Put all UI copy in `resources/js/locales/{zh-CN,en-US}/*.json` and backend messages in `app/i18n/locales/{zh-CN,en-US}/*.json`. Use underscores (not dots) for keys in `menu.json`.
4. **GORM safety**: Stay portable across SQLite/MySQL/PostgreSQL; use `db.Session(&gorm.Session{})` (never `nil`); always check `.Error` on writes.
5. **Known pitfalls**: Keep `resources/inertia/app.html` outside `resources/views/`, keep `<Toaster>` inside `<Teleport to="body">`, do not call `sess.Regenerate()` in login/logout, and keep `HTTP_REQUEST_TIMEOUT` >= 60s.
6. **Verify before done**: Run `go test ./app/... ./tests/feature/...`, `npm run lint`, and `npm run build`.
