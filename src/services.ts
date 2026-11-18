import { Context, Effect, Layer } from "effect"
import { SqlError } from "effect/sql"
import { config, nowMs } from "./config.js"
import {
  BookmarkNotFound,
  ChunkNotFound,
  InvalidUrl,
  ScrapeFailed,
  SessionNotFound,
  TeachTurnNotFound,
  type Bookmark,
  type Chunk,
  type MentorStage,
  type TeachTurn,
  type TypingSession
} from "./domain.js"
import { FIXTURE_SPLIT, fixtureHtmlFor } from "./fixtures.js"
import { feedbackFor, questionsFor } from "./mentor.js"
import { scrapeToChunks, slugify } from "./scraper.js"
import { Store } from "./store.js"
import type { ExportData } from "./store.js"

const db = <A, R>(effect: Effect.Effect<A, SqlError.SqlError, R>): Effect.Effect<A, never, R> =>
  effect.pipe(Effect.catchTag("SqlError", (error) => Effect.die(error)))

const dbTx = <A, E, R>(effect: Effect.Effect<A, E, R>): Effect.Effect<A, Exclude<E, SqlError.SqlError>, R> =>
  (effect as Effect.Effect<A, E | SqlError.SqlError, R>).pipe(
    Effect.catchTag("SqlError", (error) => Effect.die(error))
  ) as Effect.Effect<A, Exclude<E, SqlError.SqlError>, R>

export class HtmlFetcher extends Context.Service<HtmlFetcher, {
  fetchHtml(url: string): Effect.Effect<string, ScrapeFailed>
}>()("kaiboard/HtmlFetcher") {
  static readonly live = Layer.succeed(
    HtmlFetcher,
    HtmlFetcher.of({
      fetchHtml: (url) =>
        config.scrapeMode === "fixture"
          ? Effect.succeed(fixtureHtmlFor(url))
          : Effect.tryPromise({
              try: async () => {
                const response = await fetch(url, {
                  headers: { "User-Agent": "KaiboardBot/1.0 (learning-content-scraper)" },
                  signal: AbortSignal.timeout(15_000)
                })
                if (!response.ok) throw new Error(`HTTP ${response.status}`)
                return await response.text()
              },
              catch: (error) =>
                new ScrapeFailed({
                  url,
                  reason: error instanceof Error ? error.message : "fetch failed"
                })
            })
    })
  )
}

export class Ingest extends Context.Service<Ingest, {
  ingest(url: string): Effect.Effect<Bookmark, InvalidUrl | ScrapeFailed>
}>()("kaiboard/Ingest") {
  static readonly layer = Layer.effect(
    Ingest,
    Effect.gen(function* () {
      const store = yield* Store
      const fetcher = yield* HtmlFetcher

      const ingest = (url: string) =>
        Effect.gen(function* () {
          try {
            const parsed = new URL(url)
            if (parsed.protocol !== "http:" && parsed.protocol !== "https:") {
              return yield* new InvalidUrl({ url })
            }
          } catch {
            return yield* new InvalidUrl({ url })
          }

          const existing = yield* db(store.findBookmarkByUrl(url))
          if (existing) return existing

          const html = yield* fetcher.fetchHtml(url)
          const options = config.scrapeMode === "fixture" ? FIXTURE_SPLIT : { targetWords: 800, maxWords: 1500 }
          const outcome = scrapeToChunks(url, html, options)
          if (outcome._tag === "Err") {
            return yield* new ScrapeFailed({ url, reason: outcome.reason })
          }

          const id = slugify(url)
          const now = nowMs()
          const bookmark: Bookmark = {
            id,
            url,
            title: outcome.result.title,
            status: "ingesting",
            createdAt: now
          }
          const chunks: ReadonlyArray<Chunk> = outcome.result.chunks.map((chunk) => ({
            ...chunk,
            bookmarkId: id,
            progress: "unattempted",
            questions: [],
            similarResources: []
          }))

          yield* dbTx(store.transaction(
            Effect.gen(function* () {
              yield* db(store.insertBookmark(bookmark))
              yield* db(store.insertChunks(chunks))
              yield* db(store.setBookmarkStatus(id, "ready"))
            })
          ))
          return { ...bookmark, status: "ready" as const }
        })

      return Ingest.of({ ingest })
    })
  )
}

export class Bookmarks extends Context.Service<Bookmarks, {
  list(): Effect.Effect<ReadonlyArray<Bookmark>>
  get(id: string): Effect.Effect<Bookmark, BookmarkNotFound>
  chunks(id: string): Effect.Effect<ReadonlyArray<Chunk>, BookmarkNotFound>
}>()("kaiboard/Bookmarks") {
  static readonly layer = Layer.effect(
    Bookmarks,
    Effect.gen(function* () {
      const store = yield* Store
      return Bookmarks.of({
        list: () => db(store.listBookmarks()),
        get: (id) =>
          Effect.gen(function* () {
            const bookmark = yield* db(store.getBookmark(id))
            if (!bookmark) return yield* new BookmarkNotFound({ id })
            return bookmark
          }),
        chunks: (id) =>
          Effect.gen(function* () {
            const bookmark = yield* db(store.getBookmark(id))
            if (!bookmark) return yield* new BookmarkNotFound({ id })
            return yield* db(store.listChunks(id))
          })
      })
    })
  )
}

export class TypingSessions extends Context.Service<TypingSessions, {
  start(chunkId: string): Effect.Effect<TypingSession, ChunkNotFound>
  checkpoint(sessionId: string, typed: string, keystrokes: number): Effect.Effect<TypingSession, SessionNotFound | ChunkNotFound>
  complete(sessionId: string, typed: string, keystrokes: number): Effect.Effect<TypingSession, SessionNotFound | ChunkNotFound>
}>()("kaiboard/TypingSessions") {
  static readonly layer = Layer.effect(
    TypingSessions,
    Effect.gen(function* () {
      const store = yield* Store

      const compute = (typed: string, content: string, keystrokes: number, startedAt: number) => {
        let correct = 0
        for (let index = 0; index < typed.length; index += 1) {
          if (typed[index] === content[index]) correct += 1
        }
        const accuracy = typed.length === 0 ? 0 : correct / typed.length
        const minutes = Math.max((nowMs() - startedAt) / 60_000, 0.01)
        return {
          correct,
          accuracy,
          wpm: Math.round(correct / 5 / minutes),
          typedChars: typed.length,
          keystrokes
        }
      }

      const checkpoint = (sessionId: string, typed: string, keystrokes: number) =>
        dbTx(store.transaction(
          Effect.gen(function* () {
            const session = yield* db(store.getSession(sessionId))
            if (!session) return yield* new SessionNotFound({ id: sessionId })
            const chunk = yield* db(store.getChunk(session.chunkId))
            if (!chunk) return yield* new ChunkNotFound({ id: session.chunkId })
            const stats = compute(typed, chunk.content, keystrokes, session.startedAt)
            const updated: TypingSession = {
              ...session,
              typedChars: stats.typedChars,
              correctChars: stats.correct,
              keystrokes: stats.keystrokes,
              totalChars: chunk.content.length,
              wpm: stats.wpm,
              accuracy: stats.accuracy,
              updatedAt: nowMs()
            }
            yield* db(store.updateSession(updated))
            return updated
          })
        ))

      const start = (chunkId: string) =>
        Effect.gen(function* () {
          const chunk = yield* db(store.getChunk(chunkId))
          if (!chunk) return yield* new ChunkNotFound({ id: chunkId })
          const id = `ses_${chunkId}`
          const existing = yield* db(store.getSession(id))
          if (existing) return existing
          const session: TypingSession = {
            id,
            chunkId,
            status: "in_progress",
            typedChars: 0,
            correctChars: 0,
            keystrokes: 0,
            totalChars: chunk.content.length,
            wpm: 0,
            accuracy: 0,
            startedAt: nowMs(),
            updatedAt: nowMs(),
            completedAt: null
          }
          yield* db(store.insertSession(session))
          return session
        })

      const complete = (sessionId: string, typed: string, keystrokes: number) =>
        Effect.gen(function* () {
          const updated = yield* checkpoint(sessionId, typed, keystrokes)
          const finished: TypingSession = {
            ...updated,
            status: "completed",
            completedAt: nowMs()
          }
          yield* dbTx(store.transaction(
            Effect.gen(function* () {
              yield* db(store.updateSession(finished))
              yield* db(store.setChunkProgress(finished.chunkId, "attempted"))
            })
          ))
          return finished
        })

      return TypingSessions.of({ start, checkpoint, complete })
    })
  )
}

export interface TeachTurnInput {
  readonly id: string
  readonly chunkId: string
  readonly sessionId: string | null
  readonly questionIndex: number
  readonly question: TeachTurn["question"]
  readonly answer: string
  readonly missCount: number
  readonly stage: MentorStage
  readonly mentorFeedback: string
  readonly revealed: boolean
  readonly createdAt: number
  readonly updatedAt: number
}

export class TeachTurns extends Context.Service<TeachTurns, {
  forChunk(chunkId: string, sessionId?: string): Effect.Effect<ReadonlyArray<TeachTurn>, ChunkNotFound>
  answer(turnId: string, answer: string): Effect.Effect<TeachTurn, TeachTurnNotFound>
  skip(turnId: string): Effect.Effect<TeachTurn, TeachTurnNotFound>
  reveal(turnId: string): Effect.Effect<TeachTurn, TeachTurnNotFound>
}>()("kaiboard/TeachTurns") {
  static readonly layer = Layer.effect(
    TeachTurns,
    Effect.gen(function* () {
      const store = yield* Store
      const mentor = yield* Mentor
      const { questionsFor } = yield* QuestionSource

      const forChunk = (chunkId: string, sessionId?: string) =>
        Effect.gen(function* () {
          const existing = yield* db(store.listTurns(chunkId))
          if (existing.length > 0) return existing
          const chunk = yield* db(store.getChunk(chunkId))
          if (!chunk) return yield* new ChunkNotFound({ id: chunkId })
          const questions = chunk.questions.length > 0
            ? chunk.questions
            : questionsFor({ id: chunk.id, heading: chunk.heading, content: chunk.content })
          const now = nowMs()
          const turns: ReadonlyArray<TeachTurnInput> = questions.slice(0, 3).map((question, index) => ({
            id: `${chunkId}-turn-${index + 1}`,
            chunkId,
            sessionId: sessionId ?? null,
            questionIndex: index,
            question,
            answer: "",
            missCount: 0,
            stage: "awaiting-answer",
            mentorFeedback: "",
            revealed: false,
            createdAt: now,
            updatedAt: now
          }))
          yield* Effect.forEach(turns, (turn) => db(store.insertTurn(turn)))
          return turns as ReadonlyArray<TeachTurn>
        })

      const respond = (turnId: string, action: "answer" | "skip" | "reveal", answer: string) =>
        dbTx(store.transaction(
          Effect.gen(function* () {
            const turn = yield* db(store.getTurn(turnId))
            if (!turn) return yield* new TeachTurnNotFound({ id: turnId })
            const result = yield* mentor.feedback(turn, answer, action)
            const missCount = result.stage === "mastered" ? turn.missCount : turn.missCount + 1
            const stage: MentorStage = result.stage
            const updated: TeachTurn = {
              ...turn,
              answer,
              missCount,
              stage,
              mentorFeedback: result.text,
              revealed: result.stage === "revealed",
              updatedAt: nowMs()
            }
            yield* db(store.updateTurn(updated))
            return updated
          })
        ))

      return TeachTurns.of({
        forChunk,
        answer: (turnId, answer) => respond(turnId, "answer", answer),
        skip: (turnId) => respond(turnId, "skip", ""),
        reveal: (turnId) => respond(turnId, "reveal", "")
      })
    })
  )
}

export class QuestionSource extends Context.Service<QuestionSource, {
  questionsFor(chunk: Pick<Chunk, "id" | "heading" | "content">): Chunk["questions"]
}>()("kaiboard/QuestionSource") {
  static readonly live = Layer.succeed(
    QuestionSource,
    QuestionSource.of({ questionsFor: (chunk) => questionsFor(chunk) })
  )
}

export interface MentorFeedbackResult {
  readonly stage: "hint" | "revealed" | "mastered"
  readonly text: string
}

export class Mentor extends Context.Service<Mentor, {
  feedback(turn: TeachTurn, answer: string, action: "answer" | "skip" | "reveal"): Effect.Effect<MentorFeedbackResult>
}>()("kaiboard/Mentor") {
  static readonly live = Layer.succeed(
    Mentor,
    Mentor.of({
      feedback: (turn, answer, action) => {
        const result = feedbackFor(turn, answer, action)
        return Effect.succeed({ stage: result.stage, text: result.text })
      }
    })
  )
}

const yamlString = (value: string): string => JSON.stringify(value)

export const renderExportSnapshot = (data: ExportData): string => {
  const { bookmark, chunks, sessions, turns } = data
  const typed = sessions.filter((session) => session.status === "completed").length
  const lines: Array<string> = [
    "---",
    `title: ${yamlString(bookmark.title)}`,
    `source_url: ${yamlString(bookmark.url)}`,
    `bookmark_id: ${yamlString(bookmark.id)}`,
    `exported_at: ${yamlString(new Date(nowMs()).toISOString())}`,
    "stats:",
    `  chunks: ${chunks.length}`,
    `  chunks_typed: ${typed}`,
    `  teach_turns: ${turns.length}`,
    "---",
    "",
    `# ${bookmark.title}`,
    "",
    `Source: ${bookmark.url}`,
    "",
    "## Typed Chunks",
    ""
  ]
  for (const chunk of chunks) {
    lines.push(`### ${chunk.ordinal}. ${chunk.heading}`, "", chunk.content, "")
  }
  lines.push("## Teach Turns", "")
  if (turns.length === 0) lines.push("_No teach turns yet._", "")
  for (const turn of turns) {
    lines.push(
      `- **Q:** ${turn.question.text}`,
      `  - **Answer:** ${turn.answer || "_(skipped)_"}`,
      `  - **Mentor:** ${turn.mentorFeedback || "_(no feedback yet)_"}`,
      `  - **Stage:** ${turn.stage}`,
      ""
    )
  }
  lines.push("## Similar Resources", "")
  const resources = chunks.flatMap((chunk) => chunk.similarResources)
  if (resources.length === 0) lines.push("_No similar resources cached yet._", "")
  for (const resource of resources) {
    lines.push(`- [${resource.title}](${resource.url}) - ${resource.source}`)
  }
  return `${lines.join("\n")}\n`
}

export class ExportSnapshots extends Context.Service<ExportSnapshots, {
  render(bookmarkId: string): Effect.Effect<string, BookmarkNotFound>
}>()("kaiboard/ExportSnapshots") {
  static readonly layer = Layer.effect(
    ExportSnapshots,
    Effect.gen(function* () {
      const store = yield* Store
      return ExportSnapshots.of({
        render: (bookmarkId) =>
          Effect.gen(function* () {
            const data = yield* db(store.loadExport(bookmarkId))
            if (!data) return yield* new BookmarkNotFound({ id: bookmarkId })
            return renderExportSnapshot(data)
          })
      })
    })
  )
}

const FoundationServices = Layer.mergeAll(
  HtmlFetcher.live,
  QuestionSource.live,
  Mentor.live
)

const BookmarksLive = Bookmarks.layer.pipe(Layer.provideMerge(FoundationServices))
const IngestLive = Ingest.layer.pipe(Layer.provideMerge(FoundationServices))
const TypingSessionsLive = TypingSessions.layer.pipe(Layer.provideMerge(FoundationServices))
const TeachTurnsLive = TeachTurns.layer.pipe(Layer.provideMerge(FoundationServices))
const ExportSnapshotsLive = ExportSnapshots.layer.pipe(
  Layer.provideMerge(Layer.mergeAll(FoundationServices, BookmarksLive))
)

export const LiveServices = Layer.mergeAll(
  FoundationServices,
  BookmarksLive,
  IngestLive,
  TypingSessionsLive,
  TeachTurnsLive,
  ExportSnapshotsLive
)
