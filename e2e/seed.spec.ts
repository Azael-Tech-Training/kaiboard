import { expect, test } from "@playwright/test"

test.describe("Seed", () => {
  test("seed baseline state", async ({ page }) => {
    await page.request.post("/api/test/reset", { data: { mode: "empty" } })
    await page.goto("/")
    await expect(page.getByTestId("bookmark-url")).toBeVisible()
  })
})
