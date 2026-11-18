import { JSDOM } from "jsdom"
import { Readability } from "@mozilla/readability"
import TurndownService from "turndown"
import { gfm } from "turndown-plugin-gfm"

export interface ChunkDraft {
  readonly id: string
  readonly ordinal: number
  readonly heading: string
  readonly content: string
  readonly wordCount: number
}

export interface ScrapeResult {
  readonly title: string
  readonly site: string
  readonly chunks: ReadonlyArray<ChunkDraft>
}

export type ScrapeOutcome =
  | { readonly _tag: "Ok"; readonly result: ScrapeResult }
  | { readonly _tag: "Err"; readonly reason: string }

export interface SplitOptions {
  readonly targetWords: number
  readonly maxWords: number
}

const DEFAULT_SPLIT: SplitOptions = { targetWords: 800, maxWords: 1500 }

export const slugify = (url: string): string =>
  url
    .toLowerCase()
    .replace(/^https?:\/\//, "")
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "")
    .slice(0, 64) || "bookmark"

const countWords = (text: string): number =>
  text.trim() === "" ? 0 : text.trim().split(/\s+/).length

export const splitIntoChunks = (
  markdown: string,
  prefix: string,
  options: SplitOptions = DEFAULT_SPLIT
): ReadonlyArray<ChunkDraft> => {
  const normalized = markdown
    .replace(/\r\n?/g, "\n")
    .replace(/\n{3,}/g, "\n\n")
    .trim()
  if (normalized === "") return []

  const lines = normalized.split("\n")
  const blocks: Array<string> = []
  let current: Array<string> = []
  let inFence = false

  const flush = () => {
    if (current.length > 0) {
      blocks.push(current.join("\n").trim())
      current = []
    }
  }

  for (const line of lines) {
    const fence = /^\s*(```|~~~)/.test(line)
    if (!inFence && line.trim() === "") {
      flush()
      continue
    }
    current.push(line)
    if (fence) inFence = !inFence
  }
  flush()

  const headingOf = (text: string): string =>
    text.split("\n").find((line) => /^#{1,6}\s/.test(line))?.replace(/^#{1,6}\s+/, "") ?? prefix

  const chunks: Array<ChunkDraft> = []
  let pending: Array<string> = []
  let pendingWords = 0
  let ordinal = 1

  const emit = (blockLines: Array<string>) => {
    const content = blockLines.join("\n\n").trim()
    if (content === "") return
    chunks.push({
      id: `${prefix}-${String(ordinal).padStart(2, "0")}`,
      ordinal,
      heading: headingOf(content),
      content,
      wordCount: countWords(content)
    })
    ordinal += 1
  }

  for (const block of blocks) {
    const words = countWords(block)
    if (pendingWords > 0 && pendingWords + words > options.targetWords) {
      emit(pending)
      pending = []
      pendingWords = 0
    }
    if (words > options.maxWords) {
      emit(pending)
      pending = []
      pendingWords = 0
        const blockLines = block.split("\n")
        let part: Array<string> = []
        let partWords = 0
        for (const line of blockLines) {
          const lineWords = line.trim() === "" ? [] : line.trim().split(/\s+/)
          const pieces: Array<string> = []
          for (let index = 0; index < lineWords.length; index += options.maxWords) {
            pieces.push(lineWords.slice(index, index + options.maxWords).join(" "))
          }
          for (const piece of pieces) {
            const pieceWords = countWords(piece)
            if (partWords > 0 && partWords + pieceWords > options.maxWords) {
              emit(part)
              part = []
              partWords = 0
            }
            part.push(piece)
            partWords += pieceWords
          }
        }
        emit(part)
      continue
    }
    pending.push(block)
    pendingWords += words
  }
  emit(pending)
  return chunks
}

export const scrapeToChunks = (
  url: string,
  html: string,
  options: SplitOptions = DEFAULT_SPLIT
): ScrapeOutcome => {
  if (html.trim() === "") return { _tag: "Err", reason: "empty extraction" }

  let title = ""
  let markdown = ""
  let site = ""
  try {
    const dom = new JSDOM(html, { url })
    title = dom.window.document.title?.trim() ?? ""
    const parsed = new Readability(dom.window.document).parse()
    if (parsed) {
      title = parsed.title?.trim() || title
      const converter = new TurndownService({ headingStyle: "atx", codeBlockStyle: "fenced" })
      converter.use(gfm)
      markdown = converter.turndown(parsed.content ?? "").trim()
    }
  } catch (error) {
    return { _tag: "Err", reason: error instanceof Error ? error.message : "extraction failed" }
  }

  if (countWords(markdown) < 50) {
    return { _tag: "Err", reason: "empty extraction - JS-only or paywalled (unsupported in v1)" }
  }

  try {
    site = new URL(url).hostname
  } catch {
    site = url
  }

  const prefix = slugify(url)
  const chunks = splitIntoChunks(markdown, prefix, options)
  if (chunks.length === 0) return { _tag: "Err", reason: "no chunks produced" }

  return {
    _tag: "Ok",
    result: { title: title || site, site, chunks }
  }
}
