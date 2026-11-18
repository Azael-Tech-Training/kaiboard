# Enrichment Research: Comments + Similar Resources (Ticket 13)

**Date:** 2026-08-27 · **Sources checked:** hn.algolia.com/api, Reddit public JSON docs, Tavily docs, Brave Search API docs — all cited with dates.

## Decision summary

| Enrichment | Verdict for Objective 1 MVP | Why |
|---|---|---|
| **Similar-resource research** | **Include** (async, cached, cheap) | Reliable APIs, clear pricing, fits pipeline as non-blocking step after transform; core to ticket 12's "Go deeper" cards. |
| **Comment enrichment (HN/Reddit)** | **Defer — opt-in per bookmark after MVP** | HN is free & clean, Reddit JSON is unofficial & rate-limited; both add ToS/quality overhead. Ship as manual "Fetch discussions" button, not auto. Rustocean / other niche platforms are scraping-only — cut for MVP. |

---

## 1. Comment sources

### Hacker News — Algolia Search API

- **Endpoints (checked 2026-08-27):** `GET https://hn.algolia.com/api/v1/search` (by relevance) and `/search_by_date` (by recency), plus `GET /api/v1/items/:id` for full nested thread. Docs at https://hn.algolia.com/api.
- **Auth/cost:** **No key, no auth, free.** Unofficial courtesy limit ~10k req/hr/IP, `hitsPerPage` max 1000. Source: hn.algolia.com/api + DEV Community 2026-06-01.
- **Query model:** `query`, `tags` (`story`, `comment`, `front_page`, `author_X`, `story_X`), `numericFilters` (`points`, `num_comments`, `created_at_i`), `page`. Example: stories for a URL → `search?query=bar&restrictSearchableAttributes=url` then `items/:id` for tree.
- **URL → thread matching:** Two-step — search by `url` to find `objectID`(s), then fetch thread via `/items/:id` (returns whole `children` tree in one call). Works reliably; no crawling per-comment like Firebase API.
- **ToS: OK.** Public search index, no scraping needed, attribution via link. No rate surprises at Kaiboard scale (~1 search + 1 thread per bookmark).

### Reddit — public `.json` endpoint (unofficial)

- **Endpoint:** Append `.json` to any public URL — e.g. `https://www.reddit.com/r/rust/comments/<id>.json` returns post + nested comments. No OAuth needed. Docs are community, not official: https://github.com/Pyprohly/reddit-api-doc-notes (comment_tree.rst).
- **Auth/cost:** **Free but unofficial.** Not the paid OAuth API ($0.24/1k req since 2023). Community guidance: ~1 req / 2s unauthenticated with proper `User-Agent` ("script:kaiboard:v1 (by /u/…)"), yields ~1.8k req/hr; authenticated OAuth gives ~60–100 req/min but still billed via official API. Source: r/redditdev threads 2024-08-27, Clura 2026-06-22.
- **Limits:** Response gives up to 500 top-level comments; `more` objects require extra `/api/morechildren` calls. Must handle truncation (`limit`, `after` pagination). Rate breach → 429 for minutes, not ban, but scraping at global scale would hit the 1/2s budget quickly.
- **ToS risk:** This is the documented "undocumented" JSON layer Reddit has not closed, but could deprecate without notice (Pushshift was killed). Official guidance is to use OAuth/PRAW. For Kaiboard's ~50 users pasting a few URLs/day, occasional on-demand fetches stay well under the courtesy budget — but **auto-fetching for every bookmark at ingest is not defensible**.
- **URL → thread matching:** Search is via Reddit search (`/search.json?q=url:<encoded-url>`) but noisy; better is title-based search + rerank. Precision is lower than HN.

### Rustocean / other niche (rust-lang forums, lobste.rs)

- No public search API atHN/Reddit scale. Would require per-site scraping (Colly) — out of scope for MVP. Cut.

### Verdict on comments

- **HN:** technically trivial and free — include as **optional** source.
- **Reddit:** workable for opt-in fetches, not for automatic pipeline. ToS grey — don't build default dependency on unofficial endpoint.
- **Recommendation:** Don't auto-enrich. Add a per-bookmark "Fetch discussions" affordance (HN + optional Reddit) that calls Algolia / `.json` on demand, caches results per bookmark/chunk, and surfaces top 2–3 threads as links (title + score + snippet), not full comment inline. This keeps `Content Sourcing:resolved` ("user-submitted URLs only") intact — comments are links, not new bookmarks.

---

## 2. Similar-resource research

### Options compared

| API | What it is | Pricing (checked 2026-08-27) | Free tier | Cost per search (basic) | Note |
|---|---|---|---|---|---|
| **Tavily Search** | AI-optimized search + extraction+RAG snippets, built for agents | Free 1,000 credits/mo, then $0.008/credit pay-as-you-go; plans $30/4k credits ($0.0075) down to $500/100k ($0.005) | 1k credits, no card | 1 credit (~$0.005–0.008) for `basic` / 2 credits for `advanced` | Returns cleaned `content` chunks (up to 3×500 chars per source), ready for LLM rerank. Docs: docs.tavily.com. |
| **Brave Search API** | Independent web index (not Google reseller), raw JSON results | $5 / 1,000 req, $5 free credit/mo (~1k req) — card required | $5 credit (~1k req) | $0.005 per req | Raw URLs + snippets, no AI cleaning; you add your own LLM rerank. Docs: api-dashboard.search.brave.com. |
| Serper/SerpAPI, Exa, Perplexity | Google SERP wrappers or semantic search | $5–15 / 1k | varies | similar | Serper cheapest but raw HTML; Exa more semantic but less consistent (anecdotal). |

Source: Tavily docs, tavily.com/pricing (verified 2026-08-27); Brave api-dashboard pricing (2026), AIdiscoverr 2026-01-24, webscraping.cc 2026-07.

### Precision / dedup / licensing

- **Precision:** Both APIs return ranked web results — title/url/snippet + optional extracted content. A second LLM rerank step (mini, ~1k tokens) over title+snippet+chunk topics selects 2–3 best, deduping source URL vs `source_url`. Works well for tech topics (unlike comments, where matching is by exact URL).
- **Dedup:** trivial — exclude `source_url` from search via `exclude_domains` (Tavily) or post-filter.
- **Licensing:** **Link only, don't scrape into new bookmark automatically.** Scraping a similar resource without user opt-in would re-enter the validation/transform pipeline unrequested and risk copyright overreach. UI: "Save as bookmark" button that then runs the normal Colly+defuddle pipeline — user's choice, same as pasting the URL themselves.

### Pipeline fit

- **When:** **Async after transform**, exactly as ticket 12 specified — fire Tavily/Brave `search` with `{title + chunk topics + 2–3 keywords}`; LLM rerank to 2–3 links; write to `similar_resources` on the FS index (`per bookmark/chunk`). Non-blocking — typing can start immediately.
- **Cost/latency:** One `basic` search per bookmark (≈$0.005–0.008) + one mini rerank (~$0.001). At 50 users × 10 bookmarks/mo = 500 bookmarks → ~$3–5/mo extra. Latency ~1–2s for search + rerank, but off hot path (progress UI not blocked). Cache by `content_hash`.
- **Automatic vs opt-in:** **Automatic but cheap and skippable.** Since cost is negligible and the "Go deeper" cards are core to the teach loop (ticket 12 Q3 "connect"), running it for every bookmark is justified. But the user never waits — result appears as footer cards when ready, or not at all if search fails.

---

## 3. Quality & interaction with validation

- **Spam/filtering:** Search APIs already rank by relevance/quality; rerank prompt asks for "authoritative, non-SEO-spam, distinct from source." For comments, selection is by `points`>threshold + `num_comments`>5, taking top 1–2 threads only.
- **Comments vs validation:** Comments are *not* re-validated as new content (they are links only). Only if user clicks "Save as bookmark" does the resource enter the existing LLM validation flow.
- **Failure mode:** If enrichment fails (search 429, HN no thread found, Reddit 429), degrade gracefully — omit cards; questions still work (resource_hint just omitted). No user-facing error.

---

## 4. What changes if included

**If similar resources are included (recommended):**
- Content Pipeline: new step `FindSimilarResources` after `GenerateQuestions` (async, uses Tavily `basic` or Brave Search, then mini rerank). Cached by `content_hash`.
- FS index: per-bookmark `similar_resources: [{url,title,source,reason}]` per chunk (already in ticket 12's model — this ticket confirms it).
- No change to `Content Sourcing:resolved` ownership — links, not bookmarks — so DB/API impact is just the FS/index addition + `GET /chunks` includes resources (ticket 12 already added).

**If comment fetching is added (deferred opt-in):**
- New on-demand endpoint `POST /bookmarks/:id/fetch-discussions {source: hn|reddit}` → `{threads: [{url,title,score,snippet}]}` backed by Algolia/`.json` calls. Store as `discussion_links` sibling to `similar_resources`. Rate-limit aggressively (1 fetch per bookmark per hour, 1 req/2s to Reddit).
- No auto step at ingest; no change to validation/categorization.

## Recommendation — for map

- **Include** similar-resource research in Objective 1 MVP via Tavily `basic` (or Brave) at ~$0.005/bookmark, async+ cached. Provider choice is implementation detail — both are ~$5/1k. Tavily gives cleaner RAG snippets out-of-the-box, so pick it for MVP and keep Brave as fallback.
- **Defer** comment fetching to a post-MVP "Fetch discussions" button. Record in map Out of scope as "auto comment fetch" — keep the door open for manual per-bookmark fetch without committing pipeline to unofficial Reddit endpoint.
- **Cut** rustocean/niche scraping for MVP.

## Source references (all checked 2026-08-27 unless noted)

- HN Algolia API: https://hn.algolia.com/api
- HN Algolia guide: https://dev.to/odeeb/the-hacker-news-search-api-free-no-key-and-surprisingly-powerful-5e8l (2026-06-01)
- HN `items/:id` deep thread pattern: https://cotera.co/articles/hacker-news-api-guide (2026-02-20)
- Reddit `.json` unofficial endpoint + rate guidance: https://www.reddit.com/r/redditdev/comments/1cs3wlv/rate_limit_on_json_endpoints_suddenly_much_lower/ (2024-08-27), https://clura.ai/blog/reddit-scraper (2026-06-22), https://data365.co/blog/reddit-json-api, https://github.com/Pyprohly/reddit-api-doc-notes
- Tavily pricing/credits: https://tavily.com/pricing, https://docs.tavily.com/documentation/api-credits, https://docs.tavily.com/documentation/api-reference/endpoint/search
- Tavily cost comparison: https://coldiq.com/blog/tavily-pricing (2026-07-06)
- Brave Search API pricing: https://api-dashboard.search.brave.com/documentation/pricing, https://brave.com/search/api/, https://aidiscoverr.com/coding-tools/brave-search-api (2026-01-24), https://webscraping.cc/tool/brave-search/ (2026-07)
