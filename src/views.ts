import { config } from "./config.js"
import type { Bookmark, Chunk, TeachTurn, TypingSession } from "./domain.js"

export const escapeHtml = (value: string): string =>
  value
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#39;")

const commonSignals = (): string =>
  `data-signals="{url: '', ingestStatus: 'idle', ingestError: '', checkpointState: 'saved', wpm: 0, accuracy: 0, sessionId: '', exportReady: false}"`

export const ingestStatusFragment = (status: string, error = ""): string =>
  `<div id="ingest-status" data-testid="ingest-status" data-state="${escapeHtml(status)}" class="ingest-badge">
    <span class="status-indicator"></span>
    <span data-text="$ingestStatus">${escapeHtml(status)}</span>
    <span id="ingest-error" class="status-error" data-show="$ingestError" data-text="$ingestError">${escapeHtml(error)}</span>
  </div>`

export const bookmarkListFragment = (
  bookmarks: ReadonlyArray<Bookmark>,
  firstChunkByBookmark: Readonly<Record<string, string>>
): string =>
  `<div id="bookmark-list" data-testid="bookmark-list" class="item-list">
    ${
      bookmarks.length === 0
        ? '<div class="empty-hint">No bookmarks saved yet.</div>'
        : bookmarks
            .map((bookmark) => {
              const target = firstChunkByBookmark[bookmark.id]
              const href = target ? `/chunks/${encodeURIComponent(target)}` : "#"
              return `<div id="bookmark-row-${escapeHtml(bookmark.id)}" data-bookmark-id="${escapeHtml(bookmark.id)}" data-testid="bookmark-row" class="bookmark-item">
                <a href="${href}" data-testid="bookmark-link" class="item-link">${escapeHtml(bookmark.title)}</a>
                <div class="item-meta">
                  <span data-testid="bookmark-status" class="badge-status">${escapeHtml(bookmark.status)}</span>
                  <span class="truncate-url">${escapeHtml(bookmark.url)}</span>
                </div>
              </div>`
            })
            .join("\n")
    }
  </div>`

export const chunkListFragment = (chunks: ReadonlyArray<Chunk>): string =>
  `<div id="chunk-list" data-testid="chunk-list" class="item-list">
    ${
      chunks.length === 0
        ? '<div class="empty-hint">Open a bookmark to view chunks.</div>'
        : chunks
            .map(
              (chunk) => `<div id="chunk-row-${escapeHtml(chunk.id)}" data-chunk-id="${escapeHtml(chunk.id)}" data-word-count="${chunk.wordCount}" data-testid="chunk-row" class="chunk-item">
                <a href="/chunks/${encodeURIComponent(chunk.id)}" data-testid="chunk-link" class="item-link">
                  <span class="chunk-num">${chunk.ordinal}.</span> ${escapeHtml(chunk.heading)}
                </a>
                <div class="item-meta">
                  <span class="chunk-words">${chunk.wordCount} words</span>
                  <span data-testid="chunk-progress" class="badge-progress">${escapeHtml(chunk.progress)}</span>
                </div>
              </div>`
            )
            .join("\n")
    }
  </div>`

export const statsFragment = (session: TypingSession): string =>
  `<div id="typing-stats" data-testid="typing-stats" data-wpm="${session.wpm}" data-accuracy="${Math.round(session.accuracy * 100)}" class="stats-bar">
    <div class="stat-card">
      <span class="stat-label">Speed</span>
      <span class="stat-value"><span data-text="$wpm">${session.wpm}</span><small>WPM</small></span>
    </div>
    <div class="stat-card">
      <span class="stat-label">Accuracy</span>
      <span class="stat-value"><span data-text="$accuracy">${Math.round(session.accuracy * 100)}</span><small>%</small></span>
    </div>
    <div class="stat-card">
      <span class="stat-label">Keystrokes</span>
      <span class="stat-value" data-text="$keystrokes">0</span>
    </div>
    <div class="stat-card">
      <span class="stat-label">Status</span>
      <span id="checkpoint-state" class="stat-badge" data-testid="checkpoint-state" data-text="$checkpointState">saved</span>
    </div>
  </div>`

export const exportLinkFragment = (bookmarkId: string): string =>
  `<a id="export-link" data-testid="export-link" href="/bookmarks/${encodeURIComponent(bookmarkId)}/export" class="btn btn-secondary">Download Snapshot</a>`

export const typingPaneHtml = (chunk: Chunk, session: TypingSession): string => `
  <section id="typing-pane" data-testid="typing-pane" class="typing-stage"
    data-signals="{typed: '', keystrokes: 0, chunkLength: ${chunk.content.length}, sessionId: '${escapeHtml(session.id)}'}">
    
    <header class="stage-header">
      <div class="stage-meta">
        <span class="badge-pill">Section ${chunk.ordinal}</span>
        <span class="meta-words">${chunk.wordCount} words</span>
      </div>
      <h2 data-testid="chunk-heading" class="stage-title">${escapeHtml(chunk.heading)}</h2>
    </header>

    ${statsFragment(session)}

    <div class="text-card">
      <div class="card-caption">Target Text to Type</div>
      <pre id="chunk-source" data-star-ignore data-testid="chunk-source" class="chunk-display">${escapeHtml(chunk.content)}</pre>
    </div>

    <div class="input-card">
      <div class="card-caption">Typing Arena</div>
      <textarea id="typing-input" data-testid="typing-input" data-bind-typed spellcheck="false"
        placeholder="Type the section above..."
        class="typing-textarea"
        data-on-input="$keystrokes = $keystrokes + 1"
        data-attr-aria-invalid="$accuracy < 0.95"></textarea>
    </div>

    <div id="checkpoint-ticker"
      data-on-interval__duration.${config.checkpointMs}ms="$typed.length > 0 && @post('/typing-sessions/${encodeURIComponent(session.id)}/checkpoint')"></div>

    <footer class="stage-actions">
      <button id="finish-chunk" data-testid="finish-chunk" class="btn btn-primary"
        data-attr-disabled="$typed.length < $chunkLength"
        data-on-click="@post('/typing-sessions/${encodeURIComponent(session.id)}/complete')">
        Finish Section
      </button>
    </footer>
  </section>
`

export const teachStatusHtml = (turn: TeachTurn): string =>
  `<span id="teach-status-${escapeHtml(turn.id)}" data-testid="teach-status" data-status="${escapeHtml(turn.stage)}">${escapeHtml(turn.stage)}</span>`

export const mentorFeedbackHtml = (turn: TeachTurn): string =>
  `<div id="mentor-feedback-${escapeHtml(turn.id)}" data-testid="mentor-feedback">${escapeHtml(turn.mentorFeedback)}</div>`

export const teachCardHtml = (turn: TeachTurn): string => {
  const signal = `answer${turn.questionIndex + 1}`
  return `<div id="teach-card-${escapeHtml(turn.id)}" data-testid="teach-card"
    data-question-id="${escapeHtml(turn.question.id)}" data-status="${escapeHtml(turn.stage)}"
    data-signals-${signal}="''">
    ${teachStatusHtml(turn)}
    <h3 data-testid="teach-question">${escapeHtml(turn.question.text)}</h3>
    <textarea id="teach-answer-${escapeHtml(turn.id)}" data-testid="teach-answer" data-bind-${signal}
      placeholder="Answer in your own words"></textarea>
    <button id="mentor-submit-${turn.questionIndex + 1}" data-testid="mentor-submit"
      data-on-click="@post('/teach-turns/${encodeURIComponent(turn.id)}/answer')">Submit answer</button>
    <button id="mentor-skip-${turn.questionIndex + 1}" data-testid="mentor-skip"
      data-on-click="@post('/teach-turns/${encodeURIComponent(turn.id)}/skip')">Skip &amp; reveal</button>
    ${mentorFeedbackHtml(turn)}
  </div>`
}

export const teachPaneHtml = (turns: ReadonlyArray<TeachTurn>): string =>
  `<section id="teach-turn" data-testid="teach-turn">
    ${turns.length === 0 ? '<p data-testid="teach-empty">Finish the chunk to unlock teach turns.</p>' : turns.map(teachCardHtml).join("\n")}
  </section>`

export interface LayoutOptions {
  readonly bookmarks: ReadonlyArray<Bookmark>
  readonly chunks: ReadonlyArray<Chunk>
  readonly firstChunkByBookmark: Readonly<Record<string, string>>
  readonly typingHtml?: string
  readonly teachHtml?: string
  readonly exportBookmarkId?: string
}

export const layoutPage = (options: LayoutOptions): string => `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>Kaiboard — Type to Learn</title>
  <script type="module" src="/static/datastar.js"></script>
  <style>
    *, *::before, *::after {
      box-sizing: border-box;
      min-width: 0;
    }

    :root {
      interpolate-size: allow-keywords;
      scrollbar-gutter: stable;
      text-wrap: pretty;
      overflow-wrap: break-word;
      font-synthesis: none;
      -webkit-font-smoothing: antialiased;
      -moz-osx-font-smoothing: grayscale;
      -webkit-text-size-adjust: 100%;
      -webkit-tap-highlight-color: transparent;
      color-scheme: light dark;

      --bg: oklch(0.985 0.005 240);
      --bg-card: oklch(1 0 0);
      --bg-subtle: oklch(0.96 0.008 240);
      --text: oklch(0.18 0.015 240);
      --text-muted: oklch(0.48 0.02 240);
      --border: oklch(0.88 0.01 240);
      --primary: oklch(0.55 0.20 245);
      --primary-hover: oklch(0.48 0.22 245);
      --primary-text: oklch(0.99 0 0);
      --success: oklch(0.62 0.17 145);
      --error: oklch(0.58 0.22 25);
      --font-mono: ui-monospace, "SF Mono", "Cascadia Code", Menlo, Monaco, Consolas, monospace;
      --font-sans: system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
      --radius-lg: 16px;
      --radius-md: 10px;
      --radius-sm: 6px;
    }

    @media (prefers-color-scheme: dark) {
      :root {
        --bg: oklch(0.14 0.012 240);
        --bg-card: oklch(0.19 0.015 240);
        --bg-subtle: oklch(0.24 0.018 240);
        --text: oklch(0.94 0.005 240);
        --text-muted: oklch(0.64 0.015 240);
        --border: oklch(0.28 0.018 240);
        --primary: oklch(0.68 0.18 245);
        --primary-hover: oklch(0.76 0.18 245);
        --primary-text: oklch(0.12 0.01 240);
        --success: oklch(0.72 0.16 145);
        --error: oklch(0.68 0.20 25);
      }
    }

    body {
      margin: 0;
      min-height: 100svh;
      background-color: var(--bg);
      color: var(--text);
      font-family: var(--font-sans);
      display: flex;
      flex-direction: column;
    }

    h1, h2, h3, h4 {
      text-wrap: balance;
    }

    input, textarea, select {
      font-size: max(16px, 1rem);
    }

    button, a, [role="button"] {
      touch-action: manipulation;
    }

    button, [role="button"] {
      user-select: none;
      -webkit-user-select: none;
    }

    :focus-visible {
      outline: max(2px, 0.08em) solid var(--primary);
      outline-offset: 0.2em;
    }

    button:active, .btn:active {
      transform: scale(0.97);
    }

    @media (prefers-reduced-motion: no-preference) {
      button, .btn, input, textarea, a {
        transition: transform 160ms ease-out, background-color 160ms ease-out, border-color 160ms ease-out, color 160ms ease-out;
      }
    }

    .app-header {
      padding-block: clamp(1rem, 2vh, 1.35rem);
      padding-inline: clamp(1rem, 3vw, 2.5rem);
      background: var(--bg-card);
      border-block-end: 1px solid var(--border);
    }

    .header-container {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      justify-content: space-between;
      gap: 1.25rem;
      max-width: 82rem;
      margin-inline: auto;
    }

    .brand-wrapper {
      display: flex;
      flex-direction: column;
      gap: 0.2rem;
    }

    .brand-title {
      margin: 0;
      font-size: clamp(1.35rem, 1.2rem + 0.6vw, 1.85rem);
      font-weight: 800;
      letter-spacing: -0.03em;
      color: var(--primary);
    }

    .brand-tagline {
      margin: 0;
      font-size: 0.8125rem;
      color: var(--text-muted);
    }

    .paste-form {
      display: flex;
      align-items: center;
      gap: 0.6rem;
      flex: 1;
      max-width: 36rem;
    }

    .url-input {
      flex: 1;
      padding-block: 0.6rem;
      padding-inline: 0.85rem;
      border: 1px solid var(--border);
      border-radius: var(--radius-sm);
      background: var(--bg);
      color: var(--text);
      font-family: var(--font-sans);
    }

    .btn {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      padding-block: 0.6rem;
      padding-inline: 1.15rem;
      border-radius: var(--radius-sm);
      font-weight: 600;
      font-size: 0.9375rem;
      text-decoration: none;
      cursor: pointer;
      border: 1px solid transparent;
      white-space: nowrap;
    }

    .btn-primary {
      background: var(--primary);
      color: var(--primary-text);
    }

    .btn-secondary {
      background: var(--bg-card);
      color: var(--text);
      border-color: var(--border);
    }

    @media (hover: hover) and (pointer: fine) {
      .btn-primary:hover {
        background: var(--primary-hover);
      }
      .btn-secondary:hover {
        background: var(--bg-subtle);
      }
      .bookmark-item:hover, .chunk-item:hover {
        background: color-mix(in oklch, var(--primary) 8%, var(--bg-card));
        border-color: color-mix(in oklch, var(--primary) 35%, var(--border));
      }
    }

    .btn:disabled, button:disabled {
      opacity: 0.5;
      cursor: not-allowed;
      transform: none;
    }

    .ingest-badge {
      display: inline-flex;
      align-items: center;
      gap: 0.4rem;
      font-size: 0.8125rem;
      font-weight: 500;
      color: var(--text-muted);
    }

    .status-indicator {
      inline-size: 0.55rem;
      block-size: 0.55rem;
      border-radius: 999px;
      background: var(--text-muted);
    }

    [data-state="ready"] .status-indicator {
      background: var(--success);
    }

    [data-state="failed"] .status-indicator {
      background: var(--error);
    }

    .status-error {
      color: var(--error);
    }

    .app-layout {
      display: grid;
      grid-template-columns: minmax(280px, 340px) minmax(0, 1fr);
      gap: clamp(1rem, 2vw, 2.25rem);
      max-width: 82rem;
      inline-size: 100%;
      margin-inline: auto;
      padding-block: clamp(1.25rem, 2.5vh, 2rem);
      padding-inline: clamp(1rem, 3vw, 2.5rem);
      flex: 1;
    }

    @media (max-width: 840px) {
      .app-layout {
        grid-template-columns: 1fr;
      }
    }

    .sidebar-library {
      display: flex;
      flex-direction: column;
      gap: 1.5rem;
    }

    .library-card {
      background: var(--bg-card);
      border: 1px solid var(--border);
      border-radius: var(--radius-lg);
      padding-block: 1.15rem;
      padding-inline: 1.25rem;
      display: flex;
      flex-direction: column;
      gap: 0.85rem;
      box-shadow: 0 2px 12px -6px color-mix(in oklch, var(--text) 8%, transparent);
    }

    .library-title {
      margin: 0;
      font-size: 0.8125rem;
      font-weight: 700;
      text-transform: uppercase;
      letter-spacing: 0.06em;
      color: var(--text-muted);
    }

    .item-list {
      display: flex;
      flex-direction: column;
      gap: 0.55rem;
    }

    .empty-hint {
      font-size: 0.875rem;
      color: var(--text-muted);
      padding-block: 0.5rem;
    }

    .bookmark-item, .chunk-item {
      display: flex;
      flex-direction: column;
      gap: 0.35rem;
      padding-block: 0.65rem;
      padding-inline: 0.85rem;
      border-radius: var(--radius-sm);
      border: 1px solid color-mix(in oklch, var(--border) 70%, transparent);
      background: var(--bg);
      text-decoration: none;
      color: inherit;
    }

    .item-link {
      color: var(--text);
      text-decoration: none;
      font-weight: 600;
      font-size: 0.9375rem;
      line-height: 1.35;
    }

    .chunk-num {
      color: var(--primary);
      margin-inline-end: 0.2rem;
    }

    .item-meta {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 0.5rem;
      font-size: 0.75rem;
      color: var(--text-muted);
    }

    .truncate-url {
      overflow: clip;
      text-overflow: ellipsis;
      white-space: nowrap;
      max-inline-size: 12rem;
    }

    .badge-status, .badge-progress {
      font-family: var(--font-mono);
      font-size: 0.7rem;
      padding-block: 0.15rem;
      padding-inline: 0.45rem;
      border-radius: 4px;
      background: var(--bg-subtle);
      border: 1px solid var(--border);
      text-transform: uppercase;
    }

    .main-content {
      display: flex;
      flex-direction: column;
    }

    .typing-stage {
      background: var(--bg-card);
      border: 1px solid var(--border);
      border-radius: var(--radius-lg);
      padding-block: clamp(1.25rem, 2vh, 2rem);
      padding-inline: clamp(1.25rem, 2.5vw, 2.25rem);
      display: flex;
      flex-direction: column;
      gap: 1.25rem;
      box-shadow: 0 4px 20px -8px color-mix(in oklch, var(--text) 10%, transparent);
    }

    .typing-empty-stage {
      background: var(--bg-card);
      border: 1px dashed var(--border);
      border-radius: var(--radius-lg);
      padding-block: 4rem;
      padding-inline: 2rem;
      display: flex;
      align-items: center;
      justify-content: center;
      text-align: center;
    }

    .empty-prompt h2 {
      margin: 0;
      font-size: 1.5rem;
      font-weight: 700;
    }

    .empty-prompt p {
      color: var(--text-muted);
      margin-block-start: 0.5rem;
    }

    .stage-header {
      display: flex;
      flex-direction: column;
      gap: 0.4rem;
    }

    .stage-meta {
      display: flex;
      align-items: center;
      gap: 0.6rem;
      font-size: 0.8125rem;
    }

    .badge-pill {
      background: color-mix(in oklch, var(--primary) 15%, transparent);
      color: var(--primary);
      padding-block: 0.2rem;
      padding-inline: 0.6rem;
      border-radius: 999px;
      font-weight: 700;
      font-size: 0.75rem;
      letter-spacing: 0.04em;
      text-transform: uppercase;
    }

    .meta-words {
      color: var(--text-muted);
    }

    .stage-title {
      margin: 0;
      font-size: clamp(1.35rem, 1.2rem + 0.6vw, 1.75rem);
      font-weight: 800;
      letter-spacing: -0.02em;
    }

    .stats-bar {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(min(100%, 7.5rem), 1fr));
      gap: 0.75rem;
      margin-block: 0.5rem;
    }

    .stat-card {
      background: var(--bg-subtle);
      border: 1px solid var(--border);
      border-radius: var(--radius-md);
      padding-block: 0.75rem;
      padding-inline: 1rem;
      display: flex;
      flex-direction: column;
      gap: 0.25rem;
    }

    .stat-label {
      font-size: 0.75rem;
      font-weight: 700;
      text-transform: uppercase;
      letter-spacing: 0.06em;
      color: var(--text-muted);
    }

    .stat-value {
      font-family: var(--font-mono);
      font-size: clamp(1.4rem, 1.25rem + 0.6vw, 1.85rem);
      font-weight: 800;
      font-variant-numeric: tabular-nums;
      line-height: 1.1;
    }

    .stat-value small {
      font-size: 0.8125rem;
      font-weight: 500;
      color: var(--text-muted);
      margin-inline-start: 0.25rem;
    }

    .stat-badge {
      font-family: var(--font-mono);
      font-size: 0.9375rem;
      font-weight: 700;
      color: var(--success);
      text-transform: uppercase;
      margin-block-start: 0.35rem;
    }

    .text-card, .input-card {
      display: flex;
      flex-direction: column;
      gap: 0.4rem;
    }

    .card-caption {
      font-size: 0.75rem;
      font-weight: 700;
      text-transform: uppercase;
      letter-spacing: 0.05em;
      color: var(--text-muted);
    }

    .chunk-display {
      font-family: var(--font-mono);
      font-size: clamp(1.05rem, 0.95rem + 0.35vw, 1.25rem);
      line-height: 1.8;
      letter-spacing: 0.02em;
      background: color-mix(in oklch, var(--text) 3%, var(--bg-card));
      border: 1px solid color-mix(in oklch, var(--text) 12%, transparent);
      border-radius: var(--radius-md);
      padding-block: clamp(1rem, 1.5vh, 1.5rem);
      padding-inline: clamp(1rem, 1.5vw, 1.5rem);
      margin: 0;
      white-space: pre-wrap;
      user-select: none;
      max-block-size: 18rem;
      overflow-y: auto;
    }

    .typing-textarea {
      font-family: var(--font-mono);
      font-size: clamp(1.05rem, 0.95rem + 0.35vw, 1.25rem);
      line-height: 1.8;
      letter-spacing: 0.02em;
      inline-size: 100%;
      min-block-size: 7.5rem;
      padding-block: clamp(0.85rem, 1.2vh, 1.25rem);
      padding-inline: clamp(0.85rem, 1.2vw, 1.25rem);
      border: 2px solid var(--border);
      border-radius: var(--radius-md);
      background: var(--bg);
      color: var(--text);
      resize: vertical;
    }

    .stage-actions {
      display: flex;
      align-items: center;
      justify-content: flex-end;
      gap: 0.85rem;
      margin-block-start: 0.5rem;
    }
  </style>
</head>
<body ${commonSignals()}>
  <header class="app-header">
    <div class="header-container">
      <div class="brand-wrapper">
        <h1 class="brand-title">Kaiboard</h1>
        <p class="brand-tagline">Keybr-inspired typing tutor for tech posts</p>
      </div>
      <form id="bookmark-paste-form" data-testid="bookmark-paste-form" class="paste-form" data-on-submit__prevent="@post('/bookmarks')">
        <input id="bookmark-url" data-testid="bookmark-url" data-bind-url placeholder="https://example.com/article" aria-label="Bookmark URL" class="url-input" />
        <button type="submit" data-testid="paste-bookmark" class="btn btn-primary">Add Article</button>
      </form>
      ${ingestStatusFragment("idle")}
      <a id="export-link" data-testid="export-link" href="/bookmarks/${encodeURIComponent(options.exportBookmarkId ?? "")}/export"
        class="btn btn-secondary" data-show="$exportReady">Download Snapshot</a>
    </div>
  </header>
  <main class="app-layout">
    <aside class="sidebar-library">
      <section class="library-card">
        <h2 class="library-title">Saved Articles</h2>
        ${bookmarkListFragment(options.bookmarks, options.firstChunkByBookmark)}
      </section>
      <section class="library-card">
        <h2 class="library-title">Article Chunks</h2>
        ${chunkListFragment(options.chunks)}
      </section>
    </aside>
    <div id="typing-pane-host" class="main-content">
      ${options.typingHtml ?? '<section id="typing-pane" data-testid="typing-pane" class="typing-empty-stage"><div class="empty-prompt"><h2>Ready to practice?</h2><p data-testid="typing-empty">Select a chunk on the left or paste an article URL to start typing.</p></div></section>'}
    </div>
  </main>
</body>
</html>`
