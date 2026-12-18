import { expect, test } from "@playwright/test";
import { trackErrors } from "./helpers";

test.describe("Circular Status Bar iPhone Duo page", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/components/circular-status-bar-iphone-duo");
  });

  test("draws and morphs without console errors", async ({ page }) => {
    const errors = trackErrors(page);
    await page.reload();
    const canvas = page.getByTestId("status-duo-canvas");
    await expect(canvas).toBeVisible();
    await page.waitForTimeout(200);
    const a = await canvas.screenshot();
    await page.waitForTimeout(600);
    const b = await canvas.screenshot();
    expect(a.equals(b)).toBe(false);
    expect(errors).toEqual([]);
  });

  test("stops when paused", async ({ page }) => {
    const canvas = page.getByTestId("status-duo-canvas");
    await expect(canvas).toBeVisible();
    await page.getByTestId("control-paused").check();
    await page.waitForTimeout(200);
    const a = await canvas.screenshot();
    await page.waitForTimeout(400);
    const b = await canvas.screenshot();
    expect(a.equals(b)).toBe(true);
    await expect(page.getByTestId("snippet")).toContainText("p.Paused = true");
  });

  test("changing the colour changes the picture and the Go", async ({ page }) => {
    const canvas = page.getByTestId("status-duo-canvas");
    await expect(canvas).toBeVisible();
    await page.getByTestId("control-paused").check();
    await page.waitForTimeout(150);
    const before = await canvas.screenshot();
    await page.getByTestId("swatch-color-sky").click();
    await page.waitForTimeout(150);
    const after = await canvas.screenshot();
    expect(before.equals(after)).toBe(false);
    await expect(page.getByTestId("snippet")).toContainText('p.Color = "#2e8bff"');
  });

  test("loop and reverse set their props in the Go", async ({ page }) => {
    await page.getByTestId("control-loop").uncheck();
    await expect(page.getByTestId("snippet")).toContainText("p.Loop = false");
    await page.getByTestId("control-reverse").check();
    await expect(page.getByTestId("snippet")).toContainText("p.Reverse = true");
  });

  test("a slider sets its prop in the Go", async ({ page }) => {
    await page.getByTestId("control-size").fill("360");
    await expect(page.getByTestId("snippet")).toContainText("p.Size = 360");
  });

  test("lists every prop in the table", async ({ page }) => {
    await expect(page.getByTestId("props-table").locator("tbody tr")).toHaveCount(9);
    await expect(page.getByTestId("props-table")).toContainText("AccessibilityLabel");
  });
});
