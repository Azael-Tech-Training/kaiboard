# Map: Kaiboard Cost + Business Model

## Destination

Know what running Kaiboard costs per month — a cost curve at 50 / 500 / 5,000 active users, each modeled at 2 / 10 / 30 new bookmarks per user per month — and end with a ranked shortlist of six business-model families (tradeoffs, rough economics, recommendation) so the founder can pick how to monetize a break-even side project.

## Notes

- **Domain**: running cost + go-to-market economics for Kaiboard, a typing-to-learn web app. Full technical spec is resolved in the sibling effort `.scratch/kaiboard/` — it fixes the stack (Go + React, Railway + managed Postgres, Colly scraping, GPT-4o-mini validation/categorization + GPT-4o chunk transformation), the design scale (~50 active users), and the per-bookmark LLM pipeline this effort prices.
- **Skills**: /research for cost lookup (AFK), /grilling and /domain-modeling for the HITL tickets.
- **Standing preferences**: cost as a curve, not a point; LLM spend modeled at 2/10/30 bookmarks/user/month; intent is a break-even side project (rank for minimal upkeep + easy pricing; generous free tier OK); founder's dev time is an optional line, not the driver.
- **Tracker**: local markdown. Map = `map.md`, tickets = `issues/NN-<slug>.md` (`Type:`, `Status:`, `Blocked by:` lines). Frontier = open, unblocked, unclaimed tickets, first by number.

## Decisions so far

- **Monthly Running Cost for Kaiboard** ([ticket](issues/01-monthly-running-cost.md) · [cost model](cost-model.md)) — infra-light: ~$16/mo fixed (Railway + Postgres), ~$0.0484 LLM per bookmark; monthly ≈ $16 + 0.0484 × users × bookmarks/mo (~$40 at 50×10, ~$258 at 500×10, ~$2,438 at 5,000×10); cost/user ~$0.49–0.80 at the 10-cadence.

## Not yet specified

- **Build/dev cost significance** — the founder's time is an optional line in the cost model; whether it should steer the recommendation depends on which model wins. Revisit after the shortlist.
- **Free-tier design** — how generous the free tier is, and what caps it (free users still burn LLM per bookmark), once a model is chosen.

## Out of scope

- Product and feature decisions for Kaiboard itself — resolved by the sibling spec effort (`.scratch/kaiboard/`).
- Actual monetization execution — payment integration, pricing implementation, marketing. This map decides; it doesn't ship.
