import { Context, Effect, Layer } from "effect"
import { SqlClient, SqlError } from "effect/sql"
import type { Bookmark, BookmarkStatus, Chunk, ChunkProgress, MentorStage, TeachTurn, TypingSession } from "./domain.js"
import { buildFixtureData } from "./fixtures.js"

interface BookmarkRow {
  id: string
  url: string
  title: string
  status: BookmarkStatus
  createdAt: number
}

interface ChunkRow {
  id: string
  bookmarkId: string
  ordinal: number
  heading: string
  content: string
  wordCount: number
  progress: ChunkProgress
  questionsJson: string
  resourcesJson: string
}

interface SessionRow extends TypingSession {}

interface TurnRow {
  id: string
  chunkId: string
  sessionId: string | null
  questionIndex: number
  questionJson: string
  answer: string
  missCount: number
  stage: MentorStage
  mentorFeedback: string
  revealed: number
  createdAt: number
  updatedAt: number
}

const asBookmark = (row: BookmarkRow): Bookmark => ({
  id: row.id,
  url: row.url,
  title: row.title,
  status: row.status,
  createdAt: row.createdAt
})

const asChunk = (row: ChunkRow): Chunk => ({
  id: row.id,
  bookmarkId: row.bookmarkId,
  ordinal: row.ordinal,
  heading: row.heading,
  content: row.content,
  wordCount: row.wordCount,
  progress: row.progress,
  questions: JSON.parse(row.questionsJson) as Chunk["questions"],
  similarResources: JSON.parse(row.resourcesJson) as Chunk["similarResources"]
})

const asTurn = (row: TurnRow): TeachTurn => ({
  id: row.id,
  chunkId: row.chunkId,
  sessionId: row.sessionId,
  questionIndex: row.questionIndex,
  question: JSON.parse(row.questionJson) as TeachTurn["question"],
  answer: row.answer,
  missCount: row.missCount,
  stage: row.stage,
  mentorFeedback: row.mentorFeedback,
  revealed: row.revealed === 1,
  createdAt: row.createdAt,
  updatedAt: row.updatedAt
})

export interface ExportData {
  readonly bookmark: Bookmark
  readonly chunks: ReadonlyArray<Chunk>
  readonly sessions: ReadonlyArray<TypingSession>
  readonly turns: ReadonlyArray<TeachTurn>
}

type StoreEffect<A> = Effect.Effect<A, SqlError.SqlError>

export class Store extends Context.Service<Store, {
  findBookmarkByUrl(url: string): StoreEffect<Bookmark | undefined>
  insertBookmark(bookmark: Bookmark): StoreEffect<void>
  setBookmarkStatus(id: string, status: BookmarkStatus): StoreEffect<void>
  listBookmarks(): StoreEffect<ReadonlyArray<Bookmark>>
  getBookmark(id: string): StoreEffect<Bookmark | undefined>
  insertChunks(chunks: ReadonlyArray<Chunk>): StoreEffect<void>
  listChunks(bookmarkId: string): StoreEffect<ReadonlyArray<Chunk>>
  getChunk(id: string): StoreEffect<Chunk | undefined>
  setChunkProgress(id: string, progress: ChunkProgress): StoreEffect<void>
  insertSession(session: TypingSession): StoreEffect<void>
  getSession(id: string): StoreEffect<TypingSession | undefined>
  listSessionsByChunk(chunkId: string): StoreEffect<ReadonlyArray<TypingSession>>
  updateSession(session: TypingSession): StoreEffect<void>
  listTurns(chunkId: string): StoreEffect<ReadonlyArray<TeachTurn>>
  getTurn(id: string): StoreEffect<TeachTurn | undefined>
  insertTurn(turn: TeachTurn): StoreEffect<void>
  updateTurn(turn: TeachTurn): StoreEffect<void>
  loadExport(bookmarkId: string): StoreEffect<ExportData | undefined>
  reset(mode: "empty" | "vertical-slice", now: number): StoreEffect<void>
  transaction<A, E, R>(effect: Effect.Effect<A, E, R>): Effect.Effect<A, E | SqlError.SqlError, R>
}>()("kaiboard/Store") {
  static readonly layer = Layer.effect(
    Store,
    Effect.gen(function* () {
      const sql = yield* SqlClient.SqlClient

      yield* sql`CREATE TABLE IF NOT EXISTS bookmarks (
        id TEXT PRIMARY KEY,
        url TEXT NOT NULL UNIQUE,
        title TEXT NOT NULL,
        status TEXT NOT NULL,
        createdAt INTEGER NOT NULL
      )`
      yield* sql`CREATE TABLE IF NOT EXISTS chunks (
        id TEXT PRIMARY KEY,
        bookmarkId TEXT NOT NULL,
        ordinal INTEGER NOT NULL,
        heading TEXT NOT NULL,
        content TEXT NOT NULL,
        wordCount INTEGER NOT NULL,
        progress TEXT NOT NULL,
        questionsJson TEXT NOT NULL,
        resourcesJson TEXT NOT NULL
      )`
      yield* sql`CREATE TABLE IF NOT EXISTS typingSessions (
        id TEXT PRIMARY KEY,
        chunkId TEXT NOT NULL,
        status TEXT NOT NULL,
        typedChars INTEGER NOT NULL,
        correctChars INTEGER NOT NULL,
        keystrokes INTEGER NOT NULL,
        totalChars INTEGER NOT NULL,
        wpm REAL NOT NULL,
        accuracy REAL NOT NULL,
        startedAt INTEGER NOT NULL,
        updatedAt INTEGER NOT NULL,
        completedAt INTEGER
      )`
      yield* sql`CREATE TABLE IF NOT EXISTS teachTurns (
        id TEXT PRIMARY KEY,
        chunkId TEXT NOT NULL,
        sessionId TEXT,
        questionIndex INTEGER NOT NULL,
        questionJson TEXT NOT NULL,
        answer TEXT NOT NULL,
        missCount INTEGER NOT NULL,
        stage TEXT NOT NULL,
        mentorFeedback TEXT NOT NULL,
        revealed INTEGER NOT NULL,
        createdAt INTEGER NOT NULL,
        updatedAt INTEGER NOT NULL
      )`

      const findBookmarkByUrl = (url: string) =>
        Effect.gen(function* () {
          const rows = yield* sql<BookmarkRow>`SELECT * FROM bookmarks WHERE url = ${url}`
          return rows[0] ? asBookmark(rows[0]) : undefined
        })

      const insertBookmark = (bookmark: Bookmark) =>
        Effect.gen(function* () {
          yield* sql`INSERT INTO bookmarks (id, url, title, status, createdAt)
            VALUES (${bookmark.id}, ${bookmark.url}, ${bookmark.title}, ${bookmark.status}, ${bookmark.createdAt})`
        }).pipe(Effect.asVoid)

      const setBookmarkStatus = (id: string, status: BookmarkStatus) =>
        sql`UPDATE bookmarks SET status = ${status} WHERE id = ${id}`.pipe(Effect.asVoid)

      const listBookmarks = () =>
        Effect.gen(function* () {
          const rows = yield* sql<BookmarkRow>`SELECT * FROM bookmarks ORDER BY createdAt DESC`
          return rows.map(asBookmark)
        })

      const getBookmark = (id: string) =>
        Effect.gen(function* () {
          const rows = yield* sql<BookmarkRow>`SELECT * FROM bookmarks WHERE id = ${id}`
          return rows[0] ? asBookmark(rows[0]) : undefined
        })

      const insertChunks = (chunks: ReadonlyArray<Chunk>) =>
        Effect.forEach(
          chunks,
          (chunk) =>
            sql`INSERT INTO chunks
              (id, bookmarkId, ordinal, heading, content, wordCount, progress, questionsJson, resourcesJson)
              VALUES (${chunk.id}, ${chunk.bookmarkId}, ${chunk.ordinal}, ${chunk.heading},
                ${chunk.content}, ${chunk.wordCount}, ${chunk.progress},
                ${JSON.stringify(chunk.questions)}, ${JSON.stringify(chunk.similarResources)})`.pipe(Effect.asVoid)
        ).pipe(Effect.asVoid)

      const listChunks = (bookmarkId: string) =>
        Effect.gen(function* () {
          const rows = yield* sql<ChunkRow>`SELECT * FROM chunks WHERE bookmarkId = ${bookmarkId} ORDER BY ordinal`
          return rows.map(asChunk)
        })

      const getChunk = (id: string) =>
        Effect.gen(function* () {
          const rows = yield* sql<ChunkRow>`SELECT * FROM chunks WHERE id = ${id}`
          return rows[0] ? asChunk(rows[0]) : undefined
        })

      const setChunkProgress = (id: string, progress: ChunkProgress) =>
        sql`UPDATE chunks SET progress = ${progress} WHERE id = ${id}`.pipe(Effect.asVoid)

      const insertSession = (session: TypingSession) =>
        sql`INSERT INTO typingSessions
          (id, chunkId, status, typedChars, correctChars, keystrokes, totalChars, wpm, accuracy, startedAt, updatedAt, completedAt)
          VALUES (${session.id}, ${session.chunkId}, ${session.status}, ${session.typedChars},
            ${session.correctChars}, ${session.keystrokes}, ${session.totalChars}, ${session.wpm},
            ${session.accuracy}, ${session.startedAt}, ${session.updatedAt}, ${session.completedAt})`.pipe(Effect.asVoid)

      const getSession = (id: string) =>
        Effect.gen(function* () {
          const rows = yield* sql<SessionRow>`SELECT * FROM typingSessions WHERE id = ${id}`
          return rows[0] as TypingSession | undefined
        })

      const listSessionsByChunk = (chunkId: string) =>
        Effect.gen(function* () {
          const rows = yield* sql<SessionRow>`SELECT * FROM typingSessions WHERE chunkId = ${chunkId}`
          return rows as ReadonlyArray<TypingSession>
        })

      const updateSession = (session: TypingSession) =>
        sql`UPDATE typingSessions SET
          status = ${session.status}, typedChars = ${session.typedChars}, correctChars = ${session.correctChars},
          keystrokes = ${session.keystrokes}, totalChars = ${session.totalChars}, wpm = ${session.wpm},
          accuracy = ${session.accuracy}, updatedAt = ${session.updatedAt}, completedAt = ${session.completedAt}
          WHERE id = ${session.id}`.pipe(Effect.asVoid)

      const listTurns = (chunkId: string) =>
        Effect.gen(function* () {
          const rows = yield* sql<TurnRow>`SELECT * FROM teachTurns WHERE chunkId = ${chunkId} ORDER BY questionIndex`
          return rows.map(asTurn)
        })

      const getTurn = (id: string) =>
        Effect.gen(function* () {
          const rows = yield* sql<TurnRow>`SELECT * FROM teachTurns WHERE id = ${id}`
          return rows[0] ? asTurn(rows[0]) : undefined
        })

      const insertTurn = (turn: TeachTurn) =>
        sql`INSERT INTO teachTurns
          (id, chunkId, sessionId, questionIndex, questionJson, answer, missCount, stage, mentorFeedback, revealed, createdAt, updatedAt)
          VALUES (${turn.id}, ${turn.chunkId}, ${turn.sessionId}, ${turn.questionIndex},
            ${JSON.stringify(turn.question)}, ${turn.answer}, ${turn.missCount}, ${turn.stage},
            ${turn.mentorFeedback}, ${turn.revealed ? 1 : 0}, ${turn.createdAt}, ${turn.updatedAt})`.pipe(Effect.asVoid)

      const updateTurn = (turn: TeachTurn) =>
        sql`UPDATE teachTurns SET answer = ${turn.answer}, missCount = ${turn.missCount}, stage = ${turn.stage},
          mentorFeedback = ${turn.mentorFeedback}, revealed = ${turn.revealed ? 1 : 0}, updatedAt = ${turn.updatedAt}
          WHERE id = ${turn.id}`.pipe(Effect.asVoid)

      const loadExport = (bookmarkId: string) =>
        Effect.gen(function* () {
          const bookmark = yield* getBookmark(bookmarkId)
          if (!bookmark) return undefined
          const chunks = yield* listChunks(bookmarkId)
          const sessionsByChunk = yield* Effect.forEach(chunks, (chunk) =>
            Effect.gen(function* () {
              const rows = yield* sql<SessionRow>`SELECT * FROM typingSessions WHERE chunkId = ${chunk.id}`
              return rows as ReadonlyArray<TypingSession>
            })
          )
          const turnsByChunk = yield* Effect.forEach(chunks, (chunk) =>
            Effect.gen(function* () {
              const rows = yield* sql<TurnRow>`SELECT * FROM teachTurns WHERE chunkId = ${chunk.id} ORDER BY questionIndex`
              return rows.map(asTurn)
            })
          )
          return {
            bookmark,
            chunks,
            sessions: sessionsByChunk.flat(),
            turns: turnsByChunk.flat()
          }
        })

      const reset = (mode: "empty" | "vertical-slice", now: number) =>
        sql.withTransaction(
          Effect.gen(function* () {
            yield* sql`DELETE FROM teachTurns`
            yield* sql`DELETE FROM typingSessions`
            yield* sql`DELETE FROM chunks`
            yield* sql`DELETE FROM bookmarks`
            if (mode === "vertical-slice") {
              const fixture = buildFixtureData(now)
              yield* insertBookmark(fixture.bookmark)
              yield* insertChunks(fixture.chunks)
            }
          })
        ).pipe(Effect.asVoid)

      return Store.of({
        findBookmarkByUrl,
        insertBookmark,
        setBookmarkStatus,
        listBookmarks,
        getBookmark,
        insertChunks,
        listChunks,
        getChunk,
        setChunkProgress,
        insertSession,
        getSession,
        listSessionsByChunk,
        updateSession,
        listTurns,
        getTurn,
        insertTurn,
        updateTurn,
        loadExport,
        reset,
        transaction: <A, E, R>(effect: Effect.Effect<A, E, R>) => sql.withTransaction(effect)
      })
    })
  )
}
