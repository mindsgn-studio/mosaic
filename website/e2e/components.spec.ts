import { expect, test } from "@playwright/test";
import { trackErrors } from "./helpers";

// Data-driven: the components come from the sidebar, which is built from the
// registry, so a newly added component is smoke-tested without editing this file.
test("every component in the sidebar has a working page", async ({ page }) => {
  const errors = trackErrors(page);
  await page.goto("/");
  const hrefs = await page
    .locator('nav[aria-label="Documentation"] a[href^="/components/"]')
    .evaluateAll((els) => els.map((e) => e.getAttribute("href") as string));
  expect(hrefs.length).toBeGreaterThan(0);

  for (const href of hrefs) {
    await page.goto(href);
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    await expect(page.getByTestId("controls")).toBeVisible();
    await expect(page.getByTestId("props-table")).toBeVisible();
    await expect(page.getByTestId("snippet")).toContainText("DefaultProps()");
    await expect(page.getByRole("tab", { name: "WebGL preview" })).toHaveAttribute("aria-selected", "true");
  }
  expect(errors, `console errors on ${hrefs.join(", ")}`).toEqual([]);
});
