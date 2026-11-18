import { it } from "@effect/vitest"
import { SqliteClient } from "@effect/sql-sqlite-node"
import { Effect, Layer } from "effect"
import { assert, describe } from "vitest"
import { FIXTURE_URL } from "../src/fixtures.js"
import {
  ExportSnapshots,
  Ingest,
  LiveServices,
  TeachTurns,
  TypingSessions
} from "../src/services.js"
import { Store } from "../src/store.js"

const makeTestLayer = () => {
  const sqlLayer = SqliteClient.layer({ filename: ":memory:", disableWAL: true })
  const storeLayer = Store.layer.pipe(Layer.provide(sqlLayer))
  return LiveServices.pipe(Layer.provideMerge(storeLayer))
}

describe("vertical slice", () => {
  it.effect("ingests, types, teaches, and exports a Bookmark", () =>
    Effect.gen(function* () {
      const ingest = yield* Ingest
      const sessions = yield* TypingSessions
      const turns = yield* TeachTurns
      const exports = yield* ExportSnapshots
      const store = yield* Store

      const bookmark = yield* ingest.ingest(FIXTURE_URL)
      assert.equal(bookmark.status, "ready")

      const chunks = yield* store.listChunks(bookmark.id)
      assert.equal(chunks.length, 2)

      const chunk = chunks[0]
      if (!chunk) return assert.fail("missing first Chunk")

      const session = yield* sessions.start(chunk.id)
      const checkpointed = yield* sessions.checkpoint(session.id, chunk.content, chunk.content.length)
      assert.equal(checkpointed.accuracy, 1)
      assert.ok(checkpointed.wpm > 0)

      const teachTurns = yield* turns.forChunk(chunk.id, session.id)
      assert.equal(teachTurns.length, 3)

      const firstTurn = teachTurns[0]
      if (!firstTurn) return assert.fail("missing first Teach Turn")
      const answered = yield* turns.answer(firstTurn.id, "fan out then fan in")
      assert.equal(answered.answer, "fan out then fan in")
      assert.notEqual(answered.stage, "awaiting-answer")

      const markdown = yield* exports.render(bookmark.id)
      assert.ok(markdown.includes(bookmark.title))
      assert.ok(markdown.includes(chunk.heading))
      assert.ok(markdown.includes(firstTurn.question.text))
    }).pipe(Effect.provide(makeTestLayer())))
})
