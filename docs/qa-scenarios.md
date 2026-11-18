# QA scenarios

Kaiboard acceptance scenarios. E2E specs reference these IDs with `QA-Scenario: docs/qa-scenarios.md#qa-sc-00N`.

## qa-sc-001 — Paste a Bookmark URL

Given a fresh Kaiboard app with fixture scraping enabled and an empty database.
When the user pastes `https://example.test/articles/fan-out-fan-in` into the bookmark URL field and submits.
Then a Bookmark with status `ready` is shown, two Chunks are listed, and the ingest status is `ready`.

## qa-sc-002 — List persisted Bookmarks

Given qa-sc-001 has created a Bookmark and Chunks.
When the user reloads the app page.
Then the Bookmark and both Chunks are still listed from SQLite.

## qa-sc-003 — Open a Chunk

Given qa-sc-001 has created Chunks.
When the user opens the first Chunk.
Then the typing pane shows the Chunk heading and source text, and a Typing Session is started.

## qa-sc-004 — Type a Chunk

Given qa-sc-003 has started a Typing Session.
When the user types the Chunk source into the typing input and waits for a checkpoint.
Then checkpoint stats show a non-zero WPM and 100% accuracy, and the finish action is enabled.

## qa-sc-005 — Complete a Typing Session

Given qa-sc-004 has typed the Chunk.
When the user clicks the finish chunk action.
Then the typing session completes and the export snapshot link becomes available.

## qa-sc-006 — Export Snapshot

Given qa-sc-001 and qa-sc-005 have created a Bookmark, Chunks, and a completed Typing Session.
When the user opens the Export Snapshot link for the Bookmark.
Then a Markdown document is returned containing the Bookmark title and Chunk headings.
