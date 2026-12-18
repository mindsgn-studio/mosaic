import { expect, test } from "@playwright/test";
import { trackErrors } from "./helpers";

test.describe("Flexi Button page", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/components/flexi-button");
  });

  test("draws and expands without console errors", async ({ page }) => {
    const errors = trackErrors(page);
    await page.reload();
    const button = page.getByTestId("flexi-button-preview");
    await expect(button).toBeVisible();
    const before = await button.boundingBox();
    await button.click();
    await expect(button).toHaveAttribute("data-expanded", "true");
    await page.waitForTimeout(400);
    const after = await button.boundingBox();
    expect(after!.width).toBeGreaterThan(before!.width + 20);
    expect(errors).toEqual([]);
  });

  test("changing the text and colour sets them in the Go", async ({ page }) => {
    await page.getByTestId("control-text").fill("Delete");
    await expect(page.getByTestId("snippet")).toContainText('p.Text = "Delete"');
    await page.getByTestId("swatch-backgroundColor-indigo").click();
    await expect(page.getByTestId("snippet")).toContainText('p.BackgroundColor = "#4f46e5"');
  });

  test("the expanded switch and a slider set them in the Go", async ({ page }) => {
    await page.getByTestId("control-expanded").check();
    await expect(page.getByTestId("snippet")).toContainText("p.Expanded = true");
    await expect(page.getByTestId("flexi-button-preview")).toHaveAttribute("data-expanded", "true");
    await page.getByTestId("control-expandedWidth").fill("200");
    await expect(page.getByTestId("snippet")).toContainText("p.ExpandedWidth = 200");
  });

  test("lists every prop in the table", async ({ page }) => {
    await expect(page.getByTestId("props-table").locator("tbody tr")).toHaveCount(7);
    await expect(page.getByTestId("props-table")).toContainText("BackgroundColor");
  });
});
