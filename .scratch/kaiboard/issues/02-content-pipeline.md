# Ticket: Content Pipeline Architecture

## Type: research

## Status: resolved

## Blocked by: 01, 07

## Question

How should Kaiboard process web articles/posts into tutorials? Research the best approach for:

- Scraping web articles/posts (cheerio vs puppeteer vs go libraries)
- Content transformation via LLM
- Content storage format (markdown? structured JSON? database?)

What Go libraries are best for web scraping?

## Answer

**Scraping: Colly + go-defuddle**
- Colly handles fetching, rate-limiting, async crawling
- go-defuddle extracts main content (F-score 0.91+), strips nav/footer/ads, outputs Markdown directly
- Preserves code blocks, tables, images, links
- Fallback strategy: site-specific extractor → Readability scoring → relax filters

**LLM Integration: Two-tier model strategy**
- GPT-4o-mini for validation + categorization (cheap, fast, boolean decisions)
- GPT-4o for content transformation (quality matters)
- Structured output (JSON schema) for consistent parsing

**Storage: Markdown files + YAML frontmatter**
- Single file per article, git-friendly, human-readable
- Content hash detects changes; old versions archived with `superseded_by`
- File structure: `content/articles/` for active, `content/archive/` for superseded
- `index.json` for fast lookup (title, URL, topics)

**Pipeline flow:**
1. Check if URL already scraped (dedup by URL)
2. Scrape with Colly + defuddle
3. Validate with LLM (tech topic, readable, appropriate length)
4. Transform with LLM (clean up, add structure)
5. Categorize with LLM (primary category, subcategories, difficulty)
6. Store as markdown with YAML frontmatter