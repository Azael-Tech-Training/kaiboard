# Ticket: Layout — 4-Pane vs Focused Typing

## Type: grilling

## Status: resolved

## Blocked by: 12, 14

## Question

`UI Layout and Split View Design:resolved` chose a focused typing interface (no split view: formatted markdown while reading, typing mode when user starts). `RAW.md:86-87` now asks for:

> sessions section, agent output section with input at bottom as other agents, a write section, and a preview section

with inspirations cursor / t3chat / opencode desktop / grok bot.

Re-decide layout for **Objective 1 MVP** (no code execution — that stays out of scope). Questions:

- **Panes and roles**: what each of the four RAW panes does in Objective 1 — sessions (bookmark/history nav), agent/mentor output + input, write (typing area), preview (rendered Markdown). Is preview live or toggled? Is the agent pane always visible or collapsible?
- **Focused vs. 4-pane**: does the previous "focused typing" decision survive as a *mode* (distraction-free typing) inside the 4-pane chrome, or is it replaced? Transition between reading → typing → Q&A — what is visible when?
- **Responsive**: web only — how does 4-pane collapse on narrow viewports?
- **State**: what survives across sessions (scroll/typing progress, mentor thread, preview) — touches `Data Model Design` and `API Design` decisions already made.

Use `/grilling` + `/domain-modeling`; raise fidelity with a quick `/prototype` (outline or stub HTML) showing the pane arrangement and mode transitions — link the prototype as an asset.

Blocked by: 12 and 14 — needs Q&A loop shape (where questions live) and vibe mentoring role (what the agent pane actually does) before the layout can be placed.

## Answer

**Decision: 4-pane chrome *around* focused typing — RAW's four sections are the outer shell (Sessions · Write · Preview · Agent), and the previous focused decision survives as a mode that maximally expands Write while typing. No sandbox pane in Objective 1. Resolved via grilling + prototype sketch below.**

### 1. Panes and roles (Objective 1, no code execution)

| Pane | Width (desktop ≥1024px) | Role in Objective 1 | Visibility |
|------|------------------------|---------------------|------------|
| **Sessions** (left rail) | 240px, resizable, collapsible to 48px icons | Bookmark list + per-bookmark chunk progress + per-topic stats. "New bookmark ← paste URL" at top. | Always, but auto-condenses in Focused Mode |
| **Write** (center-left) | `1fr`, resizable | Typing Session surface (per-keystroke WPM/accuracy, CodeMirror 6). Shows raw chunk markdown to type; ghost text for next character. | Always; expands in Focused Mode |
| **Preview** (center-right) | `1fr`, resizable, toggle live/off | Rendered GFM+Mermaid for the current chunk(s). Sync-scrolls with Write (highlights active chunk). Not a split-editor for code — just reading. | Visible by default; toggle "Live preview" off → Write widens. In Focused Mode, collapsed to 0 or faint overlay |
| **Agent** (right) | 360px, resizable, collapsible to 48px | Mentor thread — Teach Turn questions, Mentor Feedback (hint→reveal), "Ask about this" threads, "Go deeper" cards. Input at bottom (single thread, not chat history). | Always on desktop; drawer on mobile. Never blocks typing — inline teach turn also renders under Write/Preview as footer |

All panes are **resizable** (drag handle, persisted in `localStorage`) and **collapsible**. Inspirations: opencode desktop (session rail + agent), t3chat (center conversation), cursor (preview split).

**Live preview?** Yes, live by default for reading, but a `Live` toggle in the Write header lets the user turn it off (Write then spans both center columns). Default live — user can kill it once they trust the typing surface.

### 2. Focused vs 4-pane — mode, not replacement

- **Chrome (default)**: 4-pane as above. Used for reading, browsing bookmarks, answering teach turns.
- **Focused Mode (reuses `UI Layout: Focused typing` decision)**: triggers automatically on `keydown` in Write when a Typing Session is active; exit on `Esc`, on chunk complete, or after 5s idle. Effect: Sessions rail → 48px icons, Preview → 0px (or 20% translucent overlay behind Write if user left Live on), Agent → 48px peek with unread badge. Write expands to ~max width, centered, with floating WPM/accuracy bar. Mentor feedback for the *current* teach turn still surfaces as a small footer under Write so feedback isn't hidden.

Transition: CSS `flex` animate 200ms; no route change, no mode toggle button needed (but `Cmd-\` toggles focused manually). This keeps the "focused while reading, typing mode when you start" promise from `01-ui-layout:resolved` — now inside richer chrome.

Between `read → type → Q&A`: read (Preview dominant), type (Write dominant + Focused), Q&A (Write+Preview footer + Agent thread both show same Teach Turn — mirrored, not duplicated).

### 3. Responsive (web only)

- **≥1024px**: 4 columns as above.
- **768–1023px**: 3 columns — Write and Preview stack vertically (Write top, Preview bottom) within the center column; Sessions and Agent remain side rails but narrower.
- **<768px**: Single column + bottom tab bar (`Sessions | Write | Preview | Agent`). Write and Preview are a toggle (segmented control), not side-by-side. Agent is a drawer from bottom. Focused Mode just hides the tab bar.

No separate mobile app — responsive web only (`Notes: Platform`).

### 4. State — what survives

Touches `Data Model Design:resolved` and `API Design:resolved`:

- **Persisted server-side** (Postgres + FS index): bookmark/chunk progress (`typed|attempted|mastered`), teach turns (question/answer/feedback), similar resources, sessions list. Survives reload/device switch.
- **Persisted client-side** (`localStorage`): pane widths/collapsed state, Live preview on/off, last focused chunk/scroll offset. No server write.
- **Ephemeral**: in-flight keystroke stats until 30s checkpoint, draft answer text before Submit.

API already covers it: `GET /bookmarks/:id/chunks` returns progress+questions; `GET /chunks/:id` returns preview markdown; teach-turn thread is `GET /chunks/:id` + `teach_turns` rows.

### 5. Prototype sketch (stub — link as asset if built)

```
Desktop (chrome):
┌─ Sessions ─┬────── Write ──────┬───── Preview ─────┬─── Agent ────┐
│ ★ Bookmarks│ Chunk 2/5: "Fan- │ # Fan-out / Fan-  │ Teach Turn   │
│  ▸ ESBuild │ out" [WPM 42|98%]│ in  (rendered)    │ Q1 Recall…   │
│  ▸ Go Conc │ Type this:       │ > code block      │ [answer box] │
│  …         │ `ch := make...`  │ > table           │ → Mentor hint│
│ [+ Paste]  │                  │                   │ [Ask why]    │
│            ├──────────────────┴───────────────────┤ Go deeper ▼  │
│            │ Teach Turn footer (mirrors Agent)    │ [link cards] │
│            │ [Ask about this]                     │ [input ▸]    │
└────────────┴──────────────────────────────────────┴──────────────┘

Focused Mode (typing):
┌[≡]┬──────────────────── Write (expanded) ────────────────────┬[≡]┐
│   │  `fanIn := func(...`  ← ghost text →   WPM 48  99%  [Esc] │   │
│   │  Teach Turn footer (hint)  "Where does closing matter?"   │   │
└───┴───────────────────────────────────────────────────────────┴───┘
```

If built, drops as `prototype/layout-4pane.html` (static flexbox, no logic) — decision doesn't require it to proceed.

### 6. What this closes

This re-decides `UI Layout and Split View Design:resolved` for Objective 1 — the focused interface becomes a *mode* inside RAW's 4-pane chrome. No new backend entities; no sandbox/code-execution panes (those are Objective 2). Unblocks final spec completeness; only ticket 13 (research) remains, and it can run without blocking build.

