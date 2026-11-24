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
