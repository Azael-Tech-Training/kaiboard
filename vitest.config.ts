import { defineConfig } from "vitest/config"

export default defineConfig({
  test: {
    include: ["test/**/*.test.ts"],
    env: {
      KAIBOARD_ENV: "test",
      KAIBOARD_DB_PATH: ":memory:",
      KAIBOARD_SCRAPE_MODE: "fixture",
      KAIBOARD_FIXED_NOW: "2026-01-01T00:00:00.000Z"
    },
    testTimeout: 30_000,
    hookTimeout: 30_000
  }
})
