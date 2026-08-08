# Ticket: Error Handling and Edge Cases

## Type: grilling

## Status: resolved

## Blocked by: 02, 06, 07

## Question

How should Kaiboard handle errors and edge cases across the pipeline? Decide the behavior for each failure class:

- **LLM failures**: timeouts, malformed/invalid responses, refusal to validate, rate-limited keys
- **Scraping failures**: URL unreachable, paywalled/JS-only pages, non-tech content rejected, empty extraction
- **User-facing errors**: what the UI shows when a scrape/validation fails, retry affordances
- **Edge cases**: duplicate URLs, huge articles (size limits?), malformed markdown, content that fails validation

For each: what does the backend do, what does the user see, and what is retried automatically vs. surfaced?

## Answer

**Error philosophy (hybrid):** synchronous attempt with one automatic retry on transient failures (timeout, 5xx, rate limit), then a typed error with a manual retry button. No job queue in v1.

**LLM failures:**
- *Transient* → one automatic retry, then manual retry button.
- *Non-transient, validation tier* (indecision/error, not confident rejection) → bookmark marked "couldn't validate", raw defuddle markdown shown with a banner.
- *Non-transient, transformation tier* → one re-prompt retry, then save raw scraped markdown flagged "untransformed".
- Principle: always land on content — an enrichment failure never blocks typing.

**Scraping failures:**
- *Unreachable URL* (DNS/404/connection) → one retry, then "Couldn't reach this URL".
- *Empty extraction* after the fallback chain (site-specific → Readability → relaxed filters) → terminal "Couldn't extract content".
- *JS-only / paywalled pages* → unsupported in v1, message "This page loads its content with JavaScript and can't be read yet". Colly-only stack; no headless browser.

**Huge articles (chunked lazy transformation):**
- Articles are split into **structural chunks** (heading hierarchy as boundaries; fixed-size fallback for pathologically long or heading-less sections).
- An **index/dictionary** tracks each chunk: status (raw / transforming / transformed) + per-chunk typing progress.
- **Strict on-demand transformation**: advancing into a chunk triggers its transform; brief loading state at the boundary; transform failure falls back to the raw chunk (degraded path above).
- Hard cap ~1MB to reject pathological URLs outright.
- Note: refines the Content Pipeline's single-file storage → per-article chunk files + index.

**Edge cases:**
- *Duplicate URLs* → reuse existing article content, no re-scrape (confirms Content Pipeline dedup).
- *Malformed markdown* → not validated in v1; the renderer tolerates it, still typable.
- *Confident non-tech validation rejection* → soft flag: content is still stored and typable, flagged "not recognized as technical content"; user decides (no moderation, consistent with Content Sourcing).
