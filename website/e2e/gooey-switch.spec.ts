import { expect, test } from "@playwright/test";
import { trackErrors } from "./helpers";

test.describe("Gooey Switch page", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/components/gooey-switch");
  });

  test("draws and toggles without console errors", async ({ page }) => {
    const errors = trackErrors(page);
    await page.reload();
    const sw = page.getByTestId("gooey-switch-preview");
    await expect(sw).toBeVisible();
    await expect(sw).toHaveAttribute("data-active", "false");
    await sw.click();
    await expect(sw).toHaveAttribute("data-active", "true");
    await sw.click();
    await expect(sw).toHaveAttribute("data-active", "false");
    expect(errors).toEqual([]);
  });

  test("dragging the blob turns the switch on", async ({ page }) => {
    const sw = page.getByTestId("gooey-switch-preview");
    const box = await sw.boundingBox();
    if (!box) throw new Error("switch has no box");
    await page.mouse.move(box.x + box.width * 0.28, box.y + box.height / 2);
    await page.mouse.down();
    await page.mouse.move(box.x + box.width * 0.72, box.y + box.height / 2, { steps: 6 });
    await page.mouse.up();
    await expect(sw).toHaveAttribute("data-active", "true");
  });

  test("disabled ignores clicks", async ({ page }) => {
    await page.getByTestId("control-isDisabled").check();
    const sw = page.getByTestId("gooey-switch-preview");
    await sw.click({ force: true });
    await expect(sw).toHaveAttribute("data-active", "false");
  });

  test("changing colours and sliders sets them in the Go", async ({ page }) => {
    await page.getByTestId("swatch-activeColor-sky").click();
    await expect(page.getByTestId("snippet")).toContainText('p.ActiveColor = "#38BDF8"');
    await page.getByTestId("swatch-trackColor-plum").click();
    await expect(page.getByTestId("snippet")).toContainText('p.TrackColor = "#3B1D4A"');
    await page.getByTestId("control-toggleThreshold").fill("0.7");
    await expect(page.getByTestId("snippet")).toContainText("p.ToggleThreshold = 0.7");
    await page.getByTestId("control-stretchX").fill("1.3");
    await expect(page.getByTestId("snippet")).toContainText("p.StretchX = 1.3");
  });

  test("switches set their props in the Go", async ({ page }) => {
    await page.getByTestId("control-active").check();
    await expect(page.getByTestId("snippet")).toContainText("p.Active = true");
    await page.getByTestId("control-showIcons").uncheck();
    await expect(page.getByTestId("snippet")).toContainText("p.ShowIcons = false");
    await page.getByTestId("control-paused").check();
    await expect(page.getByTestId("snippet")).toContainText("p.Paused = true");
  });

  test("lists every prop in the table", async ({ page }) => {
    await expect(page.getByTestId("props-table").locator("tbody tr")).toHaveCount(18);
    await expect(page.getByTestId("props-table")).toContainText("SideBlobScale");
  });
});
