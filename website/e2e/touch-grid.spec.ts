import { expect, test } from "@playwright/test";
import { trackErrors } from "./helpers";

test.describe("Touch Grid page", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/components/touch-grid");
  });

  test("draws dots and swells under the pointer without console errors", async ({ page }) => {
    const errors = trackErrors(page);
    await page.reload();
    const canvas = page.getByTestId("touch-grid-canvas");
    await expect(canvas).toBeVisible();
    await page.waitForTimeout(200);
    const rest = await canvas.screenshot();

    const box = await canvas.boundingBox();
    expect(box).not.toBeNull();
    if (!box) return;
    await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
    await page.mouse.down();
    await page.waitForTimeout(150);
    const held = await canvas.screenshot();
    expect(held.equals(rest)).toBe(false);

    await page.mouse.up();
    await page.waitForTimeout(2200);
    const settled = await canvas.screenshot();
    expect(settled.equals(rest)).toBe(true);
    expect(errors).toEqual([]);
  });

  test("changing spacing redraws the grid and the Go", async ({ page }) => {
    const canvas = page.getByTestId("touch-grid-canvas");
    await expect(canvas).toBeVisible();
    await page.waitForTimeout(200);
    const before = await canvas.screenshot();
    await page.getByTestId("control-spacing").fill("48");
    await page.waitForTimeout(200);
    const after = await canvas.screenshot();
    expect(before.equals(after)).toBe(false);
    await expect(page.getByTestId("snippet")).toContainText("p.Spacing = 48");
  });

  test("lists every prop in the table", async ({ page }) => {
    await expect(page.getByTestId("props-table").locator("tbody tr")).toHaveCount(12);
    await expect(page.getByTestId("props-table")).toContainText("HighlightColor");
  });
});
