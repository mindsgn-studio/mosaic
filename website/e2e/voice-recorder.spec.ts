import { expect, test } from "@playwright/test";
import { trackErrors } from "./helpers";

test.describe("Voice Recorder page", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/components/voice-recorder");
  });

  test("draws the recorder and swells under the pointer without console errors", async ({ page }) => {
    const errors = trackErrors(page);
    await page.reload();
    const canvas = page.getByTestId("voice-recorder-canvas");
    await expect(canvas).toBeVisible();
    await page.waitForTimeout(200);
    const rest = await canvas.screenshot();

    const box = await canvas.boundingBox();
    expect(box).not.toBeNull();
    if (!box) return;
    const h = Number(await canvas.evaluate((c) => getComputedStyle(c).height.replace("px", ""))) - 80;
    await page.mouse.move(box.x + box.width - h / 2, box.y + box.height - h / 2);
    await page.mouse.down();
    await page.waitForTimeout(450);
    const held = await canvas.screenshot();
    expect(held.equals(rest)).toBe(false);

    await page.mouse.up();
    await page.waitForTimeout(3500);
    expect(errors).toEqual([]);
  });

  test("changing the height resizes the canvas and the Go", async ({ page }) => {
    const canvas = page.getByTestId("voice-recorder-canvas");
    const before = (await canvas.boundingBox())?.height ?? 0;
    await page.getByTestId("control-height").fill("100");
    await page.waitForTimeout(200);
    const after = (await canvas.boundingBox())?.height ?? 0;
    expect(after).toBeGreaterThan(before);
    await expect(page.getByTestId("snippet")).toContainText("p.Height = 100");
  });

  test("lists every prop in the table", async ({ page }) => {
    await expect(page.getByTestId("props-table").locator("tbody tr")).toHaveCount(10);
    await expect(page.getByTestId("props-table")).toContainText("MinDuration");
  });
});
