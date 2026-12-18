import { expect, test } from "@playwright/test";
import { trackErrors } from "./helpers";

test.describe("Elastic Slider page", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/components/elastic-slider");
  });

  test("draws without console errors", async ({ page }) => {
    const errors = trackErrors(page);
    await page.reload();
    await expect(page.getByTestId("elastic-slider-preview")).toBeVisible();
    await expect(page.getByTestId("elastic-slider-value")).toHaveText("40");
    expect(errors).toEqual([]);
  });

  test("dragging the track changes the value", async ({ page }) => {
    const track = page.getByTestId("elastic-slider-track");
    const box = await track.boundingBox();
    if (!box) throw new Error("track has no box");
    await page.mouse.move(box.x + box.width * 0.2, box.y + box.height / 2);
    await page.mouse.down();
    await page.mouse.move(box.x + box.width * 0.8, box.y + box.height / 2, { steps: 5 });
    await page.mouse.up();
    const value = Number(await page.getByTestId("elastic-slider-preview").getAttribute("data-value"));
    expect(value).toBeGreaterThan(60);
    await expect(page.getByTestId("elastic-slider-value")).toHaveText(String(value));
  });

  test("pulling past the right end stretches the track", async ({ page }) => {
    const track = page.getByTestId("elastic-slider-track");
    const box = await track.boundingBox();
    if (!box) throw new Error("track has no box");
    const before = await track.screenshot();
    await page.mouse.move(box.x + box.width * 0.5, box.y + box.height / 2);
    await page.mouse.down();
    await page.mouse.move(box.x + box.width + 40, box.y + box.height / 2, { steps: 5 });
    await page.waitForTimeout(150);
    const after = await track.screenshot();
    expect(before.equals(after)).toBe(false);
    await page.mouse.up();
  });

  test("changing colours and a slider sets them in the Go", async ({ page }) => {
    await page.getByTestId("swatch-trackColor-slate").click();
    await expect(page.getByTestId("snippet")).toContainText('p.TrackColor = "#64748B"');
    await page.getByTestId("swatch-fillColor-rose").click();
    await expect(page.getByTestId("snippet")).toContainText('p.FillColor = "#F43F5E"');
    await page.getByTestId("control-value").fill("75");
    await expect(page.getByTestId("snippet")).toContainText("p.Value = 75");
  });

  test("stepped and paused set their props in the Go", async ({ page }) => {
    await page.getByTestId("control-isStepped").check();
    await expect(page.getByTestId("snippet")).toContainText("p.IsStepped = true");
    await page.getByTestId("control-paused").check();
    await expect(page.getByTestId("snippet")).toContainText("p.Paused = true");
  });

  test("lists every prop in the table", async ({ page }) => {
    await expect(page.getByTestId("props-table").locator("tbody tr")).toHaveCount(11);
    await expect(page.getByTestId("props-table")).toContainText("IsStepped");
  });
});
