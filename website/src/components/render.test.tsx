import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import type { ComponentDef } from "../registry/types";
import { App } from "../App";
import { Router } from "../lib/router";
import { components } from "../registry";
import { MODULE_PATH } from "../registry/site";
import { PropsTable } from "./PropsTable";

const page = (path: string) => renderToStaticMarkup(<Router initialPath={path}><App /></Router>);

// Server rendering needs no browser, so these run anywhere. The behaviour that
// needs a browser (WebGL, clicks, tabs) is in the end-to-end tests.
describe("pages", () => {
  it("renders the introduction with a card for every component", () => {
    const html = page("/");
    for (const c of components) expect(html).toContain(`data-testid="card-${c.slug}"`);
  });

  it("renders the installation page with the module path", () => {
    const html = page("/installation");
    expect(html).toContain("<h1>Installation</h1>");
    expect(html).toContain(`go get ${MODULE_PATH}@latest`);
  });

  it("renders the skills page with how to install one", () => {
    const html = page("/skills");
    expect(html).toContain("<h1>Skills</h1>");
    expect(html).toContain(".claude/skills");
    expect(html).toContain("use-mosaic");
  });

  it.each(components.map((c): [string, ComponentDef] => [c.slug, c]))("renders the page of %s", (_s, def) => {
    const html = page(`/components/${def.slug}`);
    expect(html).toContain(`<h1>${def.title}</h1>`);
    expect(html).toContain('data-testid="props-table"');
    expect(html).toContain('data-testid="snippet"');
    expect(html).toContain(`${def.goPackage}.${def.goFunc}(p)`);
  });

  it("renders the not-found page for an unknown route", () => {
    expect(page("/nope")).toContain("Page not found");
    expect(page("/components/does-not-exist")).toContain("Page not found");
  });

  it("marks the current page in the sidebar", () => {
    const html = page("/installation");
    expect(html).toContain('aria-current="page"');
  });
});

describe("PropsTable", () => {
  it("has a row for every prop", () => {
    for (const c of components) {
      const html = renderToStaticMarkup(<PropsTable props={c.props} />);
      for (const p of c.props) expect(html).toContain(`<code>${p.goField}</code>`);
    }
  });
});
