// Run with: node --test "tools/*.test.mjs"
import assert from "node:assert/strict";
import { existsSync, mkdirSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";
import { camel, pascal, render, scaffold, validate } from "./new-component.mjs";

const repo = fileURLToPath(new URL("..", import.meta.url));
const opts = { slug: "ripple-wave", pkg: "ripple", func: "Ripple", title: "Ripple Wave", originUrl: "https://www.reacticx.com/components/ripple-wave" };

function tmpRepo() {
  const root = mkdtempSync(join(tmpdir(), "mosaic-"));
  writeFileSync(join(root, "go.mod"), "module example.com/lib\n\ngo 1.27.3\n");
  mkdirSync(join(root, "website/src/registry"), { recursive: true });
  writeFileSync(join(root, "website/src/registry/index.ts"), readFileSync(join(repo, "website/src/registry/index.ts"), "utf8"));
  return root;
}

test("name helpers", () => {
  assert.equal(pascal("ripple-wave"), "RippleWave");
  assert.equal(camel("ripple-wave"), "rippleWave");
  assert.equal(camel("orb"), "orb");
});

test("validate rejects bad input with a clear message", () => {
  assert.throws(() => validate({ ...opts, slug: "Ripple" }), /kebab-case/);
  assert.throws(() => validate({ ...opts, pkg: "Ripple" }), /--package/);
  assert.throws(() => validate({ ...opts, func: "ripple" }), /exported/);
  assert.throws(() => validate({ ...opts, title: " " }), /--title/);
  assert.throws(() => validate({ ...opts, originUrl: "reacticx.com" }), /https/);
  assert.doesNotThrow(() => validate(opts));
});

test("scaffold writes the Go package, the example, the website entry and registers it", () => {
  const root = tmpRepo();
  const written = scaffold(opts, root);
  for (const p of [
    "ripple/rippleconf/rippleconf.go", "ripple/rippleconf/rippleconf_test.go", "ripple/ripple.go",
    "examples/ripple-wave/main.go", "website/src/registry/ripple-wave/index.ts", "website/src/registry/ripple-wave/Preview.tsx",
  ]) {
    assert.ok(written.includes(p), `${p} listed`);
    assert.ok(existsSync(join(root, p)), `${p} exists`);
  }
  const index = readFileSync(join(root, "website/src/registry/index.ts"), "utf8");
  assert.match(index, /import \{ rippleWave \} from "\.\/ripple-wave";\n\/\/ <components:imports>/);
  assert.match(index, /  rippleWave,\n  \/\/ <components:list>/);
  assert.ok(index.indexOf("nebulaOrb,") < index.indexOf("rippleWave,"), "keeps the existing entry first");
});

test("the generated Go uses the module path from go.mod and the names it was given", () => {
  const files = render({ ...opts, originName: "Ripple Wave", module: "example.com/lib" });
  const comp = files["ripple/ripple.go"];
  assert.match(comp, /package ripple\n/);
  assert.match(comp, /"example\.com\/lib\/ripple\/rippleconf"/);
  assert.match(comp, /func Ripple\(props Props\)/);
  assert.match(comp, /func RippleFunc\(props func\(\) Props\)/);
  assert.match(comp, /rippleShader = shader\.MustCompile\(`package main/);
  assert.doesNotMatch(comp, /§|\{\{/, "no unreplaced placeholders");
  for (const [path, text] of Object.entries(files)) assert.doesNotMatch(text, /§|\{\{\w+\}\}/, `${path} has an unreplaced placeholder`);
});

test("the generated Go is gofmt-shaped: tabs for indent, no trailing spaces", () => {
  const files = render({ ...opts, originName: "Ripple Wave", module: "example.com/lib" });
  for (const [path, text] of Object.entries(files)) {
    if (!path.endsWith(".go")) continue;
    assert.doesNotMatch(text, /^ +\S/m, `${path} indents with spaces`);
    assert.doesNotMatch(text, /[ \t]+$/m, `${path} has trailing whitespace`);
    assert.ok(text.endsWith("\n") && !text.endsWith("\n\n"), `${path} ends with exactly one newline`);
  }
});

test("scaffold refuses to run twice, and writes nothing when it refuses", () => {
  const root = tmpRepo();
  scaffold(opts, root);
  assert.throws(() => scaffold(opts, root), /already exists/);
  const root2 = tmpRepo();
  mkdirSync(join(root2, "examples/ripple-wave"), { recursive: true });
  writeFileSync(join(root2, "examples/ripple-wave/main.go"), "package main\n");
  assert.throws(() => scaffold(opts, root2), /would overwrite/);
  assert.ok(!existsSync(join(root2, "ripple")), "nothing else was written");
});

test("--dry-run writes nothing", () => {
  const root = tmpRepo();
  const before = readFileSync(join(root, "website/src/registry/index.ts"), "utf8");
  const would = scaffold(opts, root, { dryRun: true });
  assert.ok(would.length >= 7);
  assert.ok(!existsSync(join(root, "ripple")));
  assert.equal(readFileSync(join(root, "website/src/registry/index.ts"), "utf8"), before);
});

test("scaffold fails clearly outside a repository", () => {
  assert.throws(() => scaffold(opts, mkdtempSync(join(tmpdir(), "empty-"))), /no go\.mod/);
});
