import { expect, test } from "@playwright/test";
import { trackErrors } from "./helpers";

test.describe("Dia Text page", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/components/dia-text");
  });

  test("draws and sweeps the text without console errors", async ({ page }) => {
    const errors = trackErrors(page);
    await page.reload();
    const canvas = page.getByTestId("dia-text-canvas");
    await expect(canvas).toBeVisible();
    await page.waitForTimeout(200);
    const a = await canvas.screenshot();
    await page.waitForTimeout(500);
    const b = await canvas.screenshot();
    expect(a.equals(b)).toBe(false);
    expect(errors).toEqual([]);
  });

  test("stops when paused", async ({ page }) => {
    const canvas = page.getByTestId("dia-text-canvas");
    await expect(canvas).toBeVisible();
    await page.getByTestId("control-paused").check();
    await page.waitForTimeout(200);
    const a = await canvas.screenshot();
    await page.waitForTimeout(500);
    const b = await canvas.screenshot();
    expect(a.equals(b)).toBe(true);
    await expect(page.getByTestId("snippet")).toContainText("p.Paused = true");
  });

  test("changing the base colour changes the picture and the Go", async ({ page }) => {
    const canvas = page.getByTestId("dia-text-canvas");
    await expect(canvas).toBeVisible();
    // Auto play off shows the resting colour, so a base colour change is visible.
    await page.getByTestId("control-autoPlay").uncheck();
    await page.waitForTimeout(200);
    const before = await canvas.screenshot();
    await page.getByTestId("swatch-baseColor-sky").click();
    await page.waitForTimeout(200);
    const after = await canvas.screenshot();
    expect(before.equals(after)).toBe(false);
    await expect(page.getByTestId("snippet")).toContainText('p.BaseColor = "#2e8bff"');
  });

  test("changing the text and loop sets them in the Go", async ({ page }) => {
    await page.getByTestId("control-text").fill("hello");
    await expect(page.getByTestId("snippet")).toContainText('p.Text = "hello"');
    await page.getByTestId("control-loop").check();
    await expect(page.getByTestId("snippet")).toContainText("p.Loop = true");
  });

  test("a slider sets its prop in the Go", async ({ page }) => {
    await page.getByTestId("control-duration").fill("3000");
    await expect(page.getByTestId("snippet")).toContainText("p.Duration = 3000");
  });

  test("lists every prop in the table", async ({ page }) => {
    await expect(page.getByTestId("props-table").locator("tbody tr")).toHaveCount(18);
    await expect(page.getByTestId("props-table")).toContainText("BandRatio");
  });
});
