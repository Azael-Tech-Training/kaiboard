# Ticket: Tech Stack Details

## Type: research

## Status: resolved

## Blocked by: (none)

## Question

What specific libraries and tools should Kaiboard use?

**Go Backend:**
- Web framework (Gin? Echo? Fiber?)
- Database driver (pgx? database/sql?)
- Scraping libraries (colly? goquery?)
- LLM integration (API client for OpenAI/Anthropic?)

**React Frontend:**
- Build tool (Vite? CRA? Next.js?)
- State management (Redux? Zustand? Context?)
- UI library (Material UI? Tailwind? Chakra?)
- Router (React Router? TanStack Router?)
- Code editor (Monaco? CodeMirror?)

**Infrastructure:**
- Database (PostgreSQL? SQLite?)
- Deployment (Docker? Kubernetes? Serverless?)
- CI/CD (GitHub Actions?)

## Answer

### Go Backend

- **Web framework**: **Gin** — 80k stars, fastest routing benchmarks, largest middleware ecosystem. Safe 5-year bet.
- **PostgreSQL driver**: **pgx** (native interface) — 35-63% better throughput than database/sql, built-in connection pooling (pgxpool), bulk insert via COPY.
- **Web scraping**: **Colly** — full crawler framework with async, rate limiting, caching. Uses goquery internally for HTML parsing.
- **LLM integration**: **Official vendor SDKs** — `openai/openai-go` and `anthropics/anthropic-sdk-go`. Direct, maintained, no heavyweight abstractions.

### React Frontend

- **Build tool**: **Vite** — 1-2s cold start, ~42KB bundle, sub-50ms HMR. 95% satisfaction rating.
- **State management**: **Zustand** — ~1.2KB gzipped, single `create()` call, no Provider boilerplate. 20M weekly downloads (surpassed Redux).
- **UI library**: **Tailwind CSS + shadcn/ui** — zero runtime, unlimited customization, owned copy-paste components.
- **Router**: **React Router v7** — 53.8M weekly downloads, easy migration from v6.
- **Code editor**: **CodeMirror 6** — ~50KB base (tree-shakable), first-class mobile support, best accessibility. No VS Code-grade IntelliSense, but sufficient for typing exercises.

### Infrastructure

- **Database**: PostgreSQL (via pgx)
- **Deployment**: Docker containers, hosted on Railway or Fly.io
- **CI/CD**: GitHub Actions