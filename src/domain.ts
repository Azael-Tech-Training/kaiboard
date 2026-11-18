import { Schema } from "effect"

export type BookmarkStatus = "ingesting" | "ready" | "failed"
export type ChunkProgress = "unattempted" | "attempted" | "mastered"
export type MentorStage = "awaiting-answer" | "hint" | "revealed" | "mastered"

export interface Bookmark {
  readonly id: string
  readonly url: string
  readonly title: string
  readonly status: BookmarkStatus
  readonly createdAt: number
}

export interface SimilarResource {
  readonly title: string
  readonly url: string
  readonly source: string
}

export interface Question {
  readonly id: string
  readonly kind: "recall" | "comprehension" | "connect"
  readonly text: string
  readonly expectedPoints: ReadonlyArray<string>
}

export interface Chunk {
  readonly id: string
  readonly bookmarkId: string
  readonly ordinal: number
  readonly heading: string
  readonly content: string
  readonly wordCount: number
  readonly progress: ChunkProgress
  readonly questions: ReadonlyArray<Question>
  readonly similarResources: ReadonlyArray<SimilarResource>
}

export interface TypingSession {
  readonly id: string
  readonly chunkId: string
  readonly status: "in_progress" | "completed"
  readonly typedChars: number
  readonly correctChars: number
  readonly keystrokes: number
  readonly totalChars: number
  readonly wpm: number
  readonly accuracy: number
  readonly startedAt: number
  readonly updatedAt: number
  readonly completedAt: number | null
}

export interface TeachTurn {
  readonly id: string
  readonly chunkId: string
  readonly sessionId: string | null
  readonly questionIndex: number
  readonly question: Question
  readonly answer: string
  readonly missCount: number
  readonly stage: MentorStage
  readonly mentorFeedback: string
  readonly revealed: boolean
  readonly createdAt: number
  readonly updatedAt: number
}

export interface MentorResult {
  readonly stage: "hint" | "revealed" | "mastered"
  readonly text: string
  readonly citation: string | undefined
}

export class InvalidUrl extends Schema.TaggedError<InvalidUrl>()("InvalidUrl", {
  url: Schema.String
}) {}

export class ScrapeFailed extends Schema.TaggedError<ScrapeFailed>()("ScrapeFailed", {
  url: Schema.String,
  reason: Schema.String
}) {}

export class BookmarkNotFound extends Schema.TaggedError<BookmarkNotFound>()("BookmarkNotFound", {
  id: Schema.String
}) {}

export class ChunkNotFound extends Schema.TaggedError<ChunkNotFound>()("ChunkNotFound", {
  id: Schema.String
}) {}

export class SessionNotFound extends Schema.TaggedError<SessionNotFound>()("SessionNotFound", {
  id: Schema.String
}) {}

export class TeachTurnNotFound extends Schema.TaggedError<TeachTurnNotFound>()("TeachTurnNotFound", {
  id: Schema.String
}) {}
