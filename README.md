# Kaiboard

Kaiboard is a local-first touch typing & article-learning web app inspired by Keybr, built as a single-binary **Go + SSE + Vanilla ES6/CSS** application.

## Features

- **Keybr Touch Typing Practice**: Progressive 26-key unlock sequence (`E N I A R L ...`), phonetic word generation, live WPM/accuracy/streak metrics, strict error anchoring, interactive 5-row ANSI SVG keyboard, and Web Audio mechanical key clicks.
- **Real-Time SSE Sync**: Server-Sent Events (`/events`) keeping browser tabs synchronized.
- **Bookmarks, Checkpoints & Rabbit Holes** *(in active development)*: Paste any article URL to scrape, normalize into typable checkpoints by subtitles/sections, and dive into inline source links as gamified rabbit holes.

## Quick Start

```bash
# Build & run
go build -o bin/kaiboard ./cmd/server
./bin/kaiboard -port 8080 -dir ./data
```

Open `http://localhost:8080`.

## Architecture

- `cmd/server/main.go` — HTTP server, static UI serving, REST API, and SSE hub wiring
- `internal/hub/` — Real-time Server-Sent Events broadcast hub
- `internal/generator/` — Keybr phonetic/lexicon lesson generator
- `internal/store/` — Thread-safe JSON-persisted progress store
- `web/` — Vanilla HTML5, CSS custom properties, and ES6 frontend
- `docs/qa-scenarios.md` — Living Markdown QA acceptance scenarios
- `e2e/` — Playwright E2E test suite

## Verification

```bash
go test -count=1 ./...
npm run test:e2e
```
