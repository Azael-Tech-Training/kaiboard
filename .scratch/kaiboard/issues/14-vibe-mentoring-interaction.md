# Ticket: Vibe Mentoring Interaction Model

## Type: grilling

## Status: resolved

## Blocked by: 12

## Question

`RAW.md:38-52` introduces **vibe committing** and **vibe mentoring** — the user is responsible for writing/committing, AI mentors (tells what to do, answers why, is questioned), counter to "vibe coding" where the brain does nothing. `RAW.md:69-70` extends this to Objective 2's sandbox (user controls everything, file configs, from-scratch scope).

This effort's Destination is Objective 1 MVP, so full sandbox/git-history is out of scope. Decide what **vibe mentoring** means *inside Objective 1* (typing + Q&A), so Objective 2 has a clean seam later:

- **Definition for Objective 1**: what the mentor does vs. doesn't do while the user is typing/answering. Is it a passive Q&A grader, an active hint-giver, or an on-demand "ask the mentor" agent? How does `RAW.md:52` — "you have the right to question yourself if that's correct and why it took that decision" — surface in the UX?
- **Bounds**: no code execution in this phase — so mentoring is about prose/ideas, not code review. Where is the line so we don't creep into the sandbox?
- **Interaction shape**: when the mentor speaks (after wrong answer, on explicit ask, proactively), tone/length, and how it relates to the layout's agent pane (ticket 15).
- **Domain terms**: lock glossary entries for `vibe committing` and `vibe mentoring` (use `/domain-modeling`) so the spec and future Objective 2 map share them.
- **Tracer to Objective 2**: one paragraph sketching how this mentoring model extends when sandbox + git-history arrive (so we don't paint ourselves into a corner).

Skills: `/grilling` + `/domain-modeling` (required). Optionally `/prototype` a short mentor dialogue if it helps.

Blocked by: 12 — needs the Q&A loop's "what is judged and how" to be decided first. If 12 lands on "no mentor, just grading," this ticket answers "then what is vibe mentoring in Phase 1 (maybe nothing yet) and what is deferred."

## Answer

**Decision: Vibe Mentoring in Objective 1 is teach-turn-scoped — the mentor lives inside Teach Turns as a hint→reveal explainer, plus an on-demand "Ask about this" thread. It never types for you, never grades strictly, and always answers "why" when challenged. Vibe Committing holds: the user writes every answer. Resolved via grilling — `CONTEXT.md` now locks `Vibe Committing` and `Vibe Mentoring`.**

### 1. Definition for Objective 1

- **What it does**: For each Teach Turn (`CONTEXT.md:Teach Turn`) the mentor (a) judges the free-text answer leniently against `expected_points` (from ticket 12), (b) returns **Mentor Feedback** (`CONTEXT.md:Mentor Feedback`): explains *why*, gives one concrete hint on first miss, reveals the concise framing with chunk citation on second miss / `reveal` / `skip`, (c) answers any follow-up "why did you say that?" / "challenge" in-thread.
- **What it doesn't do**: It never writes the answer for the user, never auto-corrects typing, never summarizes the chunk unprompted, never invents questions beyond the 2–3 per chunk (unless user asks via "Ask about this"). No code execution, no file edits — there is no sandbox in this phase.
- **Persona**: short, direct, explains reasoning, cites the chunk. Tone: "here's what's missing and why it matters" not "score: 6/10". Ends every feedback with an affordance: `[Ask why] [Challenge] [Reveal]`.

### 2. Bounds — hard seam vs Objective 2

- **In**: prose/ideas only — recall/comprehension/connect questions about the bookmark's argument, definitions, tradeoffs. Mentor may point at a Similar Resource card's framing.
- **Out**: no running code, no repo checkout, no terminal, no diff. If a code block is in the chunk, mentoring is about *reading* it ("what does this loop do?") not *running* it. This is the clean cut so ticket 12's `chunks`/`teach_turns` model survives when the sandbox arrives — Objective 2 just adds a parallel `code turn` type.
- **Guardrail**: system prompt for mentor is scoped to the chunk + bookmark topics; it refuses to "just write the answer" and instead re-hints. Rate-limited like other LLM calls (sibling map).

### 3. Interaction shape

- **When the mentor speaks**:
  1. Immediately after each answer submission (feedback).
  2. On explicit user action: `Ask about this` (highlight → thread), `Ask why` / `Challenge` on any prior feedback, `Reveal`.
  3. Never proactively between chunks — typing stays distraction-free.
- **Where in the UI** (feeds ticket 15): the active Teach Turn renders inline under the write/preview pane (so it survives the focused typing mode), and the full thread mirrors in the agent output pane. Both panes are the same thread — not two copies.
- **Length**: hint ≤3 sentences + 1 citation; reveal ≤6 sentences + citations. Whole thread is persisted as `teach_turns` rows so export and reload work.

**Example dialogue (prototype):**
> Q1: "Why fan-in after fan-out here?"
> User: "To collect results?"
> Mentor (hint): "Part right — fan-in merges the N worker streams into one. Hint: where does ordering/closing matter in this code? [Ask why] [Reveal]"
> User: "Ask why"
> Mentor: "Because N goroutines write concurrently — without fan-in you'd race to read/close. The article closes the merged channel after `WaitGroup` — that's the citation. [Challenge] [Reveal]"

### 4. Domain terms locked

- Added to `CONTEXT.md:33` — **Vibe Committing** (user writes/commits every change; AI never writes) and **Vibe Mentoring** (AI tells what to do next, answers why, stays question-able; in Objective 1 it mentors prose/ideas inside teach turns, in Objective 2 extends to code/sandbox). Avoid terms recorded. Future Objective 2 map reuses these verbatim.

### 5. Tracer to Objective 2

One paragraph: Objective 2 keeps this same mentoring contract and just widens the surface — the mentor will guide code turns in the sandbox ("what file to create next, why that shape, what to run") while the user still types every keystroke and commits; history/PR-aware guidance ("how the author did it vs the right way," `RAW.md:21`) is the same hint→reveal pattern applied to diffs. No new auth or persona needed — only a new turn type (`code turn`) and a sandbox pane. The `teach_turns` table gains a sibling `code_turns`; the agent pane multiplexes both threads.

### 6. Cost / pipeline note

Mentor feedback is ticket-12's per-answer LLM call (mini, ~1.5k in / 500 out). No extra cost line beyond that. On-demand "Ask about this" is one more same-cost call, rate-limited.

