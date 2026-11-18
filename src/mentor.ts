import type { Chunk, Question, TeachTurn } from "./domain.js"

const sentencesOf = (text: string): ReadonlyArray<string> =>
  text
    .replace(/^#{1,6}\s+/gm, "")
    .split(/(?<=[.!?])\s+/)
    .map((sentence) => sentence.trim().replace(/[`*_>#-]/g, "").trim())
    .filter((sentence) => sentence.length > 12)

const pointsOf = (chunk: Pick<Chunk, "heading" | "content">): ReadonlyArray<string> => {
  const sentences = sentencesOf(chunk.content)
  return [sentences[0] ?? chunk.heading, sentences[1] ?? chunk.heading, sentences.at(-1) ?? chunk.heading]
    .filter((point, index, all) => all.indexOf(point) === index)
    .map((point) => point.slice(0, 160))
}

export const questionsFor = (
  chunk: Pick<Chunk, "id" | "heading" | "content">
): ReadonlyArray<Question> => {
  const points = pointsOf(chunk)
  const specs: ReadonlyArray<{ kind: Question["kind"]; text: string }> = [
    {
      kind: "recall",
      text: `What is the key idea of "${chunk.heading}"? Summarize it in your own words (2-3 sentences).`
    },
    {
      kind: "comprehension",
      text: `Why does the article argue this approach matters? What would break without it?`
    },
    {
      kind: "connect",
      text: `Where would you apply this idea, and what is one trade-off?`
    }
  ]
  return specs.map((spec, index) => ({
    id: `${chunk.id}-q${index + 1}`,
    kind: spec.kind,
    text: spec.text,
    expectedPoints: points
  }))
}

const tokensOf = (text: string): Set<string> =>
  new Set(text.toLowerCase().match(/[a-z]{4,}/g) ?? [])

const overlaps = (answer: string, expectedPoints: ReadonlyArray<string>): boolean => {
  const answerTokens = tokensOf(answer)
  return expectedPoints.some((point) => {
    for (const token of tokensOf(point)) {
      if (answerTokens.has(token)) return true
    }
    return false
  })
}

export const feedbackFor = (
  turn: TeachTurn,
  answer: string,
  action: "answer" | "skip" | "reveal" | "why" | "challenge" = "answer"
): { readonly stage: "hint" | "revealed" | "mastered"; readonly text: string } => {
  const points = turn.question.expectedPoints
  const first = points[0] ?? turn.question.text

  if (action === "skip" || action === "reveal" || turn.missCount >= 1) {
    return {
      stage: "revealed",
      text: `Reveal: ${points.join(" ")} - from "${turn.question.text}" in this chunk.`
    }
  }

  if (action === "why" || action === "challenge") {
    return {
      stage: "hint",
      text: `I flagged that because this chunk states: "${first}". Point at a different sentence if you want to push back.`
    }
  }

  if (answer.trim().length < 20 || !overlaps(answer, points)) {
    return {
      stage: "hint",
      text: `Hint: try to explain it in your own words. The chunk says "${first}". Why does that matter here?`
    }
  }

  return {
    stage: "mastered",
    text: `Nice - you captured "${first}". That is the core idea; see if you can name a trade-off.`
  }
}
