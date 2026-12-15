import { expect, test } from "@playwright/test";
import { trackErrors } from "./helpers";

test.describe("Activity Heatmap page", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/components/activity-heatmap");
  });

  test("shows the heatmap and its summary, without console errors", async ({ page }) => {
    const errors = trackErrors(page);
    await page.reload();
    const preview = page.getByTestId("preview");
    await expect(preview).toBeVisible();
    await expect(preview).toContainText("Current streak");
    await expect(preview).toContainText("Active");
    await expect(preview).toContainText("Less");
    expect(errors).toEqual([]);
  });

  test("changing the weeks changes the picture and the Go", async ({ page }) => {
    const preview = page.getByTestId("preview");
    const before = await preview.screenshot();
    await page.getByTestId("control-weeks").fill("30");
    const after = await preview.screenshot();
    expect(before.equals(after)).toBe(false);
    await expect(page.getByTestId("snippet")).toContainText("p.Weeks = 30");
  });

  test("changing the accent changes the picture and the Go", async ({ page }) => {
    const preview = page.getByTestId("preview");
    const before = await preview.screenshot();
    await page.getByTestId("swatch-accent-green").click();
    const after = await preview.screenshot();
    expect(before.equals(after)).toBe(false);
    await expect(page.getByTestId("snippet")).toContainText('p.Accent = "#10b981"');
  });

  test("a switch sets its prop in the Go", async ({ page }) => {
    await page.getByTestId("control-showsSummary").uncheck();
    await expect(page.getByTestId("snippet")).toContainText("p.ShowsSummary = false");
    await page.getByTestId("control-showsLegend").uncheck();
    await expect(page.getByTestId("snippet")).toContainText("p.ShowsLegend = false");
  });

  test("reset puts every control back", async ({ page }) => {
    const snippet = page.getByTestId("snippet");
    const initial = await snippet.innerText();
    await page.getByTestId("swatch-accent-amber").click();
    await page.getByTestId("control-weeks").fill("30");
    await page.getByTestId("control-showsSummary").uncheck();
    await expect(snippet).not.toHaveText(initial);
    await page.getByTestId("reset").click();
    await expect(snippet).toHaveText(initial);
  });

  test("lists every prop in the table", async ({ page }) => {
    await expect(page.getByTestId("props-table").locator("tbody tr")).toHaveCount(10);
    await expect(page.getByTestId("props-table")).toContainText("ShowsSummary");
  });

  test("the WebAssembly tab says so when the MyGo build is missing", async ({ page }) => {
    // A single-page-app host answers a missing file with index.html and status 200: that is not a build.
    await page.route("**/demo/activity-heatmap/app.wasm", (r) => r.fulfill({ status: 200, contentType: "text/html", body: "<!doctype html>" }));
    await page.getByRole("tab", { name: "MyGo (WebAssembly)" }).click();
    await expect(page.getByTestId("wasm-missing")).toContainText("sh scripts/build-demo.sh activity-heatmap");
    await expect(page.getByTestId("controls")).toBeHidden();
  });
});
