# Kaiboard

Kaiboard is a local-first learning app. Paste an article URL, type through its Chunks, discuss what you learned in Teach Turns, and export the result as an Export Snapshot.

The current implementation is an Effect TS + Datastar + SQLite vertical slice. The Go+Gin+React tracer in `backend/` and `frontend/` is legacy and is not maintained.

## Run

```bash
npm install
npm run dev
```

Open `http://localhost:3000`. The app starts with an in-memory SQLite database by default in test mode; set `KAIBOARD_DB_PATH` to a file path for persistent data.

URL ingestion defaults to deterministic fixture HTML so the slice works offline. Set `KAIBOARD_SCRAPE_MODE=live` to fetch and extract real pages.

## Verification

```bash
npm run typecheck
npm run test:unit
npm run test:e2e
npm run check
```

QA scenarios are Markdown-first in `docs/qa-scenarios.md`; Playwright specs live in `e2e/` and reference the scenario IDs.

## Layout

- `src/domain.ts` — domain types and tagged errors
- `src/store.ts` — SQLite persistence
- `src/services.ts` — application services
- `src/http.ts` — request parsing and Datastar SSE helpers
- `src/views.ts` — all HTML rendering
- `src/routes.ts` — thin HTTP handlers
- `src/main.ts` — server wiring

See `AGENTS.md` and `CONTEXT.md` for agent rules and domain vocabulary.
