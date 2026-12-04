# Kaiboard Agent Guide

Kaiboard is a local-first touch typing & web article practice platform inspired by Keybr, built on a **Go (`net/http` + SSE) + Vanilla HTML/CSS/ES6** single-binary stack.

## Architecture

- `cmd/server/main.go`: HTTP server entry point, embedded static UI serving, REST API, SSE hub, `GET /health` (with build-stamped `version`), and graceful `SIGTERM` shutdown.
- `internal/hub/`: Real-time SSE hub (`GET /events`).
- `internal/generator/`: Keybr progressive letter-unlock phonetic word generator.
- `internal/scraper/`: HTML scraper, typable ASCII normalizer, subtitle/section checkpoint splitter, and inline link rabbit hole extractor.
- `internal/store/`: Thread-safe JSON-backed persistence (`state.json` + `library/*.md`) using atomic writes (`durability.go`), startup snapshots (`snapshots/`), and fail-fast loading (refuses to overwrite corrupt state).
- `web/`: Vanilla HTML5 (`index.html`), CSS custom properties (`styles.css`), ES6 client (`app.js`), embedded into the binary via `web/embed.go`.
- `infra/`: Pulumi TypeScript IaC for Coolify on `billar-vps-server` — read `infra/README.md` when changing deployment, Docker, storage mounts, or `.github/workflows/deploy.yml`.

## Verification

Run these before declaring work complete:

```bash
go test -count=1 ./...
go build -o bin/kaiboard ./cmd/server
npx playwright test
```

When touching `infra/`, also run `(cd infra && npm run typecheck)`.

E2E tests in `e2e/` use native `test.step()` and carry a `QA-Scenario` annotation pointing to `docs/qa-scenarios.md`. Reset state in `test.beforeEach` via `POST /api/test/reset` (requires `KAIBOARD_ENABLE_TEST_RESET=1`, set in `playwright.config.ts`; returns `404` in production).
