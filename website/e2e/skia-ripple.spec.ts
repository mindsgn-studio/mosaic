import { expect, test } from "@playwright/test";
import { trackErrors } from "./helpers";

const DREW_SOMETHING = 4_000;

test.describe("Skia Ripple page", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/components/skia-ripple");
  });

  test("draws the card with WebGL, without console errors", async ({ page }) => {
    const errors = trackErrors(page);
    await page.reload();
    const canvas = page.getByTestId("skia-ripple-canvas");
    await expect(canvas).toBeVisible();
    await page.waitForTimeout(200);
    const png = await canvas.screenshot();
    expect(png.length).toBeGreaterThan(DREW_SOMETHING);
    expect(errors).toEqual([]);
  });

  test("a click sends a ripple, and pausing freezes it", async ({ page }) => {
    const canvas = page.getByTestId("skia-ripple-canvas");
    await expect(canvas).toBeVisible();
    await page.waitForTimeout(200);
    const rest = await canvas.screenshot();
    await canvas.click({ position: { x: 110, y: 130 } });
    await page.waitForTimeout(150);
    const a = await canvas.screenshot();
    await page.waitForTimeout(250);
    const b = await canvas.screenshot();
    expect(a.equals(b)).toBe(false);
    expect(rest.equals(a)).toBe(false);

    await page.getByTestId("control-paused").check();
    await page.waitForTimeout(100);
    const c = await canvas.screenshot();
    await page.waitForTimeout(400);
    const d = await canvas.screenshot();
    expect(c.equals(d)).toBe(true);
    await expect(page.getByTestId("snippet")).toContainText("p.Paused = true");
  });

  test("a slider sets its prop in the Go", async ({ page }) => {
    await page.getByTestId("control-amplitude").fill("20");
    await expect(page.getByTestId("snippet")).toContainText("p.Amplitude = 20");
  });

  test("lists every prop in the table", async ({ page }) => {
    await expect(page.getByTestId("props-table").locator("tbody tr")).toHaveCount(9);
    await expect(page.getByTestId("props-table")).toContainText("Decay");
  });
});
