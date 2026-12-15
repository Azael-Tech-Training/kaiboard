import { defineConfig, devices } from "@playwright/test"

const port = Number(process.env.KAIBOARD_TEST_PORT || 3100)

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
    baseURL: `http://127.0.0.1:${port}`,
    actionTimeout: 10_000,
    navigationTimeout: 30_000,
    trace: "on-first-retry",
    screenshot: "only-on-failure"
  },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
  webServer: {
    command: `./bin/kaiboard -port ${port} -dir ./data/test`,
    url: `http://127.0.0.1:${port}/health`,
    reuseExistingServer: false,
    timeout: 15_000,
    stdout: "pipe",
    stderr: "pipe",
    env: {
      KAIBOARD_SCRAPE_MODE: "fixture",
      KAIBOARD_ENABLE_TEST_RESET: "1"
    }
  }
})
