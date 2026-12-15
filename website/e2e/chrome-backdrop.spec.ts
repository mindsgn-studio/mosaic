import { expect, test } from "@playwright/test";
import { trackErrors } from "./helpers";

// A blank canvas compresses to about a kilobyte; a full backdrop to many.
// This is the cheapest proof that the shader compiled and drew something.
const DREW_SOMETHING = 8_000;

test.describe("Chrome Backdrop page", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/components/chrome-backdrop");
  });

  test("draws the backdrop with WebGL, without console errors", async ({ page }) => {
    const errors = trackErrors(page);
    await page.reload();
    const canvas = page.getByTestId("chrome-backdrop-canvas");
    await expect(canvas).toBeVisible();
    const png = await canvas.screenshot();
    expect(png.length).toBeGreaterThan(DREW_SOMETHING);
    expect(errors).toEqual([]);
  });

  test("animates, and stops when paused", async ({ page }) => {
    const canvas = page.getByTestId("chrome-backdrop-canvas");
    const a = await canvas.screenshot();
    await page.waitForTimeout(700);
    const b = await canvas.screenshot();
    expect(a.equals(b)).toBe(false);

    await page.getByTestId("control-paused").check();
    await page.waitForTimeout(300);
    const c = await canvas.screenshot();
    await page.waitForTimeout(700);
    const d = await canvas.screenshot();
    expect(c.equals(d)).toBe(true);
    await expect(page.getByTestId("snippet")).toContainText("p.Paused = true");
  });

  test("changing a colour changes the picture and the Go", async ({ page }) => {
    await page.getByTestId("control-paused").check();
    await page.waitForTimeout(300);
    const canvas = page.getByTestId("chrome-backdrop-canvas");
    const before = await canvas.screenshot();
    await page.getByTestId("swatch-accentColor-violet").click();
    await page.waitForTimeout(300);
    const after = await canvas.screenshot();
    expect(before.equals(after)).toBe(false);
    await expect(page.getByTestId("snippet")).toContainText('p.AccentColor = "#5b2a86"');
  });

  test("a slider sets its prop in the Go", async ({ page }) => {
    await page.getByTestId("control-variant").fill("3");
    await expect(page.getByTestId("snippet")).toContainText("p.Variant = 3");
    await page.getByTestId("control-intensity").fill("1.5");
    await expect(page.getByTestId("snippet")).toContainText("p.Intensity = 1.5");
    await page.getByTestId("control-speed").fill("2.5");
    await expect(page.getByTestId("snippet")).toContainText("p.Speed = 2.5");
  });

  test("reset puts every control back", async ({ page }) => {
    const snippet = page.getByTestId("snippet");
    const initial = await snippet.innerText();
    await page.getByTestId("swatch-baseColor-ember").click();
    await page.getByTestId("control-speed").fill("2.5");
    await page.getByTestId("control-paused").check();
    await expect(snippet).not.toHaveText(initial);
    await page.getByTestId("reset").click();
    await expect(snippet).toHaveText(initial);
  });

  test("lists every prop in the table", async ({ page }) => {
    await expect(page.getByTestId("props-table").locator("tbody tr")).toHaveCount(11);
    await expect(page.getByTestId("props-table")).toContainText("BaseOpacity");
  });

  test("a visitor who prefers reduced motion gets a still backdrop", async ({ browser }) => {
    const context = await browser.newContext({ reducedMotion: "reduce", baseURL: "http://localhost:4173" });
    const page = await context.newPage();
    await page.goto("/components/chrome-backdrop");
    const canvas = page.getByTestId("chrome-backdrop-canvas");
    await expect(canvas).toBeVisible();
    const a = await canvas.screenshot();
    await page.waitForTimeout(700);
    const b = await canvas.screenshot();
    expect(a.equals(b)).toBe(true);
    await context.close();
  });

  test("the WebAssembly tab says so when the MyGo build is missing", async ({ page }) => {
    // A single-page-app host answers a missing file with index.html and status 200: that is not a build.
    await page.route("**/demo/chrome-backdrop/app.wasm", (r) => r.fulfill({ status: 200, contentType: "text/html", body: "<!doctype html>" }));
    await page.getByRole("tab", { name: "MyGo (WebAssembly)" }).click();
    await expect(page.getByTestId("wasm-missing")).toContainText("sh scripts/build-demo.sh chrome-backdrop");
    await expect(page.getByTestId("controls")).toBeHidden();
  });
});
