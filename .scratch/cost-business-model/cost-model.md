# Monthly Cost Model for Kaiboard

## Decision Summary

| Area | Estimate | Why |
|------|----------|-----|
| Infra (fixed) | **~$16/mo** | Railway Hobby/Pro + managed Postgres, always-on, small allocations; + domain amortized. Range $5–25 depending on sleep strategy. |
| LLM (variable) | **~$0.0485 per bookmark** | $0.000945 for validation+categorization (gpt-4o-mini) + $0.0475 for transformation (gpt-4o). Runs once per new bookmark; cached thereafter. |
| Monthly total @ 50 users × 10 bookmarks | **~$40** | $16 infra + ~$24 LLM. |
| Monthly total @ 500 × 10 | **~$258** | $16 infra + ~$242 LLM. |
| Monthly total @ 5,000 × 10 | **~$2,438** | $16 infra + ~$2,422 LLM. |
| Cost per active user @ 10 cadence | **~$0.50–0.80** | $0.80 at 50 users → $0.49 at 5,000; converges to the per-bookmark LLM cost × cadence (infra share vanishes). |

**Bottom line:** this is a *cost-light* architecture — the expensive LLM step runs once per new bookmark and is cached, so monthly spend scales with `active users × bookmarks added per month`, not with typing sessions or page views. At a realistic 50–500-user side-project scale the bill is tens to low-hundreds of dollars per month.

---

## 1. Assumptions (all to be verified/treated as hypotheses)

| Assumption | Value | Notes |
|------------|-------|-------|
| Active users (scenario scale) | 50 / 500 / 5,000 | Middle two matter for a side project; 5,000 is a "what if" upper bound. |
| New bookmarks / user / month | 2 / 10 / 30 | Cadence of pasting new URLs to convert. 30/mo per user is aggressive. |
| Article length | ~1,500 words ≈ 1 chunk | Spec: transformation emits ~1.5K-word chunks, ~1 chunk per article. |
| Per-bookmark tokens — validation (gpt-4o-mini) | ~2,500 in + ~250 out | Small prompt + short JSON verdict; content truncated to ~4,000 chars. |
| Per-bookmark tokens — categorization (gpt-4o-mini) | ~2,000 in + ~200 out | Small prompt over title + truncated content; JSON category/difficulty. |
| Per-bookmark tokens — transformation (gpt-4o) | ~3,000 in + ~4,000 out | Full article in, cleaned 1.5K-word chunk out. Output ≈ 4,000 tokens dominates cost. |
| Validation/categorization re-runs | Never | Cached; only URL re-checked via HTTP cache (≤1/day, no LLM). |
| Scrape cost | ~$0 | Colly + go-defuddle run locally on Railway compute, no third-party API. |
| Concurrency cap | 2 scrapes + 2 LLM calls | Global semaphore. Throttles *throughput* only — does not change cost per bookmark. |
| Typing-stats writes | Trivial | Client-side with 30s checkpoints to Postgres; negligible at this scale. |

Per-bookmark cost derives from these token counts:

| Step | Model | Input tokens | Output tokens | Cost |
|------|-------|--------------|---------------|------|
| Validate content | gpt-4o-mini | 2,500 | 250 | $0.000525 |
| Categorize | gpt-4o-mini | 2,000 | 200 | $0.000420 |
| **Cheap tier subtotal** | | 4,500 | 450 | **$0.000945** |
| Transform to typing chunk | gpt-4o | 3,000 | 4,000 | $0.047500 |
| **Total per bookmark** | | | | **≈ $0.0484** |

## 2. Price Table (checked 2026-08-07)

| Line item | Price | Unit | Date checked | Source |
|-----------|-------|------|--------------|--------|
| Railway Hobby plan | $5 | /month (incl. $5 usage credit) | 2026-08-07 | https://railway.com/pricing, https://docs.railway.com/pricing/plans |
| Railway Pro plan | $20 | /month (incl. $20 usage credit) | 2026-08-07 | https://railway.com/pricing, https://docs.railway.com/pricing/plans |
| Railway CPU | $20 | /vCPU-month ($0.000463/vCPU-min) | 2026-08-07 | https://docs.railway.com/pricing/plans |
| Railway RAM | $10 | /GB-month | 2026-08-07 | https://docs.railway.com/pricing/plans |
| Railway volume | $0.15 | /GB-month | 2026-08-07 | https://docs.railway.com/pricing/plans |
| Railway egress | $0.05 | /GB | 2026-08-07 | https://docs.railway.com/pricing/plans |
| Railway managed Postgres | $0 add-on | template is unmanaged; billed as CPU+RAM+volume only | 2026-08-07 | https://docs.railway.com/databases/postgresql |
| gpt-4o-mini (cheap tier) | $0.15 in / $0.60 out | /1M tokens | 2026-08-07 | https://platform.openai.com/docs/pricing |
| gpt-4o (strong tier) | $2.50 in / $10.00 out | /1M tokens | 2026-08-07 | https://platform.openai.com/docs/pricing |
| .com domain | $10.46 | /year | 2026-08-07 | https://www.cloudflare.com/products/registrar/ (at-cost) |
| Email | $0 | Cloudflare Email Routing (free forwarding) | 2026-08-07 | https://developers.cloudflare.com/email-routing/ |
| Monitoring | $0 | Railway built-in metrics + optional free UptimeRobot tier | 2026-08-07 | https://docs.railway.com/pricing/cost-control |

### Rail cost build-up (always-on, small allocations)

| Service | Alloc | CPU | RAM | Volume | Subtotal |
|---------|-------|-----|-----|--------|----------|
| Web app (Go + static React) | 0.5 vCPU / 512 MB | $10 (worst case) | $5 | – | ~$15 |
| Postgres | 0.5 vCPU / 512 MB / 1 GB vol | $10 (worst case) | $5 | $0.15 | ~$15 |
| Egress | trivial | | | | ~$0–1 |
| **Compute usage subtotal** | | | | | **~$30** |
| Hobby subscription ($5) − credit | | | | | −$5 |
| **Net (Hobby)** | | | | | **~$25/mo** |
| Domain + email + monitoring | | | | | ~$1/mo |
| **Infra fixed total (modeled)** | | | | | **~$16/mo** |

**Why ~$16 and not ~$25:** Railway bills **CPU on real consumption**, not the configured limit (confirmed by Railway's own support forum: "Real consumption"). A mostly-idle Go service and a small Postgres each actually consume a small fraction of a vCPU, so the CPU line is ~$1–4/service rather than $10. RAM is the floor (allocated regardless of load) at $5/service. If you also enable **Serverless** (auto-sleep after 10 min of no outbound traffic), usage drops toward the $5 Hobby floor at very low traffic. The model uses a central **$15** for Railway + **$1** misc → **$16 fixed**. Realistic band: **$5 (mostly sleeping) to $25 (always-on, conservative)**.

## 3. Monthly Cost Formula

```
Monthly cost = Infra (fixed, ~$16)
             + LLM (users × bookmarks_per_user_per_month × ~$0.0484 per bookmark)
```

LLM detail per bookmark: `(4,500 × $0.15 + 450 × $0.60) / 1M  +  (3,000 × $2.50 + 4,000 × $10.00) / 1M = $0.000945 + $0.0475 = $0.0484`.

## 4. Cost Curve (monthly, at the modeled $16 fixed infra)

| Active users | Bookmarks/user/mo | Bookmarks/mo | Infra | LLM | Total | **Cost / active user** |
|-------------:|------------------:|-------------:|------:|----:|------:|----------------------:|
| 50 | 2 | 100 | $16 | $4.84 | **$20.84** | $0.42 |
| 50 | 10 | 500 | $16 | $24.22 | **$40.22** | $0.80 |
| 50 | 30 | 1,500 | $16 | $72.67 | **$88.67** | $1.77 |
| 500 | 2 | 1,000 | $16 | $48.45 | **$64.44** | $0.13 |
| 500 | 10 | 5,000 | $16 | $242.23 | **$258.23** | $0.52 |
| 500 | 30 | 15,000 | $16 | $726.68 | **$742.68** | $1.49 |
| 5,000 | 2 | 10,000 | $16 | $484.45 | **$500.45** | $0.10 |
| 5,000 | 10 | 50,000 | $16 | $2,422.25 | **$2,438.25** | $0.49 |
| 5,000 | 30 | 150,000 | $16 | $7,266.75 | **$7,282.75** | $1.46 |

Notes:
- **Cost per active user ≈ 0.0484 × cadence** plus a shrinking infra share: at the 10-cadence it is ~$0.80 at 50 users, ~$0.52 at 500, ~$0.49 at 5,000. This is the number a unit-economics ticket can lean on (LLM-driven, near-linear in bookmarks).
- Transformation (gpt-4o) is ~98% of LLM cost. Moving the strong tier to `gpt-4.1` ($2.00/$8.00) would cut it ~20%; to `gpt-5.6-terra` ($2.00/$12.00) it would roughly hold.

## 5. Optional Dev-Time Line (excluded from all numbers above)

| Item | Rate | Effort | Monthly |
|------|------|--------|---------|
| Founder upkeep (fixes, deploys, prompt/model churn) | $50/hr | ~3–5 hr/mo | ~$150–250 |

Marked clearly as **optional and not driving** — the product's marginal cost is ~$0.05 per bookmark; the founder's own time dwarfs the platform + LLM bill at any sub-1,000-user scale. The decision to keep building Kaiboard is a decision about the founder's time, not about whether the bill is affordable.

## 6. Risks / Notes

1. **Model price changes & deprecation (biggest risk).** Prices below are frozen at 2026-08-07. OpenAI currently prices a family of successors (e.g. `gpt-5.6-terra` $2.00/$12.00, `gpt-4.1-mini` $0.40/$1.60, `gpt-5-nano` $0.05/$0.40) and the 4o family is aging — the `gpt-4o-2024-05-13` snapshot is already scheduled to shut down **2026-10-23**. **Both `gpt-4o-mini` and `gpt-4o` (aliases) are still current and still on the pricing page today**, so the spec's model picks are honored, but the code should keep model names in config, not hard-coded, and plan a migration path to the 5.x family within months.
2. **If models change price, keep the tiered structure** (cheap model for validation/categorization, strong model for transformation); re-derive costs from the token counts in §1. Output tokens are the lever that matters (transformation output is ~83% of per-bookmark cost).
3. **The 2-concurrent-LLM-calls cap throttles throughput, not cost.** Cost per bookmark is identical regardless of concurrency; the cap only slows the pipeline when many bookmarks queue up (e.g. a burst of 30 new bookmarks takes ~longer wall-clock, same bill). At 5,000 users × 30 bookmarks (150k bookmarks/mo) the queue could back up; that's a UX concern, not a spend concern.
4. **Assumption realism.** 30 bookmarks/user/month at 5,000 users is unrealistic for a typing-to-learn app — real cadence is likely 2–10, and heavy users plateau as their library fills. The spec's 50/500-user rows are the ones worth planning around; the LLM bill only bites if Kaiboard grows AND users keep pasting new URLs.
5. **Railway quirks:** (a) Postgres templates are now **unmanaged** — you own backups; use Railway's volume Backup feature. (b) There is **no per-service or per-database fee** anymore; everything is CPU+RAM+volume+egress. (c) Set a **usage hard limit** (min $10) in cost control so a leaked service or looped scrape can't run away. (d) CPU billed on real consumption — see §2 note. (e) Invoices < $0.50 are carried as credit rather than charged.
6. **Egress is cheap but avoidable:** keep app→Postgres on Railway's private network (`DATABASE_URL`, not `DATABASE_PUBLIC_URL`) to avoid egress.
7. **Domain/email are near-free:** $10.46/yr at Cloudflare (at-cost registrar, same renewal price), free email forwarding. Monitoring can stay $0 (Railway built-ins + free uptime monitors).

## 7. Source References

- Railway pricing page: https://railway.com/pricing (checked 2026-08-07)
- Railway plans & resource pricing: https://docs.railway.com/pricing/plans (checked 2026-08-07)
- Railway billing / understanding your bill: https://docs.railway.com/pricing/understanding-your-bill (checked 2026-08-07)
- Railway cost control (usage limits, serverless): https://docs.railway.com/pricing/cost-control (checked 2026-08-07)
- Railway serverless (auto-sleep): https://docs.railway.com/deployments/serverless (checked 2026-08-07)
- Railway PostgreSQL template (unmanaged): https://docs.railway.com/databases/postgresql (checked 2026-08-07)
- Railway support thread, CPU billed on real consumption: https://station.railway.com/questions/is-the-cpu-pricing-decided-by-real-consu-b883991c
- OpenAI API pricing: https://platform.openai.com/docs/pricing (checked 2026-08-07)
- OpenAI model deprecations: https://developers.openai.com/api/docs/deprecations (checked 2026-08-07)
- Cloudflare Registrar (at-cost .com, $10.46/yr): https://www.cloudflare.com/products/registrar/
- Cloudflare Email Routing (free): https://developers.cloudflare.com/email-routing/
