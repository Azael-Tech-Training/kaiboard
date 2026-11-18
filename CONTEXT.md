# Kaiboard

A web-based platform for learning technical topics by typing through real articles, with a mentor rather than an autopilot.

## Language

**Bookmark**:
A URL the user pasted to learn from. Ingested via scrape → validation → transformation into typed chunks.
_Avoid_: link, favorite, saved article

**Chunk**:
A structural segment of a bookmarked article (~800–1,500 words, split at headings/code-block boundaries) that is the unit of typing and of teaching. Huge articles are a list of chunks, not one file.
_Avoid_: section, page, lesson

**Typing Session**:
One attempt to type a chunk, tracked per-keystroke (WPM, accuracy) and checkpointed to the server every 30s and on completion.
_Avoid_: practice session, run

**Teach Turn**:
The Q&A cycle that follows a chunk: 2–3 questions → user answer in own words → mentor feedback (hint / reveal) → optional similar-resource cards. Completion is optional; progress is `attempted` vs `mastered`.
_Avoid_: quiz, test, exercise

**Mentor Feedback**:
A vibe-mentoring response to a teach-turn answer — explains why, gives a hint first, reveals after two misses or on skip. Never grades strictly; always explainable and question-able.
_Avoid_: grading, scoring, evaluation

**Similar Resource**:
A public article/thread linked as "go deeper" for a chunk, found via research at ingest time and cached. Not scraped into a new bookmark unless the user opts in.
_Avoid_: related article, recommendation, enrichment

**Export Snapshot**:
A Markdown file with YAML frontmatter rendering the user's learned version of a bookmark: typed chunks + teach turns + similar resources + stats, downloadable or copyable to a site/GitHub.
_Avoid_: export, dump, post

**Vibe Committing**:
The practice that the user writes and commits every change themselves; the AI never writes for them. The AI may guide, the user remains responsible for what lands.
_Avoid_: vibe coding, auto-commit, autopilot

**Vibe Mentoring**:
The AI's role under vibe committing: it tells you what to do next, answers why, and stays question-able — you can challenge any guidance and it must justify itself. In Objective 1 it mentors prose/ideas inside teach turns; in Objective 2 it extends to code/sandbox.
_Avoid_: tutoring, coaching, AI teacher
