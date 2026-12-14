import { expect, test } from "@playwright/test";
import { trackErrors } from "./helpers";

// A blank transparent canvas compresses to about a kilobyte; the wave to
// several. This is the cheapest proof that the shader compiled and drew.
const DREW_SOMETHING = 2_000;

test.describe("Spectral Wave page", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/components/spectral-wave");
  });

  test("draws the wave with WebGL, without console errors", async ({ page }) => {
    const errors = trackErrors(page);
    await page.reload();
    const canvas = page.getByTestId("wave-canvas");
    await expect(canvas).toBeVisible();
    const png = await canvas.screenshot();
    expect(png.length).toBeGreaterThan(DREW_SOMETHING);
    expect(errors).toEqual([]);
  });

  test("animates, and stops when paused", async ({ page }) => {
    const canvas = page.getByTestId("wave-canvas");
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

  test("three custom colours change the picture and the Go", async ({ page }) => {
    await page.getByTestId("control-paused").check();
    await page.waitForTimeout(300);
    const canvas = page.getByTestId("wave-canvas");
    const before = await canvas.screenshot();
    for (const key of ["color0", "color1", "color2"]) await page.getByTestId(`swatch-${key}-sunset`).click();
    await page.waitForTimeout(300);
    const after = await canvas.screenshot();
    expect(before.equals(after)).toBe(false);
    const snippet = page.getByTestId("snippet");
    await expect(snippet).toContainText('p.Color0 = "#ff6b35"');
    await expect(snippet).toContainText('p.Color1 = "#f7c59f"');
    await expect(snippet).toContainText('p.Color2 = "#3a0ca3"');
  });

  test("a slider sets its prop in the Go", async ({ page }) => {
    await page.getByTestId("control-iterations").fill("9");
    await expect(page.getByTestId("snippet")).toContainText("p.Iterations = 9");
    await page.getByTestId("control-width").fill("300");
    await expect(page.getByTestId("snippet")).not.toContainText("p.Width");
  });

  test("reset puts every control back", async ({ page }) => {
    const snippet = page.getByTestId("snippet");
    const initial = await snippet.innerText();
    await page.getByTestId("control-borderWidth").fill("8");
    await page.getByTestId("control-brightness").fill("1.8");
    await page.getByTestId("control-paused").check();
    await expect(snippet).not.toHaveText(initial);
    await page.getByTestId("reset").click();
    await expect(snippet).toHaveText(initial);
  });

  test("lists every prop in the table", async ({ page }) => {
    await expect(page.getByTestId("props-table").locator("tbody tr")).toHaveCount(18);
    await expect(page.getByTestId("props-table")).toContainText("BorderRadius");
  });

  test("a visitor who prefers reduced motion gets a still wave", async ({ browser }) => {
    const context = await browser.newContext({ reducedMotion: "reduce", baseURL: "http://localhost:4173" });
    const page = await context.newPage();
    await page.goto("/components/spectral-wave");
    const canvas = page.getByTestId("wave-canvas");
    await expect(canvas).toBeVisible();
    const a = await canvas.screenshot();
    await page.waitForTimeout(700);
    const b = await canvas.screenshot();
    expect(a.equals(b)).toBe(true);
    await context.close();
  });

  test("the WebAssembly tab says so when the MyGo build is missing", async ({ page }) => {
    // A single-page-app host answers a missing file with index.html and status 200: that is not a build.
    await page.route("**/demo/spectral-wave/app.wasm", (r) => r.fulfill({ status: 200, contentType: "text/html", body: "<!doctype html>" }));
    await page.getByRole("tab", { name: "MyGo (WebAssembly)" }).click();
    await expect(page.getByTestId("wasm-missing")).toContainText("sh scripts/build-demo.sh spectral-wave");
    await expect(page.getByTestId("controls")).toBeHidden();
  });
});
