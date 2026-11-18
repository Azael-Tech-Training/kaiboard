import type { Bookmark, Chunk } from "./domain.js"
import { questionsFor } from "./mentor.js"
import { scrapeToChunks, slugify } from "./scraper.js"

export const FIXTURE_URL = "https://example.test/articles/fan-out-fan-in"
export const FIXTURE_BOOKMARK_ID = slugify(FIXTURE_URL)
export const FIXTURE_CHUNK_1 = `${FIXTURE_BOOKMARK_ID}-01`
export const FIXTURE_CHUNK_2 = `${FIXTURE_BOOKMARK_ID}-02`
export const FIXTURE_SPLIT = { targetWords: 60, maxWords: 120 } as const

export const FIXTURE_HTML = `<!doctype html>
<html><head><title>Fan-out / Fan-in</title></head><body><article>
<h1>Fan-out / Fan-in</h1>
<p>Fan-out sends work to many workers, and fan-in merges their results into one stream. This pattern keeps each worker small, replaceable, and easy to reason about when a pipeline grows beyond a single machine.</p>
<h2>Why it matters</h2>
<p>Without a merge step, a pipeline leaves results scattered across workers. Fan-in gives you a single place to handle errors and ordering. Workers can fail independently without stopping the whole job, and the merge point decides what to retry.</p>
</article></body></html>`

export const fixtureHtmlFor = (url: string): string => FIXTURE_HTML.replace("Fan-out / Fan-in", `Fixture: ${url}`)

export interface FixtureData {
  readonly bookmark: Bookmark
  readonly chunks: ReadonlyArray<Chunk>
}

export const buildFixtureData = (now: number): FixtureData => {
  const outcome = scrapeToChunks(FIXTURE_URL, FIXTURE_HTML, FIXTURE_SPLIT)
  if (outcome._tag !== "Ok") throw new Error(`fixture scrape failed: ${outcome.reason}`)
  const { title, chunks } = outcome.result
  return {
    bookmark: {
      id: FIXTURE_BOOKMARK_ID,
      url: FIXTURE_URL,
      title,
      status: "ready",
      createdAt: now
    },
    chunks: chunks.map((chunk) => ({
      ...chunk,
      bookmarkId: FIXTURE_BOOKMARK_ID,
      progress: "unattempted" as const,
      questions: questionsFor({ id: chunk.id, heading: chunk.heading, content: chunk.content }),
      similarResources: []
    }))
  }
}
