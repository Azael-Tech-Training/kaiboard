# Map: Kaiboard Spec

## Destination

A complete technical specification for Kaiboard **Objective 1 MVP — learning through writing** — a web-based platform where users learn technical topics (compilers, distributed systems, JS bundlers, etc.) by typing along with scraped blog posts, with progress tracking **and a /teach-style Q&A loop** (questions injected per chunk/section, retrieval of similar resources, exportable post output). Objective 2 (dev skills via sandbox/git-history, live code execution) is a future map, not this spec.

Source of truth for the destination: `RAW.md` (Objectives 1 & 2, shallow roadmap focusing delivery on Objective 1).

## Notes

- **Source**: `RAW.md` — Goals (practice typing, read through typing, learn something new), Features 1-4, Thoughts on vibe committing/mentoring, shallow roadmap, Layout.
- **This map = Phase 1 (Objective 1)**: `Write posts, ask questions about reading, research similar resources, post/export` — `/teach` is the explicit inspiration (`RAW.md:36,73,78`). Objective 2 (`.scratch/kaiboard/map.md` Out of scope) is deliberately deferred.
- **Stack**: Go backend, React frontend
- **UI**: Previously decided as focused typing (no split view) — now **reopened** by `RAW.md:86-87` (sessions + agent output + input + write + preview — 4-pane, opencode desktop / t3chat / cursor inspiration). Ticket 15 re-decides.
- **Bookmarking**: Core - paste URL, app scrapes content; enriched by async similar-resource search (Tavily/Brave ~$0.005, cached) and opt-in per-bookmark "Fetch discussions" (HN/Reddit) where decided (see tickets 12-13).
- **GitHub repos / Live editor / Sandbox**: Out of scope for this effort (Objective 2) — future map, not this spec.
- **AI/ML pattern detection** (struggle typing): Nice-to-have, not for this spec (`RAW.md:16`)
- **Books/PDFs/epub**: Not a priority (`RAW.md:25`)
- **Platform**: Web only
- **Skills for open tickets**: `/grilling` + `/domain-modeling` for grilling; `/research` for enrichment research; `/prototype` for layout/Q&A flow where noted.

## Decisions so far

- [**Comment and Similar-Resource Enrichment**](issues/13-comment-similar-resource-enrichment.md) ([research](enrichment-research.md)) — similar resources included async in MVP via Tavily `basic` (or Brave) ~$0.005/bookmark (1k free/mo), LLM rerank to 2–3 "Go deeper" cards, cached; link-only, "Save as bookmark" to scrape. Comment fetch (HN Algolia free/no-key via `hn.algolia.com/api` + items tree; Reddit `.json` unofficial ~1 req/2s, 500 comments + `more` pagination, ToS grey) deferred to opt-in per-bookmark "Fetch discussions" — not auto at ingest. Rustocean cut.
- [**Layout — 4-Pane vs Focused Typing**](issues/15-layout-4pane-vs-focused.md) — 4-pane chrome (Sessions 240px | Write 1fr | Preview 1fr | Agent 360px, all resizable/collapsible) wrapping focused typing as a mode that maximally expands Write while typing; live preview toggleable, responsive 4→1 column, prototype sketch included. Re-decides focused layout for Objective 1, no sandbox.
- [**Vibe Mentoring Interaction Model**](issues/14-vibe-mentoring-interaction.md) — mentor lives inside Teach Turns: hint→reveal, explains why, answers "why/challenge," never writes for the user. Teach-turn-scoped in Objective 1 (prose/ideas only, no code execution); clean seam to Objective 2 sandbox via a future `code turn` type. Locks `Vibe Committing` and `Vibe Mentoring` in `CONTEXT.md:33`.
- [**Q&A Teach Loop Design**](issues/12-qa-teach-loop.md) — chunk-bound teach turn: 2–3 LLM questions per chunk (recall/comprehension/connect) after typing, answered in own words, mentor hint→reveal, skip never blocks (`attempted` vs `mastered`). Similar resources as async "Go deeper" cards. Export Snapshot is a derived Markdown+frontmatter file. Adds `teach_turns` (Postgres) + chunk questions/resources on the filesystem index; REST endpoints for chunks/answers/reveal/export.
- **Content format is Markdown** — GFM tables, Mermaid diagrams, code blocks. LLM-native, clean export to HTML/PDF.
- **Tech stack details** — Go: Gin, pgx, Colly, official LLM SDKs. React: Vite, Zustand, Tailwind+shadcn/ui, React Router v7, CodeMirror 6. Infra: PostgreSQL, Docker, GitHub Actions.
- **UI Layout: Focused typing interface** — No split view. Formatted markdown while reading, typing mode when user starts. Per-character + per-topic stats. Content-driven exercises from real blog posts.
- **Content sourcing** — User-submitted URLs only. LLM validates content. If URL dies, keep last version as archived. LLM auto-categorizes topics.
- **Content pipeline** — Colly + go-defuddle for scraping. Two-tier LLM: GPT-4o-mini for validation/categorization, GPT-4o for transformation. Markdown files + YAML frontmatter storage.
- **Data model** — PostgreSQL for users/bookmarks/progress. Filesystem for article content. OAuth only (Google+GitHub). On-demand scraping. Track per-session and cumulative stats.
- **API design** — REST API with JSON:API format. JWT auth, per-user rate limiting, cursor-based pagination, OpenAPI docs, URL path versioning.
- **Deployment** — Railway (managed PostgreSQL, auto-deploy on push, preview deploys on PRs). GitHub Actions for CI/CD. Production only + preview deploys.
- **Error handling and edge cases** — Hybrid error philosophy (sync attempt + one auto-retry, then typed error + manual retry; no job queue). LLM/scrape failures degrade gracefully to raw content. Huge articles split into structural chunks with lazy on-demand transformation + index/dictionary of per-chunk status/progress (refines Content Pipeline's single-file storage). JS-only/paywalled unsupported in v1. Duplicate URLs reuse content. Confident non-tech rejection = soft flag, never blocked.
- **Performance and scalability** — Small multi-user (~50 active). Global semaphore: 2 concurrent scrapes + 2 LLM calls, excess = "busy" error. <10s cold / <1s warm with progress UI. Cache + daily re-validation (Colly ~24h TTL, frontmatter never re-run). Hot: content load + bookmark list (filesystem/index.json); stats tracked client-side per-keystroke, 30s checkpoint + final save. Stats in Postgres only (2-10 writes/sec), Redis deferred.

## Not yet specified

_(none — the map's decisions are complete for Objective 1 MVP. Remaining work is build, not wayfinding.)_

## Out of scope

- **Objective 2 — Dev skills via writing + sandbox/playground** (`RAW.md:69-71`): scope from scratch / snippets / file configs, user writes code in a sandbox, vibe committing/mentoring where AI mentors and user commits, publish AI output as README/post to site or GitHub. Future map, not this spec — out of scope here because Destination is Objective 1 MVP.
- GitHub repo learning (LLM-analyzed step-by-step + git history walkthrough + PRs/issues, port to another language) (`RAW.md:21-24`) — part of Objective 2, future map.
- Web project reverse engineering (analyze URLs to understand how tools work, research exposed code) — future effort, not priority now
- Live editor integration (split view, code execution, sandbox) (`RAW.md:69`) — part of Objective 2, future map. Ticket 15 only re-decides layout for Objective 1 (read/write/preview + agent pane), not code execution.
- Books / PDFs / epub (`RAW.md:25`) — not a priority, future effort.
- Typing struggle pattern detection via AI/ML (`RAW.md:16`) — nice-to-have, not for this spec.