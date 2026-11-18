# Ticket: Q&A Teach Loop Design

## Type: grilling

## Status: resolved

## Blocked by:

## Question

Kaiboard's Objective 1 is "learning tool through writing" (`RAW.md:66-78`) — `/teach` is the explicit inspiration. Today's spec has read → type → track, but no teaching loop. Decide the Q&A loop that makes Kaiboard learn-through-writing, not just typing:

- **When**: after each logical chunk/section vs. after full article vs. on-demand ("ask about this")? `RAW.md:73,78` says "launch some questions after some pieces of content."
- **What**: question kinds (comprehension check, recall, explain-in-your-own-words, connect to similar resource) and who generates them (LLM per chunk? templated?).
- **How the answer is judged**: strict, mentor-style vibe-mentoring (`RAW.md:43,52`), or light check — and what happens on wrong answer (retry, hint, reveal)?
- **Similar resources**: `RAW.md:20` — "use research skills to figure out if there are similar content in any public website that can be used." When does similar-resource retrieval run, and how is it surfaced (inline suggestion, post footer)?
- **Export**: `RAW.md:70` — "write AI output as post in readme files ... publish in my own website or public github repository." What is exportable (typed content + Q&A + resources) and in what format (Markdown + frontmatter already decided)?
- **Data model / API / pipeline delta**: what new entities (Q&A turns, resource links, export snapshots) and which existing tickets it touches (`Data Model Design`, `API Design`, `Content Pipeline`, `Performance and Scalability`).

Skills: `/grilling` + `/domain-modeling`. Produce a prototype outline of a chunk → questions → feedback → resources → export flow if it helps sharpen the decision (optional, via `/prototype`).

Frontier: unblocked — touches no unresolved decision; informs layout (ticket 15) and cost (sibling map).

## Answer

**Decision: chunk-bound teach loop — 2–3 LLM questions per chunk after typing, answered in own words, mentor feedback (hint → reveal), plus on-demand "Ask about this" and footer similar-resource cards. Skipping never blocks; completion is `attempted` vs `mastered`. Export is a Markdown snapshot. Resolved via grilling — see rationale below.**

### 1. When

- **Primary: after each Chunk** (`CONTEXT.md:Chunk` ~800–1,500 words, split at headings/code-block boundaries — refines the "huge articles split" decision already in `Error handling`). Flow: read formatted chunk → type chunk (Typing Session) → **Teach Turn** triggers → next chunk. This is `RAW.md:73,78` "after some pieces of content."
- **Not after full article only** — loses tight feedback; not per-paragraph — too noisy.
- **Secondary (on-demand)**: highlight any span → "Ask about this" opens the mentor thread for that span. Same feedback model, no progress effect.
- **UX in layout (ticket 15)**: teach turn lives in the write/preview pane footer after a chunk is typed, and in the agent pane as the thread — so both panes see it.

### 2. What (questions)

- **Count**: 2–3 per chunk, generated once at chunk-transform time, cached. 1 recall + 1 comprehension/explain + 1 connect/synthesis (the last may point at a Similar Resource).
- **Kinds** (never pure multiple-choice as the default):
  1. **Recall** — "What did the article claim about X?"
  2. **Comprehension** — "Why does X follow from Y? Explain in your own words."
  3. **Connect** — "How does this relate to Z / to this Similar Resource? When would you use it?"
- **Who generates**: LLM per chunk (`gpt-4o-mini` is enough — short prompt over chunk markdown; `gpt-4o` only if quality fails). Prompt includes chunk + title + topics; output is JSON array `{id, kind, prompt, expected_points[], resource_hint?}`. Fallback: 1 generic "Explain this chunk in 2–3 sentences in your own words" if LLM fails.
- **Storage**: `questions` array in chunk frontmatter/index entry; regeneration is idempotent (hash of chunk).

### 3. How judged — vibe mentoring, not grading

- **Mentor Feedback** (`CONTEXT.md:Mentor Feedback`): LLM judges the free-text answer against `expected_points` leniently (semantic, not keyword). No numeric grade surfaced.
- **Flow**: answer → feedback. If missing key points: **hint** (one specific nudge, explains why). Second miss or explicit "skip": **reveal** (concise correct framing + why, with chunk citation). User can always `reveal`, `ask why`, or `challenge` — mentor must justify ("why it took that decision" `RAW.md:52`).
- **Progress**: `mastered` = all questions in chunk got a non-empty answer attempt and feedback shown (hints/reveals count); `attempted` = chunk typed but teach turn skipped/dismissed. Skipping never blocks next chunk. Per-chunk status drives per-bookmark progress.
- **Cost note for sibling map**: 1 LLM call to generate questions (≈ 2k in / 300 out, mini) + 1 LLM call per answer for feedback (≈ 1.5k in / 500 out, mini). At 10 bookmarks/mo × 1 chunk × 2.5 answers = ~25 feedback calls/mo — see sibling map Not yet specified.

### 4. Similar Resources

- **When**: retrieval runs **async at bookmark ingest**, after validation/transform, off the hot path (does not block typing). Result cached per bookmark. On-demand refresh is a button, not automatic.
- **How**: search API (Tavily/Brave/Serper) with chunk topics + title; LLM reranks to 2–3 best public links (dedup vs source URL). No scrape into new bookmark unless user clicks "Save as bookmark" (then it goes through normal pipeline).
- **Surfaced as**: footer card row "Go deeper" per chunk (title, source, one-line why relevant) + inline citation when a question's `resource_hint` matches. See ticket 13 for source evaluation.
- **If enrichment is cut**: questions still work; resource_hint is just omitted.

### 5. Export

- **Export Snapshot** (`CONTEXT.md:Export Snapshot`): `exports/<slug>-learned.md` — YAML frontmatter (title, source_url, scraped_at, topics, stats snapshot, chunk count) + body: for each chunk the typed text (or original if not typed), teach turns (Q, user's answer, mentor feedback), and similar-resource list. GFM Markdown, so it pastes cleanly into a GitHub README / site.
- **Affordances**: Download .md, Copy to clipboard, "Open as PR" is out of scope (Objective 2). Export does not require all chunks mastered.

### 6. Data model / API / pipeline delta

- **Data model** (touches `Data Model Design:resolved`):
  - `chunks` index per bookmark (`index.json` + per-chunk `.md`): `{id, order, word_count, status: pending|typed|attempted|mastered, questions: Question[]}`
  - `teach_turns` table (Postgres): `{id, user_id, chunk_id, question_id, answer_text, feedback_text, revealed bool, created_at}` — or filesystem JSON sidecar if you keep content on FS; decided here as **Postgres** so stats/ownership queries are indexed. Chunk questions themselves stay on FS/index (content).
  - `similar_resources` per bookmark/chunk: `{url, title, source, reason}` cached on FS/index, not a new table unless you want cross-user dedup later.
  - `export_snapshots` are derived, not stored — generated on demand from above.

- **API** (touches `API Design:resolved` — REST JSON:API):
  - `GET /bookmarks/:id/chunks` and `GET /bookmarks/:id/chunks/:chunkId` (includes questions + similar resources + user's teach-turn status)
  - `POST /chunks/:chunkId/answers {question_id, answer_text}` → `{feedback, revealed, next_hint}` (LLM feedback; rate-limited per user)
  - `POST /chunks/:chunkId/reveal {question_id}` and `GET /exports/:bookmarkId.md` (snapshot)
  - No new auth shape; per-user rate limiting covers LLM feedback.

- **Pipeline** (touches `Content Pipeline Architecture:resolved` + `Performance and Scalability:resolved`):
  - After `TransformContent` emits chunks, step `GenerateQuestions` (mini) and async `FindSimilarResources` (search + rerank) run. Both are cached by `content_hash`+`chunk_id`; re-run only on content change.
  - Huge-article rule already says lazy on-demand transform + per-chunk status — this extends that index to include `questions` and `resources`.
  - Concurrency: same global semaphore (2 LLM) — question gen is low priority vs validation/transform; feedback calls are user-initiated and count toward the same cap ("busy" if saturated).

### 7. Prototype sketch

```
[Chunk 2/5]  "Go Concurrency Patterns: fan-out/fan-in"  [typed 100%]  [WPM 42 | 98%]
┌─ Write (typing) ──────────────┬─ Preview (rendered MD) ──────────────┐
│ [already typed]               │ # Fan-out / Fan-in ...               │
└───────────────────────────────┴───────────────────────────────────────┘
┌─ Teach Turn — 2 questions (attempted → mastered on feedback) ─────────┐
│ Q1 (Recall): What does fan-in do in this pipeline?                     │
│ [your answer in own words________________] [Submit] [Skip] [Reveal]    │
│ → Mentor Feedback (hint): You're close — fan-in merges, not splits.    │
│   Hint: where do the N worker outputs go? [Ask why]                   │
│ Q2 (Connect): When would you pick fan-out here vs a simple loop?       │
│   Go deeper: [Worker Pool vs Fan-Out — Go Blog] — why relevant         │
└────────────────────────────────────────────────────────────────────────┘
[Next chunk →]                          [Export snapshot ↓ .md]
```

### 8. What this unblocks

- Ticket 14 (Vibe Mentoring) now has the judged-vs-hint-vs-reveal shape to define the mentor persona.
- Ticket 15 (Layout) knows teach turns live per-chunk footer + agent thread and how many there are.
- Ticket 13 can pick resource sources/ranking knowing the "Go deeper" card contract.
- Sibling cost map can re-derive the per-bookmark cost: + ~$0.001–0.002 for question gen (mini) + ~$0.001 per answer feedback (mini) — an order of magnitude below the $0.0475 transform.

