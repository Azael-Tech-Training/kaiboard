import { Effect, Result } from "effect"
import { HttpRouter, HttpServerRequest, HttpServerResponse } from "effect/http"
import { readFileSync } from "node:fs"
import { resolve } from "node:path"
import { config, nowMs } from "./config.js"
import type { Chunk } from "./domain.js"
import { errorResponse, htmlResponse, jsonResponse, markdownResponse, param, parseBodyParams, sseResponse } from "./http.js"
import {
  ExportSnapshots,
  Ingest,
  TeachTurns,
  TypingSessions
} from "./services.js"
import { Store } from "./store.js"
import {
  bookmarkListFragment,
  chunkListFragment,
  exportLinkFragment,
  ingestStatusFragment,
  layoutPage,
  mentorFeedbackHtml,
  statsFragment,
  teachStatusHtml,
  teachPaneHtml,
  typingPaneHtml
} from "./views.js"

const datastarBundle = (): string =>
  readFileSync(resolve("node_modules/@starfederation/datastar/dist/datastar.js"), "utf8")

const firstChunkMap = (chunks: ReadonlyArray<Chunk>): Readonly<Record<string, string>> =>
  Object.fromEntries(chunks.map((chunk) => [chunk.bookmarkId, chunk.id]))

const listFragments = (store: Store["Service"]) =>
  Effect.gen(function* () {
    const bookmarks = yield* store.listBookmarks()
    const grouped = yield* Effect.forEach(bookmarks, (bookmark) => store.listChunks(bookmark.id))
    const chunks = grouped.flat()
    return { bookmarks, chunks, firstChunkByBookmark: firstChunkMap(chunks) }
  })

const queryParam = (request: HttpServerRequest.HttpServerRequest, key: string): string => {
  try {
    return new URL(request.url, "http://localhost").searchParams.get(key) ?? ""
  } catch {
    return ""
  }
}

export const Routes = HttpRouter.use(
  Effect.fn(function* (router) {
    yield* router.add("GET", "/health", Effect.succeed(HttpServerResponse.text("ok")))

    yield* router.add("GET", "/static/datastar.js", () =>
      Effect.try(() => datastarBundle()).pipe(
        Effect.map((body) => HttpServerResponse.text(body, { contentType: "text/javascript" })),
        Effect.catch(() => Effect.succeed(errorResponse(404, "not found")))
      ))

    yield* router.add("GET", "/", Effect.gen(function* () {
      const store = yield* Store
      const lists = yield* listFragments(store)
      return htmlResponse(layoutPage(lists))
    }))

    yield* router.add("POST", "/bookmarks", (request) =>
      Effect.gen(function* () {
        const params = yield* parseBodyParams(request)
        const url = param(params, "url")
        const ingest = yield* Ingest
        const store = yield* Store

        const outcome = yield* ingest.ingest(url).pipe(
          Effect.result
        )
        const lists = yield* listFragments(store)

        if (Result.isFailure(outcome)) {
          const failure = outcome.failure
          const message = failure._tag === "InvalidUrl"
            ? "Enter a valid http(s) URL"
            : `Scrape failed: ${failure.reason}`
          return sseResponse(
            [
              { selector: "#ingest-status", html: ingestStatusFragment("failed", message), mode: "outer" },
              { selector: "#bookmark-list", html: bookmarkListFragment(lists.bookmarks, lists.firstChunkByBookmark) },
              { selector: "#chunk-list", html: chunkListFragment(lists.chunks) }
            ],
            { ingestStatus: "failed", ingestError: message }
          )
        }

        const bookmark = outcome.success
        return sseResponse(
          [
            { selector: "#ingest-status", html: ingestStatusFragment("ready"), mode: "outer" },
            { selector: "#bookmark-list", html: bookmarkListFragment(lists.bookmarks, lists.firstChunkByBookmark) },
            { selector: "#chunk-list", html: chunkListFragment(lists.chunks) }
          ],
          { url: "", ingestStatus: "ready", ingestError: "", bookmarkId: bookmark.id }
        )
      }))

    yield* router.add("GET", "/chunks/:chunkId", (request) =>
      Effect.gen(function* () {
        void request
        const { chunkId } = yield* HttpRouter.params
        const store = yield* Store
        const sessions = yield* TypingSessions
        const turnsService = yield* TeachTurns

        const chunk = yield* store.getChunk(chunkId ?? "")
        if (!chunk) return errorResponse(404, "Chunk not found")
        const session = yield* sessions.start(chunk.id)
        const turns = yield* turnsService.forChunk(chunk.id, session.id)
        const lists = yield* listFragments(store)
        return htmlResponse(
          layoutPage({
            ...lists,
            typingHtml: typingPaneHtml(chunk, session),
            teachHtml: teachPaneHtml(turns),
            exportBookmarkId: chunk.bookmarkId
          })
        )
      }).pipe(
        Effect.catchTag("ChunkNotFound", () => Effect.succeed(errorResponse(404, "Chunk not found")))
      ))

    yield* router.add("POST", "/typing-sessions/:sessionId/checkpoint", (request) =>
      Effect.gen(function* () {
        const { sessionId } = yield* HttpRouter.params
        const params = yield* parseBodyParams(request)
        const sessions = yield* TypingSessions
        const updated = yield* sessions.checkpoint(
          sessionId ?? "",
          param(params, "typed"),
          Number(param(params, "keystrokes")) || 0
        )
        return sseResponse(
          [{ selector: "#typing-stats", html: statsFragment(updated), mode: "outer" }],
          { wpm: updated.wpm, accuracy: updated.accuracy, checkpointState: "saved" }
        )
      }).pipe(
        Effect.catchTag("SessionNotFound", () => Effect.succeed(errorResponse(404, "Session not found"))),
        Effect.catchTag("ChunkNotFound", () => Effect.succeed(errorResponse(404, "Chunk not found")))
      ))

    yield* router.add("POST", "/typing-sessions/:sessionId/complete", (request) =>
      Effect.gen(function* () {
        const { sessionId } = yield* HttpRouter.params
        const params = yield* parseBodyParams(request)
        const sessions = yield* TypingSessions
        const turnsService = yield* TeachTurns
        const finished = yield* sessions.complete(
          sessionId ?? "",
          param(params, "typed"),
          Number(param(params, "keystrokes")) || 0
        )
        const turns = yield* turnsService.forChunk(finished.chunkId, finished.id)
        void turns
        const bookmarkId = finished.chunkId.replace(/-[0-9]+$/, "")
        return sseResponse(
          [
            { selector: "#typing-stats", html: statsFragment(finished), mode: "outer" },
            { selector: "#export-link", html: exportLinkFragment(bookmarkId), mode: "outer" }
          ],
          { sessionId: finished.id, exportReady: true, checkpointState: "saved", typed: "" }
        )
      }).pipe(
        Effect.catchTag("SessionNotFound", () => Effect.succeed(errorResponse(404, "Session not found"))),
        Effect.catchTag("ChunkNotFound", () => Effect.succeed(errorResponse(404, "Chunk not found")))
      ))

    yield* router.add("POST", "/teach-turns/:turnId/answer", (request) =>
      Effect.gen(function* () {
        const { turnId } = yield* HttpRouter.params
        const params = yield* parseBodyParams(request)
        const turns = yield* TeachTurns
        const updated = yield* turns.answer(turnId ?? "", param(params, "answer"))
        return sseResponse(
          [
            { selector: `#teach-status-${updated.id}`, html: teachStatusHtml(updated), mode: "outer" },
            { selector: `#mentor-feedback-${updated.id}`, html: mentorFeedbackHtml(updated), mode: "outer" }
          ],
          { mentorStage: updated.stage }
        )
      }).pipe(
        Effect.catchTag("TeachTurnNotFound", () => Effect.succeed(errorResponse(404, "Teach turn not found")))
      ))

    yield* router.add("POST", "/teach-turns/:turnId/skip", () =>
      Effect.gen(function* () {
        const { turnId } = yield* HttpRouter.params
        const turns = yield* TeachTurns
        const updated = yield* turns.skip(turnId ?? "")
        return sseResponse(
          [
            { selector: `#teach-status-${updated.id}`, html: teachStatusHtml(updated), mode: "outer" },
            { selector: `#mentor-feedback-${updated.id}`, html: mentorFeedbackHtml(updated), mode: "outer" }
          ],
          { mentorStage: updated.stage }
        )
      }).pipe(
        Effect.catchTag("TeachTurnNotFound", () => Effect.succeed(errorResponse(404, "Teach turn not found")))
      ))

    yield* router.add("GET", "/bookmarks/:bookmarkId/export", Effect.gen(function* () {
      const { bookmarkId } = yield* HttpRouter.params
      const exports = yield* ExportSnapshots
      const markdown = yield* exports.render(bookmarkId ?? "")
      return markdownResponse(markdown, `${bookmarkId ?? "bookmark"}.md`)
    }).pipe(
      Effect.catchTag("BookmarkNotFound", () => Effect.succeed(errorResponse(404, "Bookmark not found")))
    ))

    if (config.isTest) {
      yield* router.add("POST", "/api/test/reset", (request) =>
        Effect.gen(function* () {
          const params = yield* parseBodyParams(request)
          const mode = param(params, "mode") === "empty" ? "empty" : "vertical-slice"
          const store = yield* Store
          yield* store.reset(mode, nowMs())
          return HttpServerResponse.empty({ status: 204 })
        }))

      yield* router.add("GET", "/api/test/typing-sessions", (request) =>
        Effect.gen(function* () {
          const store = yield* Store
          const sessions = yield* store.listSessionsByChunk(queryParam(request, "chunkId"))
          return jsonResponse(sessions)
        }))

      yield* router.add("GET", "/api/test/teach-turns", (request) =>
        Effect.gen(function* () {
          const store = yield* Store
          const turns = yield* store.listTurns(queryParam(request, "chunkId"))
          return jsonResponse(turns.map((turn) => ({
            id: turn.id,
            questionId: turn.question.id,
            revealed: turn.revealed,
            stage: turn.stage,
            missCount: turn.missCount
          })))
        }))
    }
  })
)
