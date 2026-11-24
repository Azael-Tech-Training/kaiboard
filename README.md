# Kaiboard

Kaiboard is a local-first touch typing & web article-learning platform inspired by Keybr, built as a single-binary **Go (`net/http` + SSE) + Vanilla HTML5/CSS/ES6** application.

## Features

- **Keybr Touch Typing Practice**: Progressive 26-key unlock sequence (`E N I A R L ...`), phonetic word generation, live WPM/accuracy/streak metrics, strict error anchoring, interactive 5-row ANSI SVG keyboard, and Web Audio mechanical key clicks.
- **Bookmark Quests & HTML Scraper**: Paste any article URL (for example, `https://sockpuppet.org/blog/2026/08/20/stop-making-tuis/`) to scrape its HTML and normalize smart punctuation, em-dashes, and sidenotes into 100% typable ASCII prose.
- **Subtitle Checkpoints (Bonfire Stage Map)**: Splits articles into bite-sized playable checkpoints based on HTML headings (`h2`–`h5`), ornamental dividers (`<hr>`, `❦`), and bold lead-ins. Clearing a checkpoint lights its bonfire and awards 1–3 ★ ratings.
- **Rabbit Holes (Branching Side Quests)**: Extracts inline links/sources with exact character offsets. Typing past an anchor discovers the portal live (`+15 XP`), and diving into it scrapes the linked page into a `Depth + 1` child quest (`+50 XP`) with one-click breadcrumb surfacing.
- **Gamelogy Progression**: Explorer XP & Levels (`Novice Scribe` → `Keyboard Architect`), live keystroke Combo Multipliers (`x1`–`x4`), and unlockable Badges (`🔥 First Bonfire Lit`, `🐇 Down the Rabbit Hole`, `🎯 Sharpshooter`, `⚡ Velocity Surge`, `🏆 Lore Master`).
- **Real-Time SSE Sync**: Server-Sent Events (`/events`) keeping browser tabs synchronized.

## Quick Start

```bash
go build -o bin/kaiboard ./cmd/server
./bin/kaiboard -port 8080 -dir ./data
```

Open `http://localhost:8080`.

## Architecture

- `cmd/server/main.go` — HTTP server, static UI serving, REST API, and SSE hub wiring
- `internal/hub/` — Real-time Server-Sent Events broadcast hub
- `internal/generator/` — Keybr phonetic/lexicon lesson generator
- `internal/scraper/` — DOM HTML scraper (`golang.org/x/net/html`), ASCII normalizer, subtitle checkpoint splitter, and inline rabbit hole extractor
- `internal/store/` — Thread-safe JSON-persisted store for typing metrics, bookmark quests, checkpoints, rabbit hole breadcrumbs, and gamelogy XP/badges
- `web/` — Vanilla HTML5, modern CSS (`oklch`, logical properties), and ES6 frontend
- `docs/qa-scenarios.md` — Living Markdown QA acceptance scenarios
- `e2e/` — Playwright E2E test suite

## Verification

```bash
go test -count=1 ./...
npm run test:e2e
```
