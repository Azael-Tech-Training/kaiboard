# Ticket: Performance and Scalability Considerations

## Type: grilling

## Status: resolved
## Blocked by: 08, 09

## Question

What performance targets and scalability considerations should Kaiboard's spec design for? Decide:

- **Scale**: single user testing their own typist, vs. multi-user from day one — what numbers are we designing for?
- **Latency targets**: acceptable time from URL submit to readable content (scraping + LLM round-trips)
- **Concurrency**: how many concurrent scrapes/LLM calls can run, and how are they queued/limited?
- **Caching**: what gets cached (scraped articles, LLM categorizations) and for how long
- **Hot paths**: which operations must be fast (loading a bookmark, typing session stats) vs. which may be slow (scraping)

## Answer

**Scale:** Small multi-user — up to ~50 active users, low-single-digit doing heavy pipeline work concurrently. Raw numbers are small; correctness under concurrency is what matters (idempotent scrape/transform, no shared mutable state).

**Concurrency:** Process-wide global semaphore — 2 concurrent scrapes + 2 concurrent LLM calls. Excess requests block briefly, then surface "busy, try again" (consistent with the hybrid error philosophy). No job queue.

**Latency targets:** <10s cold (click bookmark → typable, first chunk transformed) with a visible progress UI (scraping → validating → preparing first chunk). <1s warm (already-scraped bookmark). Chunk boundaries carry the brief "preparing next section" wait per strict on-demand.

**Caching:** Serve from the stored copy when present (<1s warm). Re-check the source URL at most once/day per bookmark (Colly HTTP cache, ~24h TTL); content-hash + `superseded_by` archive on change. LLM validation/categorization live in frontmatter and never re-run.

**Hot paths:**
- *Fast*: bookmark list + content load (filesystem + `index.json`), session start.
- *Typing stats*: client-side per-keystroke tracking (Zustand) with zero network on the keystroke path; 30s checkpoint upsert + final save on session end. Bounded loss ~30s.
- *Slow*: scraping, LLM validation, chunk transformation (bounded by the semaphore).

**Stats storage:** Postgres only — at design scale this is ~2-10 writes/sec, which Postgres handles trivially. One managed service on Railway; no Redis. The checkpoint pattern keeps a clean migration path to Redis later if scale ever warrants it.
