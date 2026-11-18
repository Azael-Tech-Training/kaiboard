import { assert, describe, it } from "vitest"
import { FIXTURE_HTML, FIXTURE_URL } from "../src/fixtures.js"
import { scrapeToChunks, slugify, splitIntoChunks } from "../src/scraper.js"

describe("scraper", () => {
  it("slugifies URLs into stable Bookmark ids", () => {
    assert.equal(slugify(FIXTURE_URL), "example-test-articles-fan-out-fan-in")
  })

  it("splits fixture HTML into typed Chunks", () => {
    const outcome = scrapeToChunks(FIXTURE_URL, FIXTURE_HTML, { targetWords: 60, maxWords: 120 })
    assert.equal(outcome._tag, "Ok")
    if (outcome._tag !== "Ok") return
    assert.equal(outcome.result.chunks.length, 2)
    assert.ok(outcome.result.chunks.every((chunk) => chunk.wordCount > 0))
  })

  it("splits plain text by word budget", () => {
    const words = Array.from({ length: 150 }, (_, index) => `word${index}`).join(" ")
    const chunks = splitIntoChunks(words, "test", { targetWords: 60, maxWords: 80 })
    assert.ok(chunks.length >= 2)
    assert.ok(chunks.every((chunk) => chunk.wordCount <= 80))
  })
})
