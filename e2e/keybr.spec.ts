import { expect, test, type Page } from "@playwright/test"

const scenario = (id: string) => ({
  type: "QA-Scenario",
  description: `docs/qa-scenarios.md#${id}`,
})

const resetState = async (page: Page) => {
  await page.request.post("/api/test/reset")
}

test.describe("Keybr Touch Typing Main Screen", () => {
  test.beforeEach(async ({ page }) => {
    await resetState(page)
    await page.goto("/")
  })

  test("Main screen layout & initial calibration state", { annotation: scenario("qa-sc-101") }, async ({ page }) => {
    await test.step("verify real-time SSE connection badge", async () => {
      await expect(page.getByTestId("status-badge")).toContainText("Live Connected")
    })

    await test.step("verify initial metrics strip display", async () => {
      await expect(page.getByTestId("metric-speed")).toHaveText("0.0wpm")
      await expect(page.getByTestId("metric-accuracy")).toHaveText("0%")
      await expect(page.getByTestId("metric-score")).toHaveText("0")
    })

    await test.step("verify 26-key unlock strip with initial 6 keys", async () => {
      const keysStrip = page.getByTestId("keys-strip")
      await expect(keysStrip).toBeVisible()
      // First 6 keys are unlocked in Keybr order (E, N, I, A, R, L)
      const unlockedKeys = keysStrip.locator(".key-badge.unlocked, .key-badge.current")
      await expect(unlockedKeys).toHaveCount(6)

      // Target key is E
      await expect(page.getByTestId("current-key-badge")).toHaveText("E")
      await expect(page.getByTestId("calibration-status")).toContainText("Not calibrated")
    })

    await test.step("verify practice text buffer and virtual SVG keyboard", async () => {
      const textBuffer = page.getByTestId("text-buffer")
      await expect(textBuffer).toBeVisible()
      const firstChar = textBuffer.locator(".char-span").first()
      await expect(firstChar).toHaveClass(/cursor/)

      // SVG keyboard with keys rendered
      await expect(page.getByTestId("keyboard-svg")).toBeVisible()
      await expect(page.locator(".svg-key")).toHaveCount(58)
    })
  })

  test("Keystroke accuracy, streak & live speed", { annotation: scenario("qa-sc-102") }, async ({ page }) => {
    await test.step("identify active character to type", async () => {
      const activeCharSpan = page.locator(".char-span.cursor")
      await expect(activeCharSpan).toBeVisible()
      const activeChar = await activeCharSpan.innerText()

      // Focus hidden input
      await page.getByTestId("hidden-input").focus()

      // Press the exact character
      await page.keyboard.press(activeChar === "␣" ? "Space" : activeChar)
    })

    await test.step("verify character marked as hit and cursor advanced", async () => {
      const firstCharSpan = page.locator("#char-0")
      await expect(firstCharSpan).toHaveClass(/hit/)

      const nextCharSpan = page.locator("#char-1")
      await expect(nextCharSpan).toHaveClass(/cursor/)
    })

    await test.step("verify accuracy streak and speed metric updated", async () => {
      await expect(page.getByTestId("accuracy-streak")).toContainText("Streak: 1 keys without error")
      await expect(page.getByTestId("metric-accuracy")).toHaveText("100%")
    })
  })

  test("Keybr strict error penalty & target key guidance", { annotation: scenario("qa-sc-103") }, async ({ page }) => {
    await test.step("type an intentional incorrect character", async () => {
      const activeChar = await page.locator(".char-span.cursor").innerText()
      // Choose an opposite char
      const wrongKey = activeChar === "z" ? "x" : "z"

      await page.getByTestId("hidden-input").focus()
      await page.keyboard.press(wrongKey)
    })

    await test.step("verify cursor stays anchored on same character with error highlight", async () => {
      const activeSpan = page.locator("#char-0")
      // In Keybr, cursor remains on char 0 and gains miss styling
      await expect(activeSpan).toHaveClass(/miss/)
      await expect(activeSpan).toHaveClass(/cursor/)
    })

    await test.step("verify streak resets to no accuracy streaks", async () => {
      await expect(page.getByTestId("accuracy-streak")).toHaveText("No accuracy streaks.")
    })
  })

  test("Lesson reset & skip controls", { annotation: scenario("qa-sc-104") }, async ({ page }) => {
    await test.step("type characters then trigger reset", async () => {
      const activeChar = await page.locator(".char-span.cursor").innerText()
      await page.getByTestId("hidden-input").focus()
      await page.keyboard.press(activeChar === "␣" ? "Space" : activeChar)
      await expect(page.locator("#char-0")).toHaveClass(/hit/)

      // Click Reset Button
      await page.getByTestId("btn-reset").click()

      // Cursor is back at char-0 with clean pending status
      await expect(page.locator("#char-0")).toHaveClass(/cursor/)
      await expect(page.locator("#char-0")).not.toHaveClass(/hit/)
    })

    await test.step("trigger skip button to load a new lesson", async () => {
      const originalText = await page.getByTestId("text-buffer").innerText()
      await page.getByTestId("btn-skip").click()

      // Buffer reloads with fresh generated practice words
      await expect(page.locator(".char-span.cursor")).toBeVisible()
    })
  })

  test("Virtual SVG keyboard & dark/light theme toggle", { annotation: scenario("qa-sc-105") }, async ({ page }) => {
    await test.step("toggle virtual keyboard visibility", async () => {
      const kbSection = page.getByTestId("keyboard-section")
      await expect(kbSection).toBeVisible()

      await page.getByTestId("btn-toggle-keyboard").click()
      await expect(kbSection).toHaveClass(/hidden-kb/)

      await page.getByTestId("btn-toggle-keyboard").click()
      await expect(kbSection).not.toHaveClass(/hidden-kb/)
    })

    await test.step("toggle light and dark theme", async () => {
      const html = page.locator("html")
      await expect(html).toHaveAttribute("data-theme", "light")

      await page.getByTestId("theme-toggle").click()
      await expect(html).toHaveAttribute("data-theme", "dark")

      await page.getByTestId("theme-toggle").click()
      await expect(html).toHaveAttribute("data-theme", "light")
    })
  })

  test("Lesson completion & progression", { annotation: scenario("qa-sc-106") }, async ({ page }) => {
    await test.step("simulate lesson completion via API and verify UI reaction", async () => {
      // Post completed lesson result
      const completeRes = await page.request.post("/api/lesson/complete", {
        data: {
          speedWpm: 48.5,
          accuracy: 96.0,
          score: 310,
          errors: 2,
          totalKeys: 120,
          durationSecs: 25.0
        }
      })
      expect(completeRes.ok()).toBeTruthy()

      // SSE broadcasts lesson:completed and updates metrics
      await expect(page.getByTestId("metric-speed")).toHaveText("48.5wpm")
      await expect(page.getByTestId("metric-accuracy")).toHaveText("96%")
      await expect(page.getByTestId("metric-score")).toHaveText("310")
    })
  })
})
