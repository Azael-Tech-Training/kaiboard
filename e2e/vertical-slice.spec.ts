import { expect, test, type Page } from "@playwright/test"

const FIXTURE_URL = "https://example.test/articles/fan-out-fan-in"
const scenario = (id: string) => ({
  type: "QA-Scenario",
  description: `docs/qa-scenarios.md#${id}`,
})

const reset = async (page: Page) => {
  await page.request.post("/api/test/reset", { data: { mode: "empty" } })
}

const pasteBookmark = async (page: Page) => {
  await page.goto("/")
  await page.getByTestId("bookmark-url").fill(FIXTURE_URL)
  await page.getByTestId("paste-bookmark").click()
  await expect(page.getByTestId("ingest-status")).toHaveAttribute("data-state", "ready")
}

const openFirstChunk = async (page: Page) => {
  await page.getByTestId("chunk-link").first().click()
  await expect(page.getByTestId("typing-pane")).toBeVisible()
}

const completeTypingSession = async (page: Page) => {
  const source = await page.getByTestId("chunk-source").innerText()
  await page.getByTestId("typing-input").fill(source)
  await expect(page.getByTestId("typing-stats")).not.toHaveAttribute("data-wpm", "0")
  await page.getByTestId("finish-chunk").click()
  await expect(page.getByTestId("export-link")).toBeVisible()
}

test.beforeEach(async ({ page }) => {
  await reset(page)
})

test("paste a Bookmark URL", { annotation: scenario("qa-sc-001") }, async ({ page }) => {
  await test.step("submit a URL", async () => {
    await pasteBookmark(page)
  })

  await test.step("verify Bookmark and Chunks are shown", async () => {
    await expect(page.getByTestId("bookmark-row")).toHaveCount(1)
    await expect(page.getByTestId("bookmark-status")).toHaveText("ready")
    await expect(page.getByTestId("chunk-row")).toHaveCount(2)
  })
})

test("list persisted Bookmarks", { annotation: scenario("qa-sc-002") }, async ({ page }) => {
  await test.step("create a Bookmark", async () => {
    await pasteBookmark(page)
  })

  await test.step("reload and verify persistence", async () => {
    await page.reload()
    await expect(page.getByTestId("bookmark-row")).toHaveCount(1)
    await expect(page.getByTestId("chunk-row")).toHaveCount(2)
  })
})

test("open a Chunk", { annotation: scenario("qa-sc-003") }, async ({ page }) => {
  await test.step("create Chunks", async () => {
    await pasteBookmark(page)
  })

  await test.step("open the first Chunk", async () => {
    await openFirstChunk(page)
    await expect(page.getByTestId("chunk-heading")).not.toBeEmpty()
    await expect(page.getByTestId("chunk-source")).not.toBeEmpty()
  })
})

test("type a Chunk", { annotation: scenario("qa-sc-004") }, async ({ page }) => {
  await test.step("create and open a Chunk", async () => {
    await pasteBookmark(page)
    await openFirstChunk(page)
  })

  await test.step("type and checkpoint", async () => {
    const source = await page.getByTestId("chunk-source").innerText()
    await page.getByTestId("typing-input").fill(source)
    await expect(page.getByTestId("typing-stats")).not.toHaveAttribute("data-wpm", "0")
    await expect(page.getByTestId("typing-stats")).toHaveAttribute("data-accuracy", "100")
  })

  await test.step("finish button is enabled", async () => {
    await expect(page.getByTestId("finish-chunk")).toBeEnabled()
  })
})

test("complete a Typing Session", { annotation: scenario("qa-sc-005") }, async ({ page }) => {
  await test.step("complete a Typing Session", async () => {
    await pasteBookmark(page)
    await openFirstChunk(page)
    await completeTypingSession(page)
  })

  await test.step("verify session completion and export availability", async () => {
    await expect(page.getByTestId("export-link")).toBeVisible()
    await expect(page.getByTestId("typing-stats")).toBeVisible()
  })
})

test("export an Export Snapshot", { annotation: scenario("qa-sc-006") }, async ({ page }) => {
  let bookmarkId = ""

  await test.step("create a completed session", async () => {
    await pasteBookmark(page)
    await openFirstChunk(page)
    await completeTypingSession(page)
    bookmarkId = (await page.getByTestId("bookmark-row").getAttribute("data-bookmark-id")) ?? ""
  })

  await test.step("fetch the Export Snapshot", async () => {
    const response = await page.request.get(`/bookmarks/${bookmarkId}/export`)
    expect(response.ok()).toBeTruthy()
    const markdown = await response.text()
    expect(markdown).toContain("Fixture:")
    expect(markdown).toContain("Typed Chunks")
  })
})
