import { Effect } from "effect"
import { HttpServerRequest, HttpServerResponse } from "effect/http"

export type Params = Record<string, unknown>

const stringOf = (value: unknown): string =>
  typeof value === "string" ? value : value == null ? "" : String(value)

export const parseBodyParams = (request: HttpServerRequest.HttpServerRequest): Effect.Effect<Params> =>
  Effect.gen(function* () {
    const text = yield* request.text.pipe(Effect.orDie)
    let raw: Params = {}
    if (text.trim().startsWith("{")) {
      try {
        const parsed: unknown = JSON.parse(text)
        if (typeof parsed === "object" && parsed !== null) raw = parsed as Params
      } catch {
        raw = {}
      }
    } else if (text.trim() !== "") {
      new URLSearchParams(text).forEach((value, key) => {
        raw[key] = value
      })
    }
    const nested = raw.datastar
    if (typeof nested === "string") {
      try {
        const parsed: unknown = JSON.parse(nested)
        if (typeof parsed === "object" && parsed !== null) {
          return { ...raw, ...(parsed as Params) }
        }
      } catch {
        return raw
      }
    } else if (typeof nested === "object" && nested !== null) {
      return { ...raw, ...(nested as Params) }
    }
    return raw
  })

export const param = (params: Params, key: string): string => stringOf(params[key])

export const htmlResponse = (body: string): HttpServerResponse.HttpServerResponse =>
  HttpServerResponse.text(body, { contentType: "text/html; charset=utf-8" })

export const jsonResponse = (body: unknown): HttpServerResponse.HttpServerResponse =>
  HttpServerResponse.text(JSON.stringify(body), { contentType: "application/json" })

export const markdownResponse = (body: string, filename: string): HttpServerResponse.HttpServerResponse =>
  HttpServerResponse.text(body, {
    contentType: "text/markdown; charset=utf-8",
    headers: { "Content-Disposition": `attachment; filename="${filename}"` }
  })

export interface FragmentPatch {
  readonly selector: string
  readonly html: string
  readonly mode?: "inner" | "outer" | "morph" | "append" | "prepend"
}

export const sseBody = (
  fragments: ReadonlyArray<FragmentPatch> = [],
  signals: Record<string, unknown> = {}
): string => {
  const events: Array<string> = []
  for (const fragment of fragments) {
    const data = [
      `fragments ${fragment.html.replaceAll("\n", " ")}`,
      `selector ${fragment.selector}`,
      `mergeMode ${fragment.mode ?? "inner"}`
    ]
    events.push(`event: datastar-merge-fragments\ndata: ${data.join("\ndata: ")}\n`)
  }
  if (Object.keys(signals).length > 0) {
    events.push(
      `event: datastar-merge-signals\ndata: signals ${JSON.stringify(signals)}\n`
    )
  }
  return events.join("\n")
}

export const sseResponse = (
  fragments: ReadonlyArray<FragmentPatch> = [],
  signals: Record<string, unknown> = {}
): HttpServerResponse.HttpServerResponse =>
  HttpServerResponse.text(sseBody(fragments, signals), {
    contentType: "text/event-stream; charset=utf-8"
  })

export const errorResponse = (status: number, message: string): HttpServerResponse.HttpServerResponse =>
  HttpServerResponse.text(message, { contentType: "text/plain", status })
