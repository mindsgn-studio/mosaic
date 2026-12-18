import { expect, test } from "@playwright/test";
import { trackErrors } from "./helpers";

test.describe("Animated Text page", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/components/animated-text");
  });

  test("draws and animates text without console errors", async ({ page }) => {
    const errors = trackErrors(page);
    await page.reload();
    const canvas = page.getByTestId("animated-text-canvas");
    await expect(canvas).toBeVisible();
    await page.waitForTimeout(200);
    const a = await canvas.screenshot();
    await page.waitForTimeout(500);
    const b = await canvas.screenshot();
    expect(a.equals(b)).toBe(false);
    expect(errors).toEqual([]);
  });

  test("stops when paused", async ({ page }) => {
    const canvas = page.getByTestId("animated-text-canvas");
    await expect(canvas).toBeVisible();
    await page.getByTestId("control-paused").check();
    await page.waitForTimeout(200);
    const a = await canvas.screenshot();
    await page.waitForTimeout(500);
    const b = await canvas.screenshot();
    expect(a.equals(b)).toBe(true);
    await expect(page.getByTestId("snippet")).toContainText("p.Paused = true");
  });

  test("changing the text changes the picture and the Go", async ({ page }) => {
    const canvas = page.getByTestId("animated-text-canvas");
    await expect(canvas).toBeVisible();
    await page.getByTestId("control-paused").check();
    await page.waitForTimeout(200);
    const before = await canvas.screenshot();
    await page.getByTestId("control-text").fill("Hello");
    await page.waitForTimeout(300);
    const after = await canvas.screenshot();
    expect(before.equals(after)).toBe(false);
    await expect(page.getByTestId("snippet")).toContainText('p.Text = "Hello"');
  });

  test("a slider sets its prop in the Go", async ({ page }) => {
    await page.getByTestId("control-fontSize").fill("72");
    await expect(page.getByTestId("snippet")).toContainText("p.FontSize = 72");
  });

  test("lists every prop in the table", async ({ page }) => {
    await expect(page.getByTestId("props-table").locator("tbody tr")).toHaveCount(18);
    await expect(page.getByTestId("props-table")).toContainText("SpringStiffness");
  });
});
