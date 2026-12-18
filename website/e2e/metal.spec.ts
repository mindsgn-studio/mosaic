import { expect, test } from "@playwright/test";
import { trackErrors } from "./helpers";

const DREW_SOMETHING = 4_000;

test.describe("Metal page", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/components/metal");
  });

  test("draws the metallic ring with WebGL, without console errors", async ({ page }) => {
    const errors = trackErrors(page);
    await page.reload();
    const canvas = page.getByTestId("metal-canvas");
    await expect(canvas).toBeVisible();
    await page.waitForTimeout(200);
    const png = await canvas.screenshot();
    expect(png.length).toBeGreaterThan(DREW_SOMETHING);
    expect(errors).toEqual([]);
  });

  test("animates, and stops when paused", async ({ page }) => {
    const canvas = page.getByTestId("metal-canvas");
    await expect(canvas).toBeVisible();
    const a = await canvas.screenshot();
    await page.waitForTimeout(700);
    const b = await canvas.screenshot();
    expect(a.equals(b)).toBe(false);

    await page.getByTestId("control-paused").check();
    await page.waitForTimeout(300);
    const c = await canvas.screenshot();
    await page.waitForTimeout(700);
    const d = await canvas.screenshot();
    expect(c.equals(d)).toBe(true);
    await expect(page.getByTestId("snippet")).toContainText("p.Paused = true");
  });

  test("changing a colour changes the picture and the Go", async ({ page }) => {
    await page.getByTestId("control-paused").check();
    await page.waitForTimeout(300);
    const canvas = page.getByTestId("metal-canvas");
    const before = await canvas.screenshot();
    await page.getByTestId("swatch-color0-silver").click();
    await page.waitForTimeout(300);
    const after = await canvas.screenshot();
    expect(before.equals(after)).toBe(false);
    await expect(page.getByTestId("snippet")).toContainText('p.Color0 = "#c2cad2"');
  });

  test("a slider sets its prop in the Go", async ({ page }) => {
    await page.getByTestId("control-bands").fill("5");
    await expect(page.getByTestId("snippet")).toContainText("p.Bands = 5");
  });

  test("lists every prop in the table", async ({ page }) => {
    await expect(page.getByTestId("props-table").locator("tbody tr")).toHaveCount(23);
    await expect(page.getByTestId("props-table")).toContainText("BorderWidth");
  });
});
