#!/usr/bin/env node
// Scaffolds a new component: the Go package, its conf package, a runnable
// example, the website's registry entry and its line in the registry.
//
//   node tools/new-component.mjs ripple --package ripple --func Ripple \
//        --title "Ripple" --origin-url https://www.reacticx.com/components/ripple
//
// Everything it writes compiles and passes the tests as a placeholder (a
// pulsing disc); the port-component skill says how to make it the real thing.
import { existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";

const GO_BT = "§"; // stands for a backtick inside the Go templates below

export const pascal = (s) => s.split("-").map((w) => w[0].toUpperCase() + w.slice(1)).join("");
export const camel = (s) => { const p = pascal(s); return p[0].toLowerCase() + p.slice(1); };

export function validate({ slug, pkg, func, title, originUrl }) {
  if (!/^[a-z0-9]+(-[a-z0-9]+)*$/.test(slug ?? "")) throw new Error(`slug must be kebab-case (e.g. "ripple-wave"), got "${slug}"`);
  if (!/^[a-z][a-z0-9]*$/.test(pkg ?? "")) throw new Error(`--package must be lowercase letters and digits starting with a letter, got "${pkg}"`);
  if (!/^[A-Z][A-Za-z0-9]*$/.test(func ?? "")) throw new Error(`--func must be an exported Go name (e.g. "Ripple"), got "${func}"`);
  if (!title?.trim()) throw new Error("--title is required");
  if (!/^https:\/\//.test(originUrl ?? "")) throw new Error("--origin-url must be the https URL of the reacticx component");
}

/** Everything the scaffold writes, as { path: contents } relative to the repo root. */
export function render({ slug, pkg, func, title, originName, originUrl, module }) {
  const conf = `${func.toLowerCase()}conf`;
  const low = func[0].toLowerCase() + func.slice(1);
  const go = (s) => s.replaceAll(GO_BT, "`");
  const vars = { slug, pkg, func, title, originName, originUrl, module, conf, low, ident: camel(slug) };
  const fill = (s) => go(s).replace(/\{\{(\w+)\}\}/g, (_, k) => vars[k]);
  const files = {};

  files[`${pkg}/${conf}/${conf}.go`] = fill(`// Package {{conf}} holds the pure-Go parts of the {{title}}: its props, defaults
// and clamping. It does not import MyGo, so \`go test\` runs it anywhere.
package {{conf}}

import "{{module}}/internal/kit"

// Props mirrors the props of reacticx's {{originName}}.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look.
type Props struct {
	Size   float32 // width and height in DIPs
	Color  string  // base colour, "#rgb" or "#rrggbb"
	Speed  float64 // animation speed multiplier, 0 to 10
	Paused bool    // freezes the animation
}

// Defaults returns the default look.
func Defaults() Props {
	return Props{
		Size:  200,
		Color: "#1a73f2",
		Speed: 1,
	}
}

// Normalize returns p with every field inside its valid range.
func Normalize(p Props) Props {
	d := Defaults()
	if !(p.Size > 0) {
		p.Size = d.Size
	}
	if p.Size > 4096 {
		p.Size = 4096
	}
	if _, err := kit.ParseHex(p.Color); err != nil {
		p.Color = d.Color
	}
	p.Speed = kit.Clamp(p.Speed, 0, 10)
	return p
}
`);

  files[`${pkg}/${conf}/${conf}_test.go`] = fill(`package {{conf}}

import "testing"

func TestNormalizeKeepsDefaults(t *testing.T) {
	d := Defaults()
	if got := Normalize(d); got != d {
		t.Errorf("Normalize(Defaults()) = %+v, want %+v", got, d)
	}
}

func TestNormalizeClamps(t *testing.T) {
	p := Normalize(Props{Size: -5, Color: "nope", Speed: 99})
	d := Defaults()
	if p.Size != d.Size || p.Color != d.Color {
		t.Errorf("size or colour not reset: %+v", p)
	}
	if p.Speed != 10 {
		t.Errorf("speed not clamped: %+v", p)
	}
}
`);

  files[`${pkg}/${pkg}.go`] = fill(`// Package {{pkg}} is the {{title}} for MyGo native UI.
//
// It is a port of reacticx's {{originName}} ({{originUrl}}).
//
//	p := {{pkg}}.DefaultProps()
//	p.Size = 260
//	{{pkg}}.{{func}}(p)
//
// For props that change while the app runs, give {{func}}Func a function that
// reads your signals; it runs for every frame the component draws.
package {{pkg}}

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
	"{{module}}/internal/kit"
	"{{module}}/{{pkg}}/{{conf}}"
)

// Props are the component's props; see {{conf}}.Props for their ranges.
type Props = {{conf}}.Props

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return {{conf}}.Defaults() }

// {{low}}Shader is the placeholder look: a pulsing disc. Replace it with the
// port of the reacticx component's drawing (see the port-component skill).
var {{low}}Shader = shader.MustCompile(§package main

var Time float
var Color vec3

func Fragment(dst vec4, pos vec2) vec4 {
	rs := rectSize()
	m := min(rs.x, rs.y)
	uv := (pos - rs/2) / (m / 2)
	r := length(uv)
	px := 2 / m
	cover := 1 - smoothstep(1-px*1.5, 1, r)
	pulse := 0.75 + 0.25*sin(Time*2)
	return vec4(Color*pulse*cover, cover)
}
§)

// {{func}} builds the component of fixed props in the view being built.
func {{func}}(props Props) {
	{{func}}Func(func() Props { return props })
}

// {{func}}Func builds the component with props from a function, which runs for
// every frame it draws: read signals with Peek in it, and the component
// follows them. Size is read once, as it is built, because it sets the layout.
func {{func}}Func(props func() Props) {
	size := {{conf}}.Normalize(props()).Size
	var clock kit.Clock

	ui.Box().Style(s.Width(s.Px(size)), s.Height(s.Px(size))).Draw(func(p *ui.Painter, r ui.Rect) {
		pr := {{conf}}.Normalize(props())
		base, _ := kit.ParseHex(pr.Color)
		phase := clock.Advance(p.Now(), pr.Speed, pr.Paused)

		{{low}}Shader.Draw(p, r, shader.Options{Uniforms: map[string]any{
			"Time":  phase,
			"Color": base[:],
		}})

		// Paused freezes the phase but keeps asking for frames, so resuming
		// shows at once.
		p.AnimationFrame()
	})
}
`);

  files[`examples/${slug}/main.go`] = fill(`// Command {{slug}} shows the {{title}} with a control for its props.
//
//	go run ./examples/{{slug}}
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"{{module}}/{{pkg}}"
)

func demo() {
	speed := ui.NewSignal(1.0)
	paused := ui.NewSignal(false)

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Align(s.Center), s.Justify(s.Center), s.Gap(16),
	).Children(func() {
		{{pkg}}.{{func}}Func(func() {{pkg}}.Props {
			p := {{pkg}}.DefaultProps()
			p.Size = 280
			p.Speed = speed.Peek()
			p.Paused = paused.Peek()
			return p
		})

		ui.Textf("Speed %.2f", speed)
		ui.Slider(speed, 0, 4).Label("Speed").Style(s.Width(280))
		ui.Button("Pause / resume").OnClick(func() {
			paused.Update(func(v bool) bool { return !v })
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "{{title}}",
			Width:   640,
			Height:  560,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
`);

  files[`website/src/registry/${slug}/Preview.tsx`] = fill(`import type { PreviewProps } from "../types";

// Placeholder: a disc. Replace it with a browser rendering of the component
// (WebGL, canvas, CSS) as the port-component skill describes.
export function {{ident}}Preview({ values }: PreviewProps) {
  const size = Number(values.size);
  const color = String(values.color);
  return (
    <div
      role="img"
      aria-label="{{title}}"
      data-testid="preview"
      style={{
        width: size,
        height: size,
        borderRadius: "50%",
        background: \`radial-gradient(circle at 32% 30%, #ffffffcc, \${color} 45%, #00000099)\`,
      }}
    />
  );
}
`);

  files[`website/src/registry/${slug}/index.ts`] = fill(`import type { ComponentDef } from "../types";
import { {{ident}}Preview } from "./Preview";

// Keep this in step with {{pkg}}/{{conf}}/{{conf}}.go: tests in registry.test.ts
// compare the field names, types, defaults and ranges with the Go source.
export const {{ident}}: ComponentDef = {
  slug: "{{slug}}",
  title: "{{title}}",
  summary: "TODO: one sentence on what it looks like.",
  goPackage: "{{pkg}}",
  goDir: "{{pkg}}",
  goFunc: "{{func}}",
  origin: { name: "reacticx {{originName}}", url: "{{originUrl}}" },
  playgroundValues: { size: 280 },
  thumbnailValues: {},
  Preview: {{ident}}Preview,
  props: [
    {
      key: "size", goField: "Size", goType: "float32", kind: "number", label: "Size",
      description: "Width and height in DIPs.", note: "Read once, when the component is built, because it sets the layout.",
      default: 200, range: [1, 4096], slider: { min: 80, max: 360, step: 10 },
    },
    {
      key: "color", goField: "Color", kind: "color", label: "Color",
      description: "Base colour: #rgb or #rrggbb.", default: "#1a73f2",
      swatches: [
        { label: "Blue", value: "#1a73f2" }, { label: "Violet", value: "#8b5cf6" },
        { label: "Ember", value: "#f97316" }, { label: "Emerald", value: "#10b981" },
      ],
    },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "Animation speed.", default: 1, range: [0, 10], slider: { min: 0, max: 4, step: 0.05 },
    },
    {
      key: "paused", goField: "Paused", kind: "boolean", label: "Paused",
      description: "Freezes the animation.", default: false,
    },
  ],
  usage: [],
  notes: [],
};
`);
  return files;
}

/** Writes the scaffold under \`root\`, and registers it. Throws, writing nothing, if anything it would write exists. */
export function scaffold(opts, root, { dryRun = false } = {}) {
  validate(opts);
  const goMod = join(root, "go.mod");
  if (!existsSync(goMod)) throw new Error(`no go.mod in ${root}: run this from the repository root`);
  const module = /^module\s+(\S+)/m.exec(readFileSync(goMod, "utf8"))?.[1];
  if (!module) throw new Error("could not read the module path from go.mod");

  if (existsSync(join(root, opts.pkg))) {
    throw new Error(`the directory ${opts.pkg}/ already exists. This scaffold makes a new package; to add a component to an existing package, follow the port-component skill by hand.`);
  }
  const files = render({ ...opts, originName: opts.originName ?? opts.title, module });
  const clashes = Object.keys(files).filter((p) => existsSync(join(root, p)));
  if (clashes.length) throw new Error(`would overwrite: ${clashes.join(", ")}`);

  const indexPath = join(root, "website/src/registry/index.ts");
  if (!existsSync(indexPath)) throw new Error("website/src/registry/index.ts not found");
  const importMarker = "// <components:imports>";
  const listMarker = "// <components:list>";
  let index = readFileSync(indexPath, "utf8");
  if (!index.includes(importMarker) || !index.includes(listMarker)) throw new Error("the registry markers are missing from website/src/registry/index.ts");
  const ident = camel(opts.slug);
  if (new RegExp(`\\b${ident}\\b`).test(index)) throw new Error(`${ident} is already in the registry`);
  index = index
    .replace(importMarker, `import { ${ident} } from "./${opts.slug}";\n${importMarker}`)
    .replace(new RegExp(`^(\\s*)${listMarker.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")}`, "m"), `$1${ident},\n$1${listMarker}`);

  if (!dryRun) {
    for (const [rel, text] of Object.entries(files)) {
      const abs = join(root, rel);
      mkdirSync(dirname(abs), { recursive: true });
      writeFileSync(abs, text);
    }
    writeFileSync(indexPath, index);
  }
  return [...Object.keys(files), "website/src/registry/index.ts"];
}

function main(argv) {
  const args = { _: [] };
  for (let i = 0; i < argv.length; i++) {
    if (argv[i].startsWith("--")) {
      const key = argv[i].slice(2);
      args[key] = key === "dry-run" ? true : argv[++i];
    } else args._.push(argv[i]);
  }
  const root = resolve(args.root ?? join(dirname(fileURLToPath(import.meta.url)), ".."));
  const slug = args._[0];
  const opts = { slug, pkg: args.package, func: args.func, title: args.title, originUrl: args["origin-url"], originName: args["origin-name"] };
  try {
    const written = scaffold(opts, root, { dryRun: !!args["dry-run"] });
    console.log(`${args["dry-run"] ? "Would write" : "Wrote"}:\n${written.map((p) => `  ${p}`).join("\n")}`);
    if (!args["dry-run"]) console.log(`\nNext: gofmt -w ${opts.pkg} examples/${slug} && go test ./... && (cd website && npm test)\nThen follow .claude/skills/port-component/SKILL.md to make it the real thing.`);
  } catch (e) {
    console.error(`error: ${e.message}`);
    console.error('usage: node tools/new-component.mjs <slug> --package <pkg> --func <Func> --title "<Title>" --origin-url <https://...> [--origin-name "<name>"] [--dry-run]');
    process.exit(1);
  }
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) main(process.argv.slice(2));
