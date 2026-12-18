import { expect, test } from "@playwright/test";
import { trackErrors } from "./helpers";

test.describe("Border Beam page", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/components/border-beam");
  });

  test("draws and moves the beam without console errors", async ({ page }) => {
    const errors = trackErrors(page);
    await page.reload();
    const canvas = page.getByTestId("border-beam-canvas");
    await expect(canvas).toBeVisible();
    await page.waitForTimeout(200);
    const a = await canvas.screenshot();
    await page.waitForTimeout(500);
    const b = await canvas.screenshot();
    expect(a.equals(b)).toBe(false);
    expect(errors).toEqual([]);
  });

  test("stops when paused", async ({ page }) => {
    const canvas = page.getByTestId("border-beam-canvas");
    await expect(canvas).toBeVisible();
    await page.getByTestId("control-paused").check();
    await page.waitForTimeout(200);
    const a = await canvas.screenshot();
    await page.waitForTimeout(400);
    const b = await canvas.screenshot();
    expect(a.equals(b)).toBe(true);
    await expect(page.getByTestId("snippet")).toContainText("p.Paused = true");
  });

  test("changing a palette colour changes the picture and the Go", async ({ page }) => {
    const canvas = page.getByTestId("border-beam-canvas");
    await expect(canvas).toBeVisible();
    await page.getByTestId("control-paused").check();
    await page.waitForTimeout(150);
    const before = await canvas.screenshot();
    await page.getByTestId("swatch-color0-sunset").click();
    await page.waitForTimeout(150);
    const after = await canvas.screenshot();
    expect(before.equals(after)).toBe(false);
    await expect(page.getByTestId("snippet")).toContainText('p.Color0 = "#ff7a18"');
  });

  test("a slider, the label and speed set them in the Go", async ({ page }) => {
    await page.getByTestId("control-duration").fill("3");
    await expect(page.getByTestId("snippet")).toContainText("p.Duration = 3");
    await page.getByTestId("control-label").fill("Beam");
    await expect(page.getByTestId("snippet")).toContainText('p.Label = "Beam"');
  });

  test("lists every prop in the table", async ({ page }) => {
    await expect(page.getByTestId("props-table").locator("tbody tr")).toHaveCount(18);
    await expect(page.getByTestId("props-table")).toContainText("BeamLength");
  });
});
