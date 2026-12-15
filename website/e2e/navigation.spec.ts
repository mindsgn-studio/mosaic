import { expect, test } from "@playwright/test";
import { trackErrors } from "./helpers";

test.describe("navigation", () => {
  test("the introduction loads clean and lists the components", async ({ page }) => {
    const errors = trackErrors(page);
    await page.goto("/");
    await expect(page).toHaveTitle(/mosaic/);
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("mosaic");
    await expect(page.getByTestId("gallery").getByRole("link")).not.toHaveCount(0);
    expect(errors).toEqual([]);
  });

  test("links navigate in the page, without a reload", async ({ page }) => {
    await page.goto("/");
    await page.evaluate(() => ((window as unknown as { marker: number }).marker = 1));
    await page.getByRole("navigation", { name: "Documentation" }).getByRole("link", { name: "Installation" }).click();
    await expect(page).toHaveURL(/\/installation$/);
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Installation");
    const marker = await page.evaluate(() => (window as unknown as { marker?: number }).marker);
    expect(marker).toBe(1);
  });

  test("the sidebar marks the current page", async ({ page }) => {
    await page.goto("/installation");
    const nav = page.getByRole("navigation", { name: "Documentation" });
    await expect(nav.getByRole("link", { name: "Installation" })).toHaveAttribute("aria-current", "page");
    await expect(nav.getByRole("link", { name: "Introduction" })).not.toHaveAttribute("aria-current", "page");
  });

  test("the skills page explains installing and using a skill", async ({ page }) => {
    const errors = trackErrors(page);
    await page.goto("/skills");
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Skills");
    const nav = page.getByRole("navigation", { name: "Documentation" });
    await expect(nav.getByRole("link", { name: "Skills" })).toHaveAttribute("aria-current", "page");
    await expect(page.getByRole("heading", { name: "Install" })).toBeVisible();
    await expect(page.getByRole("heading", { name: "Use" })).toBeVisible();
    expect(errors).toEqual([]);
  });

  test("a deep link loads directly (the host falls back to index.html)", async ({ page }) => {
    await page.goto("/components/nebula-orb");
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Nebula Orb");
  });

  test("the back button returns to the previous page", async ({ page }) => {
    await page.goto("/");
    await page.getByRole("navigation", { name: "Documentation" }).getByRole("link", { name: "Installation" }).click();
    await expect(page).toHaveURL(/\/installation$/);
    await page.goBack();
    await expect(page).toHaveURL(/\/$/);
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("mosaic");
  });

  test("an unknown route shows the not-found page, with a way home", async ({ page }) => {
    await page.goto("/components/does-not-exist");
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Page not found");
    await page.getByRole("link", { name: "Back to the introduction" }).click();
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("mosaic");
  });

  test("code blocks copy to the clipboard", async ({ page }) => {
    await page.context().grantPermissions(["clipboard-read", "clipboard-write"]);
    await page.goto("/installation");
    const block = page.locator("pre").first();
    await block.hover();
    await block.getByRole("button", { name: "Copy code" }).click();
    await expect(block.getByRole("button", { name: "Copy code" })).toHaveText("Copied");
    const copied = await page.evaluate(() => navigator.clipboard.readText());
    expect(copied).toContain("mygo");
  });
});
