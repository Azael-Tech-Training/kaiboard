import { expect, test } from "@playwright/test"
import { spawn, type ChildProcess } from "node:child_process"
import fs from "node:fs"
import os from "node:os"
import path from "node:path"

const EXAMPLE_URL = "https://sockpuppet.org/blog/2026/08/20/stop-making-tuis/"
const EXAMPLE_PDF_URL = "https://www.cs.unc.edu/techreports/86-020.pdf"

const scenario = (id: string) => ({
  type: "QA-Scenario",
  description: `docs/qa-scenarios.md#${id}`,
})

async function waitForHealth(url: string, timeoutMs = 10_000) {
  const start = Date.now()
  while (Date.now() - start < timeoutMs) {
    try {
      const res = await fetch(url)
      if (res.ok) return
    } catch {
      // retry until server is ready
    }
    await new Promise((r) => setTimeout(r, 150))
  }
  throw new Error(`Timed out waiting for ${url}`)
}

test.describe("Mobile Responsive Bookmark-Only View", () => {
  test.use({ viewport: { width: 390, height: 844 } })

  test.beforeEach(async ({ page }) => {
    await page.request.post("/api/test/reset")
    await page.goto("/")
  })

  test(
    "Disables Kaiboard typing on mobile while allowing bookmark link capture & organization",
    { annotation: scenario("qa-sc-301") },
    async ({ page }) => {
      await test.step("verify typing UI is disabled/hidden and mobile bookmark notice is shown", async () => {
        await expect(page.getByTestId("mobile-typing-notice")).toBeVisible()
        await expect(page.getByTestId("bookmarks-panel")).toBeVisible()
        await expect(page.getByTestId("bookmark-scrape-btn")).toHaveText("Save Bookmark")

        await expect(page.getByTestId("tab-practice")).toBeHidden()
        await expect(page.getByTestId("text-buffer")).toBeHidden()
        await expect(page.getByTestId("keyboard-section")).toBeHidden()
        await expect(page.getByTestId("hidden-input")).toBeDisabled()
      })

      await test.step("create a folder via the mobile slide-over Explorer drawer", async () => {
        await page.getByTestId("btn-toggle-explorer").click()
        await expect(page.getByTestId("vscode-explorer")).toBeVisible()

        await page.getByTestId("btn-new-folder").click()
        await page.getByTestId("new-folder-input").fill("Reading")
        await page.getByTestId("btn-create-folder-confirm").click()
        await expect(page.locator('[data-testid="explorer-folder"][data-folder-name="Reading"]')).toBeVisible()

        await page.getByTestId("btn-close-explorer").click()
        await expect(page.getByTestId("vscode-explorer")).toBeHidden()
      })

      await test.step("record a new bookmark link on mobile and verify it appears in library", async () => {
        await page.getByTestId("bookmark-folder-select").selectOption("Reading")
        await page.getByTestId("bookmark-url-input").fill(EXAMPLE_URL)
        await page.getByTestId("bookmark-scrape-btn").click()

        await expect(page.getByTestId("bookmark-card")).toHaveCount(1)
        const card = page.getByTestId("bookmark-card").first()
        await expect(card).toContainText("Stop Making TUIs")
        await expect(card.getByTestId("bookmark-external-link")).toBeVisible()
        await expect(card.getByTestId("bookmark-open-btn")).toBeHidden()
        await expect(page.getByTestId("bookmark-status")).toContainText("ready for desktop typing")
      })

      await test.step("verify no horizontal overflow on mobile viewport", async () => {
        const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)
        expect(overflow).toBeLessThanOrEqual(2)
      })
    },
  )
})

test.describe("Google Auth Gate, Legacy Owner Data Linking & Multi-Account Isolation", () => {
  const authPort = 3099
  const authBaseURL = `http://127.0.0.1:${authPort}`
  let tmpDataDir = ""
  let authServer: ChildProcess | null = null

  test.beforeAll(async () => {
    tmpDataDir = fs.mkdtempSync(path.join(os.tmpdir(), "kaiboard-auth-e2e-"))

    // 1. Seed a pre-existing legacy bookmark before auth is enabled (using a quick temp run)
    const seedServer = spawn("./bin/kaiboard", ["-port", String(authPort), "-dir", tmpDataDir], {
      env: {
        ...process.env,
        KAIBOARD_SCRAPE_MODE: "fixture",
      },
      stdio: "pipe",
    })
    try {
      await waitForHealth(`${authBaseURL}/health`)
      const res = await fetch(`${authBaseURL}/api/bookmarks`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ url: EXAMPLE_URL }),
      })
      if (!res.ok) throw new Error(`Seed bookmark failed: ${res.status}`)
    } finally {
      seedServer.kill("SIGTERM")
      await new Promise((r) => seedServer.once("exit", r))
    }

    // 2. Boot the server with Auth enabled + owner email linked to legacy root data
    authServer = spawn("./bin/kaiboard", ["-port", String(authPort), "-dir", tmpDataDir], {
      env: {
        ...process.env,
        KAIBOARD_SCRAPE_MODE: "fixture",
        KAIBOARD_ENABLE_TEST_AUTH: "1",
        KAIBOARD_ENABLE_TEST_RESET: "1",
        KAIBOARD_OWNER_EMAIL: "galfan18kasec@gmail.com",
      },
      stdio: "pipe",
    })
    await waitForHealth(`${authBaseURL}/health`)
  })

  test.afterAll(async () => {
    if (authServer) {
      authServer.kill("SIGTERM")
      await new Promise((r) => authServer?.once("exit", r))
    }
    if (tmpDataDir) {
      fs.rmSync(tmpDataDir, { recursive: true, force: true })
    }
  })

  test(
    "Enforces Google sign-in gate, links legacy data to owner, and isolates bookmarks per account",
    { annotation: scenario("qa-sc-302") },
    async ({ browser }) => {
      const ownerCtx = await browser.newContext()
      const friendCtx = await browser.newContext()
      const ownerPage = await ownerCtx.newPage()
      const friendPage = await friendCtx.newPage()

      try {
        await test.step("unauthenticated visitor sees Google Sign-In gate and gets 401 on API", async () => {
          await ownerPage.goto(authBaseURL)
          await expect(ownerPage.getByTestId("auth-gate")).toBeVisible()
          await expect(ownerPage.getByTestId("btn-google-login")).toBeVisible()
          await expect(ownerPage.getByTestId("bookmarks-panel")).toBeHidden()

          const unauthRes = await ownerPage.request.get(`${authBaseURL}/api/bookmarks`)
          expect(unauthRes.status()).toBe(401)
        })

        await test.step("owner signs in and inherits pre-existing legacy bookmark intact", async () => {
          const loginRes = await ownerPage.request.post(`${authBaseURL}/api/test/login`, {
            data: {
              sub: "google-sub-owner",
              email: "galfan18kasec@gmail.com",
              name: "Gelaz",
            },
          })
          expect(loginRes.ok()).toBeTruthy()

          await ownerPage.goto(authBaseURL)
          await expect(ownerPage.getByTestId("auth-gate")).toBeHidden()
          await expect(ownerPage.getByTestId("account-menu")).toBeVisible()
          await expect(ownerPage.getByTestId("account-user-email")).toHaveText("galfan18kasec@gmail.com")

          await ownerPage.getByTestId("tab-bookmarks").click()
          await expect(ownerPage.getByTestId("bookmark-card")).toHaveCount(1)
          await expect(ownerPage.getByTestId("bookmark-card").first()).toContainText("Stop Making TUIs")
        })

        await test.step("second Google account signs in and gets a completely separate bookmark library", async () => {
          const friendLoginRes = await friendPage.request.post(`${authBaseURL}/api/test/login`, {
            data: {
              sub: "google-sub-friend",
              email: "friend@example.com",
              name: "Friend",
            },
          })
          expect(friendLoginRes.ok()).toBeTruthy()

          await friendPage.goto(authBaseURL)
          await expect(friendPage.getByTestId("account-user-email")).toHaveText("friend@example.com")
          await friendPage.getByTestId("tab-bookmarks").click()

          // Starts empty — does NOT see owner's legacy bookmark
          await expect(friendPage.getByTestId("bookmark-card")).toHaveCount(0)

          // Friend saves their own PDF bookmark into library
          await friendPage.getByTestId("bookmark-url-input").fill(EXAMPLE_PDF_URL)
          await friendPage.getByTestId("bookmark-queue-btn").click()
          await expect(friendPage.getByTestId("bookmark-card")).toHaveCount(1)
          await expect(friendPage.getByTestId("bookmark-card").first()).toContainText("No Silver Bullet")

          // Owner reloads and STILL sees only their own bookmark
          await ownerPage.reload()
          await expect(ownerPage.getByTestId("bookmark-card")).toHaveCount(1)
          await expect(ownerPage.getByTestId("bookmark-card").first()).toContainText("Stop Making TUIs")
        })

        await test.step("signing out returns to the Google Sign-In gate", async () => {
          await ownerPage.getByTestId("btn-logout").click()
          await expect(ownerPage.getByTestId("auth-gate")).toBeVisible()
          await expect(ownerPage.getByTestId("account-menu")).toBeHidden()
        })
      } finally {
        await ownerCtx.close()
        await friendCtx.close()
      }
    },
  )
})
