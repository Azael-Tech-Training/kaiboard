# Kaiboard agent guide

Kaiboard is a local-first web app for learning technical topics by typing through bookmarked articles and discussing them with a mentor. This project is an Effect TS + Datastar + SQLite vertical slice; the Go+Gin+React tracer under `backend/` and `frontend/` is legacy and is not the implementation target.

## Source of truth

- Domain vocabulary: `CONTEXT.md`
- Global agent rules: `/Users/galfan/.gemini/config/AGENTS.md`
- Stack rules: `/Users/galfan/.gemini/config/rules/stack-effect-datastar.md`
- E2E rules: `/Users/galfan/.gemini/config/rules/e2e-playwright-markdown.md`
- Verification rules: `/Users/galfan/.gemini/config/rules/verification-guardrails.md`
- Architecture rules: `/Users/galfan/.gemini/config/rules/codebase-architecture.md`
- QA scenarios: `docs/qa-scenarios.md`

## Architecture

- `src/domain.ts`: domain types and tagged errors.
- `src/store.ts`: SQLite persistence behind the `Store` service.
- `src/services.ts`: application services (ingest, typing, teach turns, export).
- `src/http.ts`: body parsing and Datastar SSE response helpers.
- `src/views.ts`: all HTML rendering; routes must not contain inline HTML.
- `src/routes.ts`: thin HTTP handlers that delegate to services.
- `src/main.ts`: layer wiring and server entry point.

Use Bookmark, Chunk, Typing Session, Teach Turn, Mentor Feedback, Similar Resource, Export Snapshot, and Vibe Committing vocabulary from `CONTEXT.md`. Do not rename these concepts to link, quiz, test, scoring, or recommendation.

## Datastar rules

- Serve the official browser bundle from `node_modules/@starfederation/datastar/dist/datastar.js` at `/static/datastar.js`.
- Use `datastar-merge-fragments` and `datastar-merge-signals` SSE events with `data: fragments ...`, `data: selector ...`, `data: mergeMode ...`, and `data: signals ...` lines.
- Keep state that the browser reacts to in Datastar signals; keep durable state in SQLite.
- Parse request bodies with `parseBodyParams`; it must support JSON and URL-encoded bodies, including Datastar signal envelopes.

## Verification

Run these before declaring work complete:

```bash
npm run typecheck
npm run test:unit
npm run test:e2e
npm run check
```

E2E tests must use native `test.step()` and carry a `QA-Scenario` annotation pointing to a scenario in `docs/qa-scenarios.md`. Reset application state through `POST /api/test/reset`; do not reach into SQLite from Playwright.

## Vibe committing

The user writes and commits every change. The agent may guide, explain, and question, but must not auto-commit or present itself as an autopilot.
