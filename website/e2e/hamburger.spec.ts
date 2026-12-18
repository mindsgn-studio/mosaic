import { expect, test } from "@playwright/test";
import { trackErrors } from "./helpers";

test.describe("Hamburger page", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/components/hamburger");
  });

  test("draws and opens without console errors", async ({ page }) => {
    const errors = trackErrors(page);
    await page.reload();
    const burger = page.getByTestId("hamburger-preview");
    await expect(burger).toBeVisible();
    await expect(burger).toHaveAttribute("data-open", "false");
    await burger.click();
    await expect(burger).toHaveAttribute("data-open", "true");
    await expect(burger).toHaveAttribute("data-progress", "1");
    expect(errors).toEqual([]);
  });

  test("the progress slider opens the bars and sets the Go", async ({ page }) => {
    await page.getByTestId("control-progress").fill("0.5");
    await expect(page.getByTestId("hamburger-preview")).toHaveAttribute("data-progress", "0.5");
    await expect(page.getByTestId("snippet")).toContainText("p.Progress = 0.5");
    const transform = await page.getByTestId("hamburger-top").evaluate((el) => getComputedStyle(el).transform);
    expect(transform).not.toBe("none");
  });

  test("changing the colour sets it in the Go", async ({ page }) => {
    await page.getByTestId("swatch-color-butter").click();
    await expect(page.getByTestId("snippet")).toContainText('p.Color = "#FFC21A"');
    await expect(page.getByTestId("hamburger-top")).toHaveCSS("background-color", "rgb(255, 194, 26)");
  });

  test("line sliders and switches set their props in the Go", async ({ page }) => {
    await page.getByTestId("control-strokeWidth").fill("6");
    await expect(page.getByTestId("snippet")).toContainText("p.StrokeWidth = 6");
    await page.getByTestId("control-lineGap").fill("20");
    await expect(page.getByTestId("snippet")).toContainText("p.LineGap = 20");
    await page.getByTestId("control-paused").check();
    await expect(page.getByTestId("snippet")).toContainText("p.Paused = true");
  });

  test("lists every prop in the table", async ({ page }) => {
    await expect(page.getByTestId("props-table").locator("tbody tr")).toHaveCount(8);
    await expect(page.getByTestId("props-table")).toContainText("LineGap");
  });
});
