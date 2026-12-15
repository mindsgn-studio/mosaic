import { expect, test } from "@playwright/test";
import { trackErrors } from "./helpers";

test.describe("Range Lens page", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/components/range-lens");
  });

  test("draws the lens and moves it by dragging, without console errors", async ({ page }) => {
    const errors = trackErrors(page);
    await page.reload();
    const canvas = page.getByTestId("range-lens-canvas");
    await expect(canvas).toBeVisible();
    await page.waitForTimeout(200);
    const rest = await canvas.screenshot();

    const box = await canvas.boundingBox();
    expect(box).not.toBeNull();
    if (!box) return;
    // The strip sits below the readout and the detail chart.
    const numeral = 32;
    const readout = 18 + numeral * 1.25 + 18;
    const detail = 140 + 26;
    const stripY = box.y + readout + 16 + detail + 16 + 26;
    await page.mouse.move(box.x + box.width * 0.86, stripY);
    await page.mouse.down();
    await page.mouse.move(box.x + box.width * 0.72, stripY, { steps: 6 });
    await page.mouse.up();
    await page.waitForTimeout(200);
    const dragged = await canvas.screenshot();
    expect(dragged.equals(rest)).toBe(false);
    expect(errors).toEqual([]);
  });

  test("double-tapping the strip shows everything", async ({ page }) => {
    const canvas = page.getByTestId("range-lens-canvas");
    await expect(canvas).toBeVisible();
    await page.waitForTimeout(200);
    const before = await canvas.screenshot();
    const box = await canvas.boundingBox();
    expect(box).not.toBeNull();
    if (!box) return;
    const stripY = box.y + (18 + 32 * 1.25 + 18) + 16 + (140 + 26) + 16 + 26;
    await page.mouse.dblclick(box.x + box.width * 0.5, stripY);
    await page.waitForTimeout(200);
    const after = await canvas.screenshot();
    expect(after.equals(before)).toBe(false);
  });

  test("changing the chart height resizes the canvas and the Go", async ({ page }) => {
    const canvas = page.getByTestId("range-lens-canvas");
    const before = (await canvas.boundingBox())?.height ?? 0;
    await page.getByTestId("control-chartHeight").fill("260");
    await page.waitForTimeout(200);
    const after = (await canvas.boundingBox())?.height ?? 0;
    expect(after).toBeGreaterThan(before);
    await expect(page.getByTestId("snippet")).toContainText("p.ChartHeight = 260");
  });

  test("lists every prop in the table", async ({ page }) => {
    await expect(page.getByTestId("props-table").locator("tbody tr")).toHaveCount(12);
    await expect(page.getByTestId("props-table")).toContainText("MinimumSpan");
  });
});
