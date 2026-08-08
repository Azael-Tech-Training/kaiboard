# Ticket: Data Model Design

## Type: grilling

## Status: resolved

## Blocked by: 02

## Question

What is the core data model for Kaiboard? Design the entities and relationships:

- User accounts and authentication
- Tutorial content (scraped articles)
- User progress and typing history
- Bookmarks and saved content

Consider:
- What database (PostgreSQL? SQLite? MongoDB?)
- How to store tutorial content (markdown in DB? files? S3?)
- How to track user progress across sessions
- How to handle different content types (web posts)

## Answer

**Database split:**
- PostgreSQL: user accounts, progress, bookmarks
- Filesystem: article content (markdown files + YAML frontmatter)

**User accounts:**
- OAuth only (Google + GitHub)
- No email/password

**Progress tracking:**
- Per-session stats: WPM, accuracy, time spent
- Cumulative stats: overall WPM, accuracy over time, topics mastered

**Bookmarks:**
- On-demand scraping (scrape when user opens bookmark)

**Entities:**
1. **Users** - id, email, name, avatar, created_at
2. **Bookmarks** - id, user_id, url, title, scraped_at, status, topics
3. **Sessions** - id, user_id, bookmark_id, started_at, duration, wpm, accuracy
4. **Progress** - user_id, topic, total_time, avg_wpm, avg_accuracy, sessions_count