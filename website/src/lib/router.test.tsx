import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { Link, matchComponentRoute, normalizePath, Router } from "./router";

describe("normalizePath", () => {
  it("drops trailing slashes, queries and fragments", () => {
    expect(normalizePath("/a/b/")).toBe("/a/b");
    expect(normalizePath("/a/b?x=1#y")).toBe("/a/b");
    expect(normalizePath("")).toBe("/");
    expect(normalizePath("/")).toBe("/");
    expect(normalizePath("///")).toBe("/");
  });
});

describe("matchComponentRoute", () => {
  it("returns the slug of /components/<slug>", () => {
    expect(matchComponentRoute("/components/nebula-orb")).toBe("nebula-orb");
    expect(matchComponentRoute("/components/nebula-orb/")).toBe("nebula-orb");
  });
  it("returns null for anything else", () => {
    for (const p of ["/", "/components", "/components/", "/components/a/b", "/components/Nebula", "/installation"]) {
      expect(matchComponentRoute(p)).toBeNull();
    }
  });
});

describe("Link", () => {
  it("renders a real anchor, so it works without JavaScript and opens in a new tab", () => {
    const html = renderToStaticMarkup(<Router initialPath="/"><Link to="/installation">Go</Link></Router>);
    expect(html).toBe('<a href="/installation">Go</a>');
  });
});
