# Ticket: Content Sourcing and Curation

## Type: grilling

## Status: resolved

## Blocked by: (none)

## Question

How should Kaiboard source and curate tutorial content? Consider:

- User-submitted URLs (bookmarks)
- Curated content from you
- Community contributions
- Quality control process

Questions:
- How do we ensure scraped content is high quality?
- What happens if a URL dies or changes?
- Do we need content moderation?
- How do we categorize topics (compilers, distributed systems, etc.)?

## Answer

**Content Sourcing:**
- User-submitted URLs only (no curated library for now)
- User pastes URL → app scrapes content
- LLM validates content (tech topic, readable, appropriate length)

**Quality Control:**
- LLM validation on scrape (automated, no manual review)
- If URL dies: keep last scraped version, mark as "archived from [date]"
- No moderation (trust user, LLM filters non-tech content)

**Topic Categorization:**
- LLM auto-categorizes content based on analysis
- No user-defined tags for now