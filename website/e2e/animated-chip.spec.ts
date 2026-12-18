import { expect, test } from "@playwright/test";
import { trackErrors } from "./helpers";

test.describe("Animated Chip page", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/components/animated-chip");
  });

  test("draws without console errors", async ({ page }) => {
    const errors = trackErrors(page);
    await page.reload();
    await expect(page.getByTestId("animated-chip-preview")).toBeVisible();
    await expect(page.getByTestId("chip-0")).toHaveAttribute("data-selected", "true");
    expect(errors).toEqual([]);
  });

  test("clicking another chip selects it", async ({ page }) => {
    await page.getByTestId("chip-1").click();
    await expect(page.getByTestId("chip-1")).toHaveAttribute("data-selected", "true");
    await expect(page.getByTestId("chip-0")).toHaveAttribute("data-selected", "false");
  });

  test("changing the active colour changes it in the Go", async ({ page }) => {
    await page.getByTestId("swatch-activeColor-rose").click();
    await expect(page.getByTestId("snippet")).toContainText('p.ActiveColor = "#e11d48"');
    await expect(page.getByTestId("chip-0")).toHaveCSS("background-color", "rgb(225, 29, 72)");
  });

  test("changing a label and the selected index sets them in the Go", async ({ page }) => {
    await page.getByTestId("control-label0").fill("Inbox");
    await expect(page.getByTestId("snippet")).toContainText('p.Label0 = "Inbox"');
    await page.getByTestId("control-selected").fill("2");
    await expect(page.getByTestId("snippet")).toContainText("p.Selected = 2");
  });

  test("lists every prop in the table", async ({ page }) => {
    await expect(page.getByTestId("props-table").locator("tbody tr")).toHaveCount(11);
    await expect(page.getByTestId("props-table")).toContainText("ActiveColor");
  });
});
