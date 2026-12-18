import { expect, test } from "@playwright/test";
import { trackErrors } from "./helpers";

test.describe("Aura Lift page", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/components/aura-lift");
  });

  test("draws and lifts without console errors", async ({ page }) => {
    const errors = trackErrors(page);
    await page.reload();
    const host = page.getByTestId("aura-lift-preview");
    const canvas = page.getByTestId("aura-lift-canvas");
    await expect(host).toBeVisible();
    await page.waitForTimeout(150);
    const before = await canvas.screenshot();
    await host.click();
    await expect(host).toHaveAttribute("data-active", "true");
    await page.waitForTimeout(450);
    const after = await canvas.screenshot();
    expect(before.equals(after)).toBe(false);
    expect(errors).toEqual([]);
  });

  test("changing the tint and label sets them in the Go", async ({ page }) => {
    await page.getByTestId("swatch-tintColor-rose").click();
    await expect(page.getByTestId("snippet")).toContainText('p.TintColor = "#ff9fb8"');
    await page.getByTestId("control-label").fill("Lift");
    await expect(page.getByTestId("snippet")).toContainText('p.Label = "Lift"');
  });

  test("a slider sets its prop in the Go", async ({ page }) => {
    await page.getByTestId("control-duration").fill("1200");
    await expect(page.getByTestId("snippet")).toContainText("p.Duration = 1200");
  });

  test("lists every prop in the table", async ({ page }) => {
    await expect(page.getByTestId("props-table").locator("tbody tr")).toHaveCount(8);
    await expect(page.getByTestId("props-table")).toContainText("TintColor");
  });
});
