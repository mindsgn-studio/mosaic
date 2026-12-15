import { expect, test } from "@playwright/test";
import { trackErrors } from "./helpers";

// A blank canvas compresses to about a kilobyte; a ring with a glow across
// it to more. This is the cheapest proof that the shader compiled and drew
// something.
const DREW_SOMETHING = 2_000;

test.describe("Chroma Ring page", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/components/chroma-ring");
  });

  test("draws the ring with WebGL, without console errors", async ({ page }) => {
    const errors = trackErrors(page);
    await page.reload();
    const canvas = page.getByTestId("chroma-ring-canvas");
    await expect(canvas).toBeVisible();
    const png = await canvas.screenshot();
    expect(png.length).toBeGreaterThan(DREW_SOMETHING);
    expect(errors).toEqual([]);
  });

  test("animates, and stops when paused", async ({ page }) => {
    const canvas = page.getByTestId("chroma-ring-canvas");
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
    const canvas = page.getByTestId("chroma-ring-canvas");
    const before = await canvas.screenshot();
    await page.getByTestId("swatch-glow-neon").click();
    await page.waitForTimeout(300);
    const after = await canvas.screenshot();
    expect(before.equals(after)).toBe(false);
    await expect(page.getByTestId("snippet")).toContainText('p.Glow = "#7cf7ff"');
  });

  test("a slider sets its prop in the Go", async ({ page }) => {
    await page.getByTestId("control-borderWidth").fill("8");
    await expect(page.getByTestId("snippet")).toContainText("p.BorderWidth = 8");
    await page.getByTestId("control-speed").fill("2.5");
    await expect(page.getByTestId("snippet")).toContainText("p.Speed = 2.5");
    await page.getByTestId("control-borderRadius").fill("12");
    await expect(page.getByTestId("snippet")).toContainText("p.BorderRadius = 12");
  });

  test("reset puts every control back", async ({ page }) => {
    const snippet = page.getByTestId("snippet");
    const initial = await snippet.innerText();
    await page.getByTestId("swatch-base-ember").click();
    await page.getByTestId("control-speed").fill("2.5");
    await page.getByTestId("control-paused").check();
    await expect(snippet).not.toHaveText(initial);
    await page.getByTestId("reset").click();
    await expect(snippet).toHaveText(initial);
  });

  test("lists every prop in the table", async ({ page }) => {
    await expect(page.getByTestId("props-table").locator("tbody tr")).toHaveCount(9);
    await expect(page.getByTestId("props-table")).toContainText("BorderRadius");
  });

  test("a visitor who prefers reduced motion gets a still ring", async ({ browser }) => {
    const context = await browser.newContext({ reducedMotion: "reduce", baseURL: "http://localhost:4173" });
    const page = await context.newPage();
    await page.goto("/components/chroma-ring");
    const canvas = page.getByTestId("chroma-ring-canvas");
    await expect(canvas).toBeVisible();
    const a = await canvas.screenshot();
    await page.waitForTimeout(700);
    const b = await canvas.screenshot();
    expect(a.equals(b)).toBe(true);
    await context.close();
  });

  test("the WebAssembly tab says so when the MyGo build is missing", async ({ page }) => {
    // A single-page-app host answers a missing file with index.html and status 200: that is not a build.
    await page.route("**/demo/chroma-ring/app.wasm", (r) => r.fulfill({ status: 200, contentType: "text/html", body: "<!doctype html>" }));
    await page.getByRole("tab", { name: "MyGo (WebAssembly)" }).click();
    await expect(page.getByTestId("wasm-missing")).toContainText("sh scripts/build-demo.sh chroma-ring");
    await expect(page.getByTestId("controls")).toBeHidden();
  });
});
