# Ticket: Comment and Similar-Resource Enrichment

## Type: research

## Status: resolved

## Blocked by:

## Question

`RAW.md:19-20` proposes enriching a bookmarked post with (a) public comments (HN, reddit, rustocean, other platforms) and (b) research for similar content on the public web to use in the platform.

`Content Sourcing and Curation:resolved` chose user-submitted URLs only, LLM validates, no community/curated library. This ticket researches whether/ how to add enrichment without breaking that decision:

- **Comment sources**: which platforms expose usable APIs (HN Algolia, Reddit JSON, etc.), ToS/rate limits, what "verify if we can check comments" (`RAW.md:19`) actually allows, and how to link a source URL to its discussion threads (URL → search → thread matching).
- **Similar-resource research**: which search/retrieval mechanism (search API, LLM browsing, curated index) can find public similar content reliably — precision, dedup, licensing (can we scrape/transform it the same way as bookmarks, or only link?).
- **Pipeline fit**: where this runs (at bookmark time vs. on-demand), cost/latency impact on `Content Pipeline Architecture`, and whether it is opt-in per bookmark or automatic.
- **Quality**: spam/filtering, comment selection (top threads vs. all), and how enrichment interacts with validation/categorization already decided.

Use `/research` (AFK). Cite primary sources with dates (API docs, ToS, pricing). Output a short markdown brief linked from the ticket, with a recommendation: include in Objective 1 MVP, defer, or cut — and what `Content Pipeline` / `Content Sourcing` would change if included.

Blocked by: none — can run in parallel with the teach-loop grilling (ticket 12). If included, it will inform ticket 12's "similar resources" shape.

## Answer

Resolved as research — full brief is the linked asset: **enrichment-research.md** (`../enrichment-research.md`, written 2026-08-27, primary sources cited with dates).

**Gist:**

- **Similar-resource research — Include in MVP (async, ~$0.005/bookmark).** Either Tavily Search `basic` (1 credit, cleaned RAG snippets, 1k free/mo, then $0.008/credit) or Brave Search API ($5/1k, $5 free credit/mo) — both ~$5/1k. Prefers Tavily for MVP (cleaner snippets out-of-the-box). Runs async after chunk transform, LLM reranks to 2–3 links, cached by `content_hash`, rendered as "Go deeper" cards + optional question resource_hint; no scrape into new bookmark unless user clicks "Save as bookmark." At 50×10 bookmarks/mo → ~$3–5/mo extra. Failure omits cards, doesn't block typing/questions.

- **Comment enrichment (HN/reddit/rustocean) — Defer to opt-in per bookmark, not auto.** HN Algolia is free/no-key (`hn.algolia.com/api`, search + `/items/:id` for full tree, ~10k req/hr courtesy) and URL→thread via search+fetch works. Reddit `.json` is free but **unofficial** — ~1 req/2s unauth (proper User-Agent), 500 top comments + `more` pagination, greets 429 quickly; official API is paid ($0.24/1k). Auto-fetching every bookmark on ingest is not ToS-safe. Ship as manual "Fetch discussions" button (HN + optional Reddit) that caches `discussion_links` per bookmark; rustocean/niche (no API, scraping only) is cut for MVP.

- **Pipeline delta:** New async step `FindSimilarResources` after `GenerateQuestions` (already modeled in ticket 12); FS index gains `similar_resources` per chunk (already in ticket 12's model — this ticket confirms it). Comment fetch, when added later, is an on-demand `POST /bookmarks/:id/fetch-discussions`, not an ingest step; `Content Sourcing:resolved` ("user-submitted URLs only") stays intact because enrichment is links, not bookmarks.

**For the map/sibling:** fixes the cost delta (similar resources) and scope boundary (comments deferred) that the map's Not yet specified called out.
