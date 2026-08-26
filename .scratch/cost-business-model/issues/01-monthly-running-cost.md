# Ticket: Monthly Running Cost for Kaiboard

## Type: research

## Status: resolved

## Blocked by:

## Question

How much does it cost to run Kaiboard per month? Produce a cost model — a formula plus a curve — covering:

- **Infrastructure**: Railway hosting + managed PostgreSQL, at a load consistent with the spec (2 concurrent scrapes + 2 LLM calls, ~50 active users design). Use current prices, dated.
- **LLM spend** (OpenAI): GPT-4o-mini for validation + categorization (per bookmark, small token counts), GPT-4o for per-chunk transformation (per ~1.5K-word article chunk). Model the range at 2 / 10 / 30 new bookmarks per user per month.
- **Scraping** (Colly + go-defuddle): local, so ~$0 — confirm.
- **Misc**: domain, email, anything else realistic.
- **Optional line**: founder's dev time — note it (break-even side project), but don't let it drive the numbers.

Output: a linked markdown summary with the per-unit assumptions, the monthly cost formula, and the curve at 50 / 500 / 5,000 active users across the bookmark range. Cite current prices (Railway, OpenAI) with dates.

Reference: the resolved spec in `.scratch/kaiboard/` fixes the pipeline, scale, and concurrency this prices.

## Answer

Resolved as research — the full model is the linked asset: **cost-model.md** (`../cost-model.md`, written 2026-08-07, primary sources cited with dates).

**Gist:** Kaiboard is *infra-light, LLM-variable*.

- **Fixed infra ≈ $16/mo** — Railway Hobby/Pro + Postgres (billed as CPU/RAM/volume, no per-service fee; Postgres templates are unmanaged), domain amortized. Realistic band $5 (serverless/sleeping) – $25 (always-on conservative).
- **LLM ≈ $0.0484 per bookmark** — gpt-4o-mini validation + categorization $0.0009 (4,500 in / 450 out tokens), gpt-4o transformation $0.0475 (3,000 in / 4,000 out). Transformation output is ~83% of LLM cost. Runs once per new bookmark; cached thereafter.
- **Monthly total ≈ $16 + 0.0484 × users × bookmarks/user/mo**: ~$40 at 50×10, ~$258 at 500×10, ~$2,438 at 5,000×10. LLM only bites if users keep adding URLs.
- **Cost per active user** at the 10-cadence: ~$0.80 at 50 users → ~$0.49 at 5,000 (≈ per-bookmark cost × cadence). This is the number **Unit Economics for Top Candidates** leans on.
- **Dev time** (~$150–250/mo upkeep at $50/hr) dwarfs platform + LLM at sub-1,000 users — noted, not driving.

**For the sibling spec effort (`.scratch/kaiboard/`):** gpt-4o / gpt-4o-mini aliases are still current, but the 4o family is aging — the `gpt-4o-2024-05-13` snapshot shuts down **2026-10-23**. Keep model names in config and plan a 5.x migration path. Also: Railway Postgres templates are unmanaged (own backups) and a usage hard-limit in cost control is worth setting.
