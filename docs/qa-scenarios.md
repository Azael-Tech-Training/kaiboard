# QA Scenarios

Kaiboard acceptance scenarios. E2E specs in `e2e/` reference these IDs via `QA-Scenario: docs/qa-scenarios.md#qa-sc-XXX`.

## qa-sc-101 — Keybr Main Screen Layout & Calibration Status

Given the Go-backed Keybr touch typing engine is running.
When the user visits the home practice page.
Then the SSE live status displays "Live Connected", the metrics strip shows Speed, Accuracy, and Score, the 26-key progression strip shows initial keys (E, N, I, A, R, L) unlocked, the current target key is "E", and the SVG keyboard displays key guides.

## qa-sc-102 — Keystroke Accuracy, Streak & Live Speed

Given a freshly loaded typing lesson with active target character.
When the user types the expected character matching the lesson text.
Then the character highlights in hit style, the cursor advances, the live speed and accuracy update, and the accuracy streak counter increments.

## qa-sc-103 — Keybr Strict Error Penalty & Target Key Guidance

Given an active typing lesson.
When the user presses an incorrect key.
Then the cursor does not advance, the current character turns red, the pressed key on the SVG keyboard flashes an error indicator, and the accuracy streak resets.

## qa-sc-104 — Lesson Reset & Skip Controls

Given a typing lesson in progress with partial progress or errors.
When the user clicks the reset button or triggers Ctrl+Left Arrow.
Then the lesson resets to index 0 with streak cleared.
When the user clicks the skip button or triggers Ctrl+Right Arrow.
Then a new practice text is generated and loaded into the buffer.

## qa-sc-105 — Virtual SVG Keyboard & Dark/Light Theme Toggle

Given the main practice screen.
When the user clicks the keyboard toggle button.
Then the SVG keyboard hides or reveals.
When the user clicks the theme toggle button.
Then the html document toggles between `data-theme="light"` and `data-theme="dark"`.

## qa-sc-106 — Lesson Completion & Progression

Given the user is on the final characters of a practice lesson.
When the user types the remaining characters correctly to complete the text.
Then a completion request is submitted, user state updates with lesson speed and score, daily goal progress advances, and the next lesson loads automatically.

## qa-sc-201 — Scrape a Bookmark URL into Typable Subtitle Checkpoints

Given the user switches to the Bookmarks tab.
When the user enters `https://sockpuppet.org/blog/2026/08/20/stop-making-tuis/` (or clicks the Example button) and scrapes it.
Then the article is scraped into typable ASCII checkpoints organized by subtitles/sections, the Checkpoint Stage Map renders all checkpoint nodes, the first checkpoint text loads into the typing buffer, and inline source links appear in the Rabbit Holes deck.

## qa-sc-202 — Type a Checkpoint, Discover Inline Rabbit Holes & Earn Gamelogy Rewards

Given `Stop Making TUIs` is loaded at Checkpoint 1 containing an inline link (`MDV.app`).
When the user types the full checkpoint text accurately.
Then crossing the inline link marks the Rabbit Hole as `Discovered` (+15 XP), completing the checkpoint lights the bonfire node with stars, displays the Checkpoint Cleared banner with XP and combo multiplier, unlocks the `First Bonfire Lit` badge, and updates the Gamelogy HUD.

## qa-sc-203 — Dive Down a Rabbit Hole & Surface via Breadcrumbs

Given Checkpoint 1 of `Stop Making TUIs` shows the `MDV.app` Rabbit Hole card.
When the user clicks `Dive` on the `MDV.app` Rabbit Hole.
Then the linked URL is scraped as a Depth 1 child quest, the Explorer XP increases (+50 XP), the `Down the Rabbit Hole` badge unlocks, the breadcrumb trail displays `Depth 0: Stop Making TUIs -> Depth 1: MDV.app`, and clicking the Depth 0 breadcrumb returns to the parent quest.

## qa-sc-204 — Navigate Subtitle Checkpoints via Bonfire Stage Map

Given a multi-checkpoint Bookmark Quest is open.
When the user clicks Checkpoint 2 (`But First, A Word About CLIs and TUIs`) on the stage map.
Then the checkpoint title updates to that subtitle, the typing buffer loads that checkpoint's typable text, and the Rabbit Holes deck updates to show links belonging to Checkpoint 2 (`Ratatui`).

## qa-sc-205 — Bookmark Library Overview, Multi-Link Queue & Refresh Persistence

Given the user opens the Bookmarks section and adds `Stop Making TUIs`.
When the user adds a second URL (`https://ratatui.rs/`) using `+ Add to Queue`, completes a checkpoint, filters the library, and reloads the browser page.
Then the Bookmark Library displays both saved links with their URLs, checkpoint progress percentages, and aggregate progress bar, stays on the Bookmarks section after reload, and preserves all saved links and progress.

## qa-sc-206 — Visual Artifacts Gameology: Inspect & Claim Images in Posts

Given `Stop Making TUIs` is scraped and its first checkpoint includes an embedded screenshot (`SCR-MDV.png`).
When the user clicks `Inspect & Claim` on the Visual Artifact card, enters an observation note in the lightbox, and claims the artifact.
Then the artifact status changes to `Collected`, Gamelogy XP increases by 25 XP, the `Visual Archivist` badge unlocks, and the observation note is saved into the bookmark's written Markdown output file.

## qa-sc-207 — VS Code File Explorer (Cmd+B / Ctrl+B), Folders & Written Output File Viewer

Given the user presses `Control+b` (or `Meta+b`) to open the VS Code-style File Explorer sidebar.
When the user creates a custom folder `Papers`, adds a bookmark into `Papers`, and clicks the generated `.md` file in the Explorer tree.
Then the Explorer displays `Papers` containing the bookmark's `.md` output file, clicking it opens the Output File Viewer modal showing YAML frontmatter and checkpoints, and pressing `Control+b` toggles the Explorer closed again.

## qa-sc-208 — Scrape X Posts & PDFs with Source Tags, Useless Tags & Filtering

Given the user is in the Bookmarks section.
When the user scrapes the X article example (`https://x.com/danhollick/status/2126247678971437136`) and the PDF example (`https://www.cs.unc.edu/techreports/86-020.pdf`), re-rolls a useless tag, and clicks the `X` and `PDF` source filter chips.
Then each bookmark is auto-tagged with its source tag (`x` or `pdf`) plus a playful useless tag, re-rolling updates the useless tag, the X article shows its extracted images and subtitle checkpoints, and source filter chips isolate matching bookmarks cleanly.

## qa-sc-209 — Separated Bookmarks Library, Practice Prefilled with Formatted Blocks & Right-Side Gadgets

Given the user is on a desktop viewport.
When the user visits the Bookmarks tab.
Then only bookmark ingestion, library cards, and reading progress KPIs are displayed while the typing canvas, virtual keyboard, and Quest Gadgets rail remain hidden.
When the user scrapes or opens a bookmark containing nested lists and blockquotes (such as `MDV.app` Checkpoint 2).
Then the app switches to the Practice tab prefilled with the website's formatted blocks (paragraphs, multi-level indented list items, and blockquotes), renders Rabbit Holes, Visual Artifacts, and Easter Eggs in the right-side Gadgets rail beside the typing canvas, and advances smoothly across formatted blocks when pressing Space.

## qa-sc-301 — Mobile Responsive View: Typing Disabled & Bookmark Link Recording Enabled

Given the user opens Kaiboard on a mobile viewport (e.g. 390x844).
When the page loads.
Then the touch typing canvas, virtual SVG keyboard, practice metrics, and Practice tab are hidden/disabled, a Mobile Bookmark Mode notice is displayed, and the user can paste and save new bookmark links, view saved links, filter by source, open the slide-over Explorer drawer to create folders, and inspect Markdown outputs without triggering typing input.

## qa-sc-302 — Google Auth Gate, Legacy Owner Data Linking & Multi-Account Bookmark Isolation

Given Kaiboard is running with Google Auth enabled and pre-existing legacy bookmark data on disk linked to `KAIBOARD_OWNER_EMAIL`.
When an unauthenticated user visits the app.
Then the Google Sign-In gate is displayed and protected API requests return 401.
When the owner signs in with their Google account.
Then their account inherits all pre-existing bookmarks intact.
When a second Google account signs in on a separate browser context.
Then the second account starts with an isolated empty bookmark library, can add its own bookmarks without affecting the owner's library, and signing out returns to the Google Sign-In gate.
