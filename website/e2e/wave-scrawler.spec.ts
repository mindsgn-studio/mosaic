import { expect, test } from "@playwright/test";
import { trackErrors } from "./helpers";

const DREW_SOMETHING = 4_000;

test.describe("Wave Scrawler page", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/components/wave-scrawler");
  });

  test("draws the first scene with WebGL, without console errors", async ({ page }) => {
    const errors = trackErrors(page);
    await page.reload();
    const canvas = page.getByTestId("wave-scrawler-canvas");
    await expect(canvas).toBeVisible();
    await page.waitForTimeout(200);
    const png = await canvas.screenshot();
    expect(png.length).toBeGreaterThan(DREW_SOMETHING);
    expect(errors).toEqual([]);
  });

  test("changing the index runs the sweep, and pausing freezes it", async ({ page }) => {
    const canvas = page.getByTestId("wave-scrawler-canvas");
    await expect(canvas).toBeVisible();
    await page.getByTestId("control-duration").fill("4000");
    await page.getByTestId("control-index").fill("2");
    await page.waitForTimeout(200);
    const a = await canvas.screenshot();
    await page.waitForTimeout(400);
    const b = await canvas.screenshot();
    expect(a.equals(b)).toBe(false);

    await page.getByTestId("control-paused").check();
    await page.waitForTimeout(150);
    const c = await canvas.screenshot();
    await page.waitForTimeout(400);
    const d = await canvas.screenshot();
    expect(c.equals(d)).toBe(true);
    await expect(page.getByTestId("snippet")).toContainText("p.Paused = true");
  });

  test("changing the index changes the picture and the Go", async ({ page }) => {
    const canvas = page.getByTestId("wave-scrawler-canvas");
    const before = await canvas.screenshot();
    await page.getByTestId("control-index").fill("1");
    await page.waitForTimeout(1300);
    const after = await canvas.screenshot();
    expect(before.equals(after)).toBe(false);
    await expect(page.getByTestId("snippet")).toContainText("p.Index = 1");
  });

  test("a slider sets its prop in the Go", async ({ page }) => {
    await page.getByTestId("control-waves").fill("40");
    await expect(page.getByTestId("snippet")).toContainText("p.Waves = 40");
  });

  test("lists every prop in the table", async ({ page }) => {
    await expect(page.getByTestId("props-table").locator("tbody tr")).toHaveCount(9);
    await expect(page.getByTestId("props-table")).toContainText("ColorSeparation");
  });
});
