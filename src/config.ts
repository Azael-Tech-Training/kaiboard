export const config = {
  port: Number(process.env.PORT ?? 3000),
  dbPath: process.env.KAIBOARD_DB_PATH ?? "kaiboard.db",
  isTest: process.env.KAIBOARD_ENV === "test",
  scrapeMode: process.env.KAIBOARD_SCRAPE_MODE === "live" ? "live" : "fixture",
  checkpointMs: Number(process.env.KAIBOARD_TYPING_CHECKPOINT_MS ?? 30_000),
  fixedNow: process.env.KAIBOARD_FIXED_NOW
} as const

export const nowIso = (): string => config.fixedNow ?? new Date().toISOString()
export const nowMs = (): number => Date.parse(nowIso())
