import { defineConfig, devices } from "@playwright/test"

export default defineConfig({
  testDir: "./e2e",
  fullyParallel: false,
  workers: 1,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  reporter: [["list"], ["html", { open: "never" }]],
  outputDir: "test-results",
  expect: { timeout: 10_000 },
  use: {
    baseURL: "http://127.0.0.1:3000",
    actionTimeout: 10_000,
    navigationTimeout: 30_000,
    trace: "on-first-retry",
    screenshot: "only-on-failure"
  },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
  webServer: {
    command: "npm run dev:e2e",
    url: "http://127.0.0.1:3000/health",
    reuseExistingServer: !process.env.CI,
    timeout: 120_000,
    stdout: "pipe",
    stderr: "pipe",
    env: {
      PORT: "3000",
      KAIBOARD_ENV: "test",
      KAIBOARD_DB_PATH: ":memory:",
      KAIBOARD_SCRAPE_MODE: "fixture",
      KAIBOARD_TYPING_CHECKPOINT_MS: "250",
      KAIBOARD_FIXED_NOW: "2026-01-01T00:00:00.000Z"
    }
  }
})
