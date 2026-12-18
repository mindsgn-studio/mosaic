import { expect, test } from "@playwright/test";
import { trackErrors } from "./helpers";

test.describe("Curved Marquee page", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/components/curved-marquee");
  });

  test("draws and scrolls the marquee without console errors", async ({ page }) => {
    const errors = trackErrors(page);
    await page.reload();
    const canvas = page.getByTestId("curved-marquee-canvas");
    await expect(canvas).toBeVisible();
    await page.waitForTimeout(200);
    const a = await canvas.screenshot();
    await page.waitForTimeout(500);
    const b = await canvas.screenshot();
    expect(a.equals(b)).toBe(false);
    expect(errors).toEqual([]);
  });

  test("stops when paused", async ({ page }) => {
    const canvas = page.getByTestId("curved-marquee-canvas");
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
    const canvas = page.getByTestId("curved-marquee-canvas");
    await expect(canvas).toBeVisible();
    await page.getByTestId("control-paused").check();
    await page.waitForTimeout(200);
    const before = await canvas.screenshot();
    await page.getByTestId("swatch-textColor-sky").click();
    await page.waitForTimeout(200);
    const after = await canvas.screenshot();
    expect(before.equals(after)).toBe(false);
    await expect(page.getByTestId("snippet")).toContainText('p.TextColor = "#2e8bff"');
  });

  test("changing the direction sets it in the Go", async ({ page }) => {
    await page.getByTestId("control-direction").selectOption("right");
    await expect(page.getByTestId("snippet")).toContainText('p.Direction = "right"');
  });

  test("a slider sets its prop in the Go", async ({ page }) => {
    await page.getByTestId("control-curve").fill("300");
    await expect(page.getByTestId("snippet")).toContainText("p.Curve = 300");
  });

  test("lists every prop in the table", async ({ page }) => {
    await expect(page.getByTestId("props-table").locator("tbody tr")).toHaveCount(8);
    await expect(page.getByTestId("props-table")).toContainText("TextColor");
  });
});
