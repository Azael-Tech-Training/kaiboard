# Kaiboard Agent Guide

Kaiboard is a local-first touch typing & web article practice platform inspired by Keybr, built on a **Go (`net/http` + SSE) + Vanilla HTML/CSS/ES6** single-binary stack.

## Architecture

- `cmd/server/main.go`: HTTP server entry point, embedded static UI with `?v=<version>` asset cache-busting, REST API, account-scoped SSE hub, `GET /health` (with build-stamped `version`), Google OAuth routes, and graceful `SIGTERM` shutdown.
- `internal/auth/`: Zero-dependency Google OAuth 2.0 + PKCE (`S256`) and HMAC-SHA256 signed `HttpOnly` session cookies (`kaiboard_session`).
- `internal/hub/`: Account-scoped real-time SSE hub (`GET /events`).
- `internal/generator/`: Keybr progressive letter-unlock phonetic word generator.
- `internal/scraper/`: HTML scraper, typable ASCII normalizer, subtitle/section checkpoint splitter, and inline link rabbit hole extractor.
- `internal/store/`: Thread-safe multi-account JSON-backed persistence (`accounts.json`, owner root `state.json` + `library/*.md` linked via `KAIBOARD_OWNER_EMAIL`, isolated `users/<id>/` for other accounts) with atomic writes (`durability.go`), startup snapshots (`snapshots/`), fail-fast loading, and deep-copied state snapshots (`cloneStateLocked()` — always return cloned maps/slices outside `s.mu`).
- `web/`: Vanilla HTML5 (`index.html`), CSS custom properties (`styles.css`), ES6 client (`app.js`), embedded via `web/embed.go`. Mobile viewports (`<= 768px`) lock into Bookmark-Only Mode (typing disabled).
- `infra/`: Pulumi TypeScript IaC for Coolify on `billar-vps-server` — read `infra/README.md` when changing deployment, Docker, storage mounts, or `.github/workflows/deploy.yml`.

## Verification

Run these before declaring work complete:

```bash
go test -race -count=1 ./...
go build -o bin/kaiboard ./cmd/server
npx playwright test
```

When touching `infra/`, also run `(cd infra && npm run typecheck)`.

E2E tests in `e2e/` use native `test.step()` and carry a `QA-Scenario` annotation pointing to `docs/qa-scenarios.md`. Playwright runs against an isolated port (`3100`, `reuseExistingServer: false`) to avoid collisions with local Docker services on `3000`. Reset state via `POST /api/test/reset` (`KAIBOARD_ENABLE_TEST_RESET=1`); auth E2E uses `POST /api/test/login` (`KAIBOARD_ENABLE_TEST_AUTH=1`). Both test endpoints return `404` in production.
