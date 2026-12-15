import { expect, test } from "@playwright/test";
import { trackErrors } from "./helpers";

// A blank canvas compresses to about a kilobyte; the gradient to tens. This is
// the cheapest proof that the shader compiled and drew something.
const DREW_SOMETHING = 8_000;

test.describe("Grainy Gradient page", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/components/grainy-gradient");
  });

  test("draws the gradient with WebGL, without console errors", async ({ page }) => {
    const errors = trackErrors(page);
    await page.reload();
    const canvas = page.getByTestId("grainy-canvas");
    await expect(canvas).toBeVisible();
    const png = await canvas.screenshot();
    expect(png.length).toBeGreaterThan(DREW_SOMETHING);
    expect(errors).toEqual([]);
  });

  test("animates, and stops when paused", async ({ page }) => {
    const canvas = page.getByTestId("grainy-canvas");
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
    const canvas = page.getByTestId("grainy-canvas");
    const before = await canvas.screenshot();
    await page.getByTestId("swatch-color0-ember").click();
    await page.waitForTimeout(300);
    const after = await canvas.screenshot();
    expect(before.equals(after)).toBe(false);
    await expect(page.getByTestId("snippet")).toContainText('p.Color0 = "#fb923c"');
  });

  test("a slider sets its prop in the Go", async ({ page }) => {
    await page.getByTestId("control-speed").fill("2.5");
    await expect(page.getByTestId("snippet")).toContainText("p.Speed = 2.5");
    await page.getByTestId("control-width").fill("320");
    await expect(page.getByTestId("snippet")).not.toContainText("p.Width");
  });

  test("turning the grain off is in the Go", async ({ page }) => {
    await expect(page.getByTestId("control-grainEnabled")).toBeChecked();
    await page.getByTestId("control-grainEnabled").uncheck();
    await expect(page.getByTestId("snippet")).toContainText("p.GrainEnabled = false");
  });

  test("the fifth colour is automatic until you pick one", async ({ page }) => {
    await expect(page.getByTestId("auto-color4")).toBeChecked();
    await expect(page.getByTestId("snippet")).not.toContainText("Color4");
    await page.getByTestId("auto-color4").uncheck();
    await expect(page.getByTestId("snippet")).toContainText('p.Color4 = "#ffffff"');
  });

  test("reset puts every control back", async ({ page }) => {
    const snippet = page.getByTestId("snippet");
    const initial = await snippet.innerText();
    await page.getByTestId("swatch-color0-ember").click();
    await page.getByTestId("control-amplitude").fill("0.3");
    await page.getByTestId("control-paused").check();
    await expect(snippet).not.toHaveText(initial);
    await page.getByTestId("reset").click();
    await expect(snippet).toHaveText(initial);
  });

  test("lists every prop in the table", async ({ page }) => {
    await expect(page.getByTestId("props-table").locator("tbody tr")).toHaveCount(14);
    await expect(page.getByTestId("props-table")).toContainText("GrainIntensity");
  });

  test("a visitor who prefers reduced motion gets a still gradient", async ({ browser }) => {
    const context = await browser.newContext({ reducedMotion: "reduce", baseURL: "http://localhost:4173" });
    const page = await context.newPage();
    await page.goto("/components/grainy-gradient");
    const canvas = page.getByTestId("grainy-canvas");
    await expect(canvas).toBeVisible();
    const a = await canvas.screenshot();
    await page.waitForTimeout(700);
    const b = await canvas.screenshot();
    expect(a.equals(b)).toBe(true);
    await context.close();
  });

  test("the WebAssembly tab says so when the MyGo build is missing", async ({ page }) => {
    // A single-page-app host answers a missing file with index.html and status 200: that is not a build.
    await page.route("**/demo/grainy-gradient/app.wasm", (r) => r.fulfill({ status: 200, contentType: "text/html", body: "<!doctype html>" }));
    await page.getByRole("tab", { name: "MyGo (WebAssembly)" }).click();
    await expect(page.getByTestId("wasm-missing")).toContainText("sh scripts/build-demo.sh grainy-gradient");
    await expect(page.getByTestId("controls")).toBeHidden();
  });
});
