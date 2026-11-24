# Kaiboard Agent Guide

Kaiboard is a local-first touch typing & web article practice platform inspired by Keybr, built on a **Go (`net/http` + SSE) + Vanilla HTML/CSS/ES6** single-binary stack.

## Architecture

- `cmd/server/main.go`: HTTP server entry point, static file serving (`web/`), REST API, and SSE hub.
- `internal/hub/`: Real-time SSE hub (`GET /events`).
- `internal/generator/`: Keybr progressive letter-unlock phonetic word generator.
- `internal/scraper/`: HTML scraper, typable ASCII normalizer, subtitle/section checkpoint splitter, and inline link rabbit hole extractor.
- `internal/store/`: Thread-safe JSON-backed persistence for typing progress, bookmarks, checkpoints, rabbit holes, and gamelogy XP/combos.
- `web/`: Vanilla HTML5 (`index.html`), CSS custom properties (`styles.css`), and ES6 client (`app.js`).

## Verification

Run these before declaring work complete:

```bash
go test -count=1 ./...
go build -o bin/kaiboard ./cmd/server
npx playwright test
```

E2E tests in `e2e/` use native `test.step()` and carry a `QA-Scenario` annotation pointing to `docs/qa-scenarios.md`. Reset state in `test.beforeEach` via `POST /api/test/reset`.
