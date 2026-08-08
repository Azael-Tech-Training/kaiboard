# Map: Kaiboard Spec

## Destination

A complete technical specification for Kaiboard - a web-based typing practice platform where users learn technical topics (compilers, distributed systems, JS bundlers, etc.) by typing along with scraped blog posts in a focused typing interface with progress tracking.

## Notes

- **Stack**: Go backend, React frontend
- **UI**: Focused typing interface (no split view)
- **Bookmarking**: Core - paste URL, app scrapes content
- **GitHub repos**: Out of scope for this effort
- **Live editor**: Out of scope for this effort
- **AI/ML pattern detection**: Nice-to-have, not for this spec
- **Platform**: Web only

## Decisions so far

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

_(none — the map's decisions are complete)_

## Out of scope

- GitHub repo learning (LLM-analyzed step-by-step + git history walkthrough) — future effort, not priority now
- Web project reverse engineering (analyze URLs to understand how tools work, research exposed code) — future effort, not priority now
- Live editor integration (split view, code execution) — future effort, not priority now