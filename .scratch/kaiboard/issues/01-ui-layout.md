# Ticket: UI Layout and Split View Design

## Type: grilling

## Status: resolved

## Blocked by: (none)

## Question

What is the ideal split-view layout for Kaiboard? How should the tutorial content and live editor coexist on screen? What are the key UX decisions:

- How is the screen divided (50/50? resizable? collapsible?)
- What happens when there's no code block (tutorial text only)?
- How does the editor know which code block to run?
- What is the transition between typing text vs typing code?
- Should there be a "tutorial mode" vs "sandbox mode" toggle?

## Answer

**UI Layout: Focused Typing Interface (not split view)**

1. **Screen layout**: Focused typing area. Formatted markdown view while reading, switches to typing mode when user starts typing. No virtual keyboard by default (optional on hover for beginners).

2. **Progress tracking**: Per-character stats (WPM, accuracy) + per-topic stats (learning progress). Content-driven exercises from real blog posts, not random words.

3. **Content flow**:
   - User pastes URL → app scrapes → converts to markdown
   - User reads formatted content (headers, code blocks, tables visible)
   - User starts typing → switches to focused typing mode
   - Progress tracked per character and per topic

4. **Key decisions**:
   - No split view / live editor for now (future feature)
   - Content maintains learning thread (no algorithmic random words)
   - Virtual keyboard optional, hidden by default