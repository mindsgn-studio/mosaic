import { expect, test } from "@playwright/test";
import { trackErrors } from "./helpers";

test.describe("Circular Text page", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/components/circular-text");
  });

  test("draws and rotates the ring without console errors", async ({ page }) => {
    const errors = trackErrors(page);
    await page.reload();
    const canvas = page.getByTestId("circular-text-canvas");
    await expect(canvas).toBeVisible();
    await page.waitForTimeout(200);
    const a = await canvas.screenshot();
    await page.waitForTimeout(500);
    const b = await canvas.screenshot();
    expect(a.equals(b)).toBe(false);
    expect(errors).toEqual([]);
  });

  test("stops when paused", async ({ page }) => {
    const canvas = page.getByTestId("circular-text-canvas");
    await expect(canvas).toBeVisible();
    await page.getByTestId("control-paused").check();
    await page.waitForTimeout(200);
    const a = await canvas.screenshot();
    await page.waitForTimeout(500);
    const b = await canvas.screenshot();
    expect(a.equals(b)).toBe(true);
    await expect(page.getByTestId("snippet")).toContainText("p.Paused = true");
  });

  test("changing the colour changes the picture and the Go", async ({ page }) => {
    const canvas = page.getByTestId("circular-text-canvas");
    await expect(canvas).toBeVisible();
    await page.getByTestId("control-paused").check();
    await page.waitForTimeout(200);
    const before = await canvas.screenshot();
    await page.getByTestId("swatch-color-sky").click();
    await page.waitForTimeout(200);
    const after = await canvas.screenshot();
    expect(before.equals(after)).toBe(false);
    await expect(page.getByTestId("snippet")).toContainText('p.Color = "#2e8bff"');
  });

  test("choosing a press effect sets it in the Go", async ({ page }) => {
    await page.getByTestId("control-pressEffect").selectOption("goBonkers");
    await expect(page.getByTestId("snippet")).toContainText('p.PressEffect = "goBonkers"');
  });

  test("pressing the ring does not error", async ({ page }) => {
    const errors = trackErrors(page);
    await page.reload();
    const canvas = page.getByTestId("circular-text-canvas");
    await expect(canvas).toBeVisible();
    const box = await canvas.boundingBox();
    expect(box).not.toBeNull();
    if (!box) return;
    await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
    await page.mouse.down();
    await page.waitForTimeout(300);
    await page.mouse.up();
    expect(errors).toEqual([]);
  });

  test("lists every prop in the table", async ({ page }) => {
    await expect(page.getByTestId("props-table").locator("tbody tr")).toHaveCount(8);
    await expect(page.getByTestId("props-table")).toContainText("PressEffect");
  });
});
