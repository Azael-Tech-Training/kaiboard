import { expect, test, type Page } from "@playwright/test"

const EXAMPLE_URL = "https://sockpuppet.org/blog/2026/08/20/stop-making-tuis/"

const scenario = (id: string) => ({
  type: "QA-Scenario",
  description: `docs/qa-scenarios.md#${id}`,
})

const resetState = async (page: Page) => {
  await page.request.post("/api/test/reset")
}

const openBookmarksAndScrapeExample = async (page: Page) => {
  await page.getByTestId("tab-bookmarks").click()
  await expect(page.getByTestId("bookmarks-panel")).toBeVisible()
  await page.getByTestId("bookmark-url-input").fill(EXAMPLE_URL)
  await page.getByTestId("bookmark-scrape-btn").click()
  await expect(page.getByTestId("practice-workspace")).toBeVisible()
  await expect(page.getByTestId("quest-hud")).toBeVisible()
}

test.describe("Bookmark Quests, Checkpoints, Rabbit Holes & Gamelogy", () => {
  test.beforeEach(async ({ page }) => {
    await resetState(page)
    await page.goto("/")
  })

  test("Scrape a Bookmark URL into typable subtitle checkpoints", { annotation: scenario("qa-sc-201") }, async ({ page }) => {
    await test.step("switch to Bookmarks tab and scrape Stop Making TUIs", async () => {
      await openBookmarksAndScrapeExample(page)
    })

    await test.step("verify subtitle checkpoints and stage map rendered", async () => {
      await expect(page.getByTestId("checkpoint-stage-pill")).toHaveText("Checkpoint 1 / 3")
      await expect(page.getByTestId("checkpoint-title")).toHaveText("Stop Making TUIs")
      await expect(page.getByTestId("checkpoint-node-0")).toBeVisible()
      await expect(page.getByTestId("checkpoint-node-1")).toBeVisible()
      await expect(page.getByTestId("checkpoint-node-2")).toBeVisible()
    })

    await test.step("verify typable text buffer and inline rabbit hole card", async () => {
      await expect(page.getByTestId("text-buffer")).toContainText("MDV.app")
      await expect(page.getByTestId("rabbithole-card")).toHaveCount(1)
      await expect(page.getByTestId("rabbithole-card").first()).toContainText("MDV.app")
    })
  })

  test("Type a checkpoint, discover inline rabbit holes & earn gamelogy rewards", { annotation: scenario("qa-sc-202") }, async ({ page }) => {
    await test.step("scrape example bookmark", async () => {
      await openBookmarksAndScrapeExample(page)
    })

    await test.step("type through the entire first checkpoint accurately", async () => {
      const rawText = await page.getByTestId("text-buffer").innerText()
      const typable = rawText.replace(/␣/g, " ")
      await page.getByTestId("hidden-input").focus()

      for (const ch of typable) {
        await page.keyboard.press(ch === " " ? "Space" : ch)
      }
    })

    await test.step("verify inline rabbit hole discovered, bonfire lit, XP and badge awarded", async () => {
      await expect(page.getByTestId("checkpoint-banner")).toBeVisible()
      await expect(page.getByTestId("banner-stars")).toContainText("★★★")
      await expect(page.getByTestId("banner-xp")).toContainText("XP")
      await expect(page.getByTestId("banner-badges")).toContainText("First Bonfire Lit")

      // Gamelogy HUD reflects earned XP and combo multiplier
      await expect(page.getByTestId("hud-xp")).not.toHaveText("0 XP")
      await expect(page.getByTestId("checkpoint-node-0")).toHaveClass(/cleared/)
    })
  })

  test("Dive down a rabbit hole & surface via breadcrumbs", { annotation: scenario("qa-sc-203") }, async ({ page }) => {
    await test.step("scrape Stop Making TUIs at Depth 0", async () => {
      await openBookmarksAndScrapeExample(page)
      await expect(page.getByTestId("crumb-depth-0")).toContainText("Depth 0: Stop Making TUIs")
    })

    await test.step("dive into the MDV.app rabbit hole to Depth 1", async () => {
      await page.getByTestId("rabbithole-dive-btn").first().click()
      await expect(page.getByTestId("crumb-depth-1")).toContainText("Depth 1: MDV.app")
      await expect(page.getByTestId("checkpoint-title")).toHaveText("MDV.app")
      await expect(page.getByTestId("hud-xp")).toContainText("50 XP")
      await expect(page.getByTestId("badges-strip")).toContainText("Down the Rabbit Hole")
    })

    await test.step("surface back to Depth 0 parent quest via breadcrumb", async () => {
      await page.getByTestId("crumb-depth-0").click()
      await expect(page.getByTestId("checkpoint-title")).toHaveText("Stop Making TUIs")
      await expect(page.getByTestId("rabbithole-status").first()).toContainText("Visited")
    })
  })

  test("Navigate subtitle checkpoints via bonfire stage map", { annotation: scenario("qa-sc-204") }, async ({ page }) => {
    await test.step("scrape Stop Making TUIs and jump to Checkpoint 2", async () => {
      await openBookmarksAndScrapeExample(page)
      await page.getByTestId("checkpoint-node-1").click()
    })

    await test.step("verify subtitle, text buffer, and Ratatui rabbit hole updated", async () => {
      await expect(page.getByTestId("checkpoint-stage-pill")).toHaveText("Checkpoint 2 / 3")
      await expect(page.getByTestId("checkpoint-title")).toHaveText("But First, A Word About CLIs and TUIs")
      await expect(page.getByTestId("text-buffer")).toContainText("Ratatui")
      await expect(page.getByTestId("rabbithole-card").first()).toContainText("Ratatui")
    })
  })

  test("Bookmark library lists all links, tracks progress, queues more, and persists on refresh", { annotation: scenario("qa-sc-205") }, async ({ page }) => {
    await test.step("add first bookmark, return to Bookmarks library, and queue a second bookmark without switching", async () => {
      await openBookmarksAndScrapeExample(page)
      await expect(page.getByTestId("checkpoint-title")).toHaveText("Stop Making TUIs")

      await page.getByTestId("tab-bookmarks").click()
      await expect(page.getByTestId("bookmark-card")).toHaveCount(1)

      await page.getByTestId("bookmark-url-input").fill("https://ratatui.rs/")
      await page.getByTestId("bookmark-queue-btn").click()

      await expect(page.getByTestId("bookmark-card")).toHaveCount(2)
      await expect(page.getByTestId("tab-bookmarks-count")).toHaveText("2")
      await expect(page.getByTestId("bookmarks-overview")).toContainText("2 links")
      // Stayed in Bookmarks library because Ratatui was queued
      await expect(page.getByTestId("bookmarks-panel")).toBeVisible()
    })

    await test.step("complete a checkpoint in Practice and verify library progress updates", async () => {
      await page.getByTestId("tab-practice").click()
      await expect(page.getByTestId("checkpoint-title")).toHaveText("Stop Making TUIs")

      const rawText = await page.getByTestId("text-buffer").innerText()
      const typable = rawText.replace(/␣/g, " ")
      await page.getByTestId("hidden-input").focus()
      for (const ch of typable) {
        await page.keyboard.press(ch === " " ? "Space" : ch)
      }

      await expect(page.getByTestId("checkpoint-banner")).toBeVisible()

      await page.getByTestId("tab-bookmarks").click()
      const stopTuisCard = page.locator('[data-testid="bookmark-card"]', { hasText: "Stop Making TUIs" })
      await expect(stopTuisCard.getByTestId("bookmark-card-checkpoints")).toHaveText("1 / 3 checkpoints")
      await expect(stopTuisCard.getByTestId("bookmark-card-percent")).toHaveText("33%")
      await expect(stopTuisCard.getByTestId("bookmark-card-status")).toHaveText("In Progress")
      await expect(page.getByTestId("library-overall-stats")).toContainText("1/4 checkpoints (25%)")
    })

    await test.step("filter library and verify refresh keeps Bookmarks section and progress", async () => {
      await page.getByTestId("filter-completed").click()
      await expect(page.getByTestId("bookmark-card")).toHaveCount(0)
      await page.getByTestId("filter-all").click()
      await expect(page.getByTestId("bookmark-card")).toHaveCount(2)

      // Refresh browser -> stays in Bookmarks section with both links and progress intact
      await page.reload()
      await expect(page.getByTestId("bookmarks-panel")).toBeVisible()
      await expect(page.getByTestId("bookmark-card")).toHaveCount(2)
      const stopTuisCard = page.locator('[data-testid="bookmark-card"]', { hasText: "Stop Making TUIs" })
      await expect(stopTuisCard.getByTestId("bookmark-card-percent")).toHaveText("33%")
    })
  })

  test("Visual artifacts gameology: inspect & claim post images for XP and badges", { annotation: scenario("qa-sc-206") }, async ({ page }) => {
    await test.step("scrape Stop Making TUIs and verify Visual Artifact card rendered in right-side gadgets", async () => {
      await openBookmarksAndScrapeExample(page)
      await expect(page.getByTestId("gadgets-rail")).toBeVisible()
      await expect(page.getByTestId("image-artifacts-deck")).toBeVisible()
      await expect(page.getByTestId("image-artifact-card")).toHaveCount(1)
      await expect(page.getByTestId("image-artifact-status").first()).toContainText("Uninspected Relic")
    })

    await test.step("open lightbox, enter observation note, and claim artifact (+25 XP)", async () => {
      await page.getByTestId("btn-inspect-image").first().click()
      await expect(page.getByTestId("image-lightbox-modal")).toBeVisible()
      await expect(page.getByTestId("lightbox-image")).toHaveAttribute("src", /SCR-MDV\.png/)
      await page.getByTestId("image-note-input").fill("Native macOS typography looks super crisp")
      await page.getByTestId("btn-claim-image").click()
    })

    await test.step("verify Collected status, +25 XP, Visual Archivist badge, and note in .md output", async () => {
      await expect(page.getByTestId("image-lightbox-modal")).toBeHidden()
      await expect(page.getByTestId("image-artifact-status").first()).toContainText("Collected")
      await expect(page.getByTestId("hud-xp")).toHaveText("25 XP")
      await expect(page.getByTestId("badges-strip")).toContainText("Visual Archivist")

      await page.getByTestId("tab-bookmarks").click()
      await page.getByTestId("bookmark-view-output-btn").first().click()
      await expect(page.getByTestId("output-viewer-modal")).toBeVisible()
      await expect(page.getByTestId("output-file-content")).toContainText("Native macOS typography looks super crisp")
    })
  })

  test("VS Code File Explorer (Cmd+B / Ctrl+B), bookmark folders & output viewer", { annotation: scenario("qa-sc-207") }, async ({ page }) => {
    await test.step("toggle VS Code Explorer open via Ctrl+B and create Papers folder", async () => {
      await expect(page.getByTestId("vscode-explorer")).toBeHidden()
      await page.keyboard.press("Control+b")
      await expect(page.getByTestId("vscode-explorer")).toBeVisible()

      await page.getByTestId("btn-new-folder").click()
      await page.getByTestId("new-folder-input").fill("Papers")
      await page.getByTestId("btn-create-folder-confirm").click()
      await expect(page.locator('[data-testid="explorer-folder"][data-folder-name="Papers"]')).toBeVisible()
    })

    await test.step("scrape bookmark into Papers folder and open written output .md file from Explorer tree", async () => {
      await page.getByTestId("tab-bookmarks").click()
      await page.getByTestId("bookmark-folder-select").selectOption("Papers")
      await page.getByTestId("bookmark-url-input").fill(EXAMPLE_URL)
      await page.getByTestId("bookmark-scrape-btn").click()

      const papersFolder = page.locator('[data-testid="explorer-folder"][data-folder-name="Papers"]')
      const fileItem = papersFolder.getByTestId("explorer-file").first()
      await expect(fileItem).toContainText("stop-making-tuis.md")

      await fileItem.click()
      await expect(page.getByTestId("output-viewer-modal")).toBeVisible()
      await expect(page.getByTestId("output-file-path")).toHaveText("library/Papers/stop-making-tuis.md")
      await expect(page.getByTestId("output-file-content")).toContainText('folder: "Papers"')
      await expect(page.getByTestId("output-file-content")).toContainText("source: web")
    })

    await test.step("close modal with Escape and toggle Explorer closed with Ctrl+B", async () => {
      await page.keyboard.press("Escape")
      await expect(page.getByTestId("output-viewer-modal")).toBeHidden()
      await page.keyboard.press("Control+b")
      await expect(page.getByTestId("vscode-explorer")).toBeHidden()
    })
  })

  test("Scrape X posts & PDFs with source tags, useless tags, and source filters", { annotation: scenario("qa-sc-208") }, async ({ page }) => {
    await test.step("scrape X article example and verify X source tag, useless tag, and images", async () => {
      await page.getByTestId("tab-bookmarks").click()
      await page.getByTestId("bookmark-example-x-btn").click()
      await expect(page.getByTestId("checkpoint-title")).toHaveText("What happens if P = NP?")
      await expect(page.getByTestId("image-artifacts-deck")).toBeVisible()

      await page.getByTestId("tab-bookmarks").click()
      const xCard = page.locator('[data-testid="bookmark-card"]', { hasText: "What happens if P = NP?" })
      await expect(xCard.getByTestId("source-tag")).toContainText("x")
      const uselessBefore = await xCard.getByTestId("useless-tag").innerText()
      await xCard.getByTestId("btn-reroll-useless").click()
      await expect(xCard.getByTestId("useless-tag")).not.toHaveText(uselessBefore)
    })

    await test.step("scrape PDF example and verify PDF source tag and filters", async () => {
      await page.getByTestId("bookmark-example-pdf-btn").click()
      await expect(page.getByTestId("quest-hud")).toBeVisible()

      await page.getByTestId("tab-bookmarks").click()
      const pdfCard = page.locator('[data-testid="bookmark-card"]', { hasText: "No Silver Bullet" })
      await expect(pdfCard.getByTestId("source-tag")).toContainText("pdf")

      // Filter by X -> only 1 card
      await page.getByTestId("filter-x").click()
      await expect(page.getByTestId("bookmark-card")).toHaveCount(1)
      await expect(page.getByTestId("bookmark-card").first()).toContainText("What happens if P = NP?")

      // Filter by PDF -> only 1 card
      await page.getByTestId("filter-pdf").click()
      await expect(page.getByTestId("bookmark-card")).toHaveCount(1)
      await expect(page.getByTestId("bookmark-card").first()).toContainText("No Silver Bullet")
    })
  })

  test("Separates Bookmarks library from Practice typing, renders formatted indented blocks & right-side gadgets", { annotation: scenario("qa-sc-209") }, async ({ page }) => {
    await test.step("Bookmarks tab shows only bookmark library & progress without keyboard or typing buffer", async () => {
      await page.getByTestId("tab-bookmarks").click()
      await expect(page.getByTestId("bookmarks-panel")).toBeVisible()
      await expect(page.getByTestId("typing-section")).toBeHidden()
      await expect(page.getByTestId("keyboard-section")).toBeHidden()
      await expect(page.getByTestId("gadgets-rail")).toBeHidden()
    })

    await test.step("scraping a bookmark switches to Practice prefilled with formatted blocks and right-side gadgets", async () => {
      await page.getByTestId("bookmark-url-input").fill("https://github.com/tqbf/mdv")
      await page.getByTestId("bookmark-scrape-btn").click()

      await expect(page.getByTestId("tab-practice")).toHaveClass(/active/)
      await expect(page.getByTestId("bookmarks-panel")).toBeHidden()
      await expect(page.getByTestId("practice-source-bar")).toBeVisible()
      await expect(page.getByTestId("source-bookmark-btn")).toHaveClass(/active/)

      // Jump to Checkpoint 2 ("Why Native Wins") which contains nested lists & blockquote
      await page.getByTestId("checkpoint-node-1").click()
      await expect(page.getByTestId("checkpoint-title")).toHaveText("Why Native Wins")

      // Verify formatted document blocks: paragraph, depth-1 & depth-2 list items, blockquote
      await expect(page.getByTestId("doc-block-paragraph")).toBeVisible()
      await expect(page.locator('[data-testid="doc-list-item"][data-depth="1"]')).toHaveCount(1)
      await expect(page.locator('[data-testid="doc-list-item"][data-depth="2"]')).toHaveCount(2)
      await expect(page.getByTestId("doc-block-quote")).toBeVisible()

      // Verify right-side Gadgets rail is positioned to the right of the typing section on desktop
      const typingBox = await page.getByTestId("typing-section").boundingBox()
      const railBox = await page.getByTestId("gadgets-rail").boundingBox()
      expect(typingBox).not.toBeNull()
      expect(railBox).not.toBeNull()
      expect(railBox!.x).toBeGreaterThanOrEqual(typingBox!.x + typingBox!.width - 4)
      await expect(page.getByTestId("rabbithole-deck")).toBeVisible()
      await expect(page.getByTestId("easter-eggs-deck")).toBeVisible()
    })

    await test.step("typing with Space flows smoothly across formatted blocks", async () => {
      const chars = await page.locator("#textBuffer .char-span").allTextContents()
      await page.getByTestId("hidden-input").focus()
      for (const ch of chars) {
        await page.keyboard.press(ch === "␣" ? "Space" : ch)
      }
      await expect(page.getByTestId("checkpoint-banner")).toBeVisible()
    })
  })
})
