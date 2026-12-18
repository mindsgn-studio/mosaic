import { expect, test } from "@playwright/test";
import { trackErrors } from "./helpers";

test.describe("Animated Theme Toggle page", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/components/animated-theme-toggle");
  });

  test("draws and toggles without console errors", async ({ page }) => {
    const errors = trackErrors(page);
    await page.reload();
    const toggle = page.getByTestId("theme-toggle");
    await expect(toggle).toBeVisible();
    await expect(toggle).toHaveAttribute("data-dark", "false");
    await toggle.click();
    await expect(toggle).toHaveAttribute("data-dark", "true");
    expect(errors).toEqual([]);
  });

  test("changing the colour and size sets them in the Go", async ({ page }) => {
    await page.getByTestId("swatch-color-sky").click();
    await expect(page.getByTestId("snippet")).toContainText('p.Color = "#2e8bff"');
    await expect(page.getByTestId("sun").locator("circle")).toHaveAttribute("stroke", "#2e8bff");
    await page.getByTestId("control-size").fill("120");
    await expect(page.getByTestId("snippet")).toContainText("p.Size = 120");
  });

  test("the dark switch sets its prop in the Go", async ({ page }) => {
    await page.getByTestId("control-isDark").check();
    await expect(page.getByTestId("snippet")).toContainText("p.IsDark = true");
  });

  test("lists every prop in the table", async ({ page }) => {
    await expect(page.getByTestId("props-table").locator("tbody tr")).toHaveCount(7);
    await expect(page.getByTestId("props-table")).toContainText("StrokeWidth");
  });
});
