import type { Page } from "@playwright/test";

/** Collects uncaught exceptions and console errors, so a test can assert that a page ran clean. */
export function trackErrors(page: Page): string[] {
  const errors: string[] = [];
  page.on("pageerror", (e) => errors.push(e.message));
  page.on("console", (m) => {
    if (m.type() === "error") errors.push(m.text());
  });
  return errors;
}
