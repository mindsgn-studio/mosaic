# mosaic

Reusable **native UI components for [MyGo](https://mygo.run)**, ported from
[reacticx](https://github.com/rit3zh/reacticx) (React Native). Pure Go, drawn on
the GPU by MyGo's shader pipeline, no webview and no cgo.

Components:

- **`nebula.Orb`**, a port of reacticx's
  [Nebula Orb](https://www.reacticx.com/components/nebula-orb): a sphere of
  swirling nebula colour with depth.
- **`spectral.Wave`**, a port of reacticx's
  [Spectral Wave](https://www.reacticx.com/components/spectral-wave): a rounded
  card of sinuous, ever-moving spectral colour.
- **`aurora.Aurora`**, a port of reacticx's
  [Aurora](https://www.reacticx.com/components/aurora): flowing curtains of
  aurora light over a soft night sky.
- **`unstable.Orb`**, a port of reacticx's
  [Unstable Orb](https://www.reacticx.com/components/unstable_orb): a soft,
  drifting orb of three hue-shiftable colours, distorted by noise.
- **`metal.Metal`**, a port of reacticx's
  [Metal](https://www.reacticx.com/components/metal): a rounded metallic border
  with banded colour, bevel shading and an orbiting specular highlight.
- **`sirios27.SiriIOS27`**, a port of reacticx's
  [Siri iOS 27](https://www.reacticx.com/components/siri-ios-27): glowing strands
  of rainbow or custom colour waving in a dark scene.
- **`appleintelligence.AppleIntelligence`**, a port of reacticx's
  [Apple Intelligence](https://www.reacticx.com/components/apple-intelligence):
  a glowing glass panel with a wavy distortion and noise-roughened colour border.
- **`shockwave.Shockwave`**, a port of reacticx's
  [Shockwave](https://www.reacticx.com/components/shockwave): an image transition
  through an expanding ring of lensing and colour separation.
- **`skiaripple.SkiaRipple`**, a port of reacticx's
  [Skia Ripple](https://www.reacticx.com/components/skia-ripple): a tap sends a
  damped ripple through an image.
- **`wavescrawler.WaveScrawler`**, a port of reacticx's
  [Wave Scrawler](https://www.reacticx.com/components/wave-scrawler): an image
  carousel that sweeps through a curling wave displacement.
- **`animatedtext.AnimatedText`**, a port of reacticx's
  [Animated Text](https://www.reacticx.com/components/animated-text): text whose
  characters stagger in and out with a spring, a fade and a soft blur.
- **`circulartext.CircularText`**, a port of reacticx's
  [Circular Text](https://www.reacticx.com/components/circular-text): text set
  around a circle that turns, with press effects.
- **`curvedmarquee.CurvedMarquee`**, a port of reacticx's
  [Curved Marquee](https://www.reacticx.com/components/curved-marquee): text that
  scrolls along a curved path.
- **`diatext.DiaText`**, a port of reacticx's
  [Dia Text](https://www.reacticx.com/components/dia-text): text revealed by a
  coloured gradient band sweeping across it.
- **`animatedchip.AnimatedChip`**, a port of reacticx's
  [Animated Chip](https://www.reacticx.com/components/animated-chip): a row of
  chips whose selected chip expands to show its label.
- **`themedtoggle.ThemeToggle`**, a port of reacticx's
  [Animated Theme Toggle](https://www.reacticx.com/components/animated-theme-toggle):
  a sun that morphs into a crescent moon when clicked.
- **`auralift.AuraLift`**, a port of reacticx's
  [Aura Lift](https://www.reacticx.com/components/aura-lift): a glass card
  that lifts with a soft glowing aura when clicked.
- **`borderbeam.BorderBeam`**, a port of reacticx's
  [Border Beam](https://www.reacticx.com/components/border-beam): a beam of
  colour travelling around a card's rounded border.
- **`statusduo.StatusDuo`**, a port of reacticx's
  [Circular Status Bar iPhone Duo](https://www.reacticx.com/components/circular-status-bar-iphone-duo):
  status-bar glyphs that morph into a circular arc and back.
- **`elasticslider.ElasticSlider`**, a port of reacticx's
  [Elastic Slider](https://www.reacticx.com/components/elastic-slider): a
  slider that stretches past its ends and springs back.
- **`flexibutton.FlexiButton`**, a port of reacticx's
  [Flexi Button](https://www.reacticx.com/components/flexi-button): a compact
  pill that expands from a bell into a labelled button.
- **`gooeyswitch.GooeySwitch`**, a port of reacticx's
  [Gooey Switch](https://www.reacticx.com/components/gooey-switch): a switch
  whose blob stretches between two side blobs joined by a bridge.
- **`hamburger.Hamburger`**, a port of reacticx's
  [Hamburger](https://www.reacticx.com/components/hamburger): three bars that
  fold into a cross as progress goes from 0 to 1.

![Nebula Orb, four colours](docs/preview.png)

> The preview is an **approximate numpy render of the same shader maths**
> (`docs/preview_render.py`), not a screenshot of a MyGo window. Your real
> render should look like it, but it is not pixel-identical.

## Run the demo

Requires **Go 1.27.3 or later** (MyGo's requirement) on macOS, Windows or Linux.

```sh
unzip mosaic.zip && cd mosaic
go mod tidy                       # fetches MyGo v1.0.0-beta.2 and writes go.sum
go run ./examples/nebula-orb
go run ./examples/spectral-wave
go run ./examples/aurora
go run ./examples/unstable-orb
go run ./examples/metal
go run ./examples/siri-ios-27
go run ./examples/apple-intelligence
go run ./examples/shockwave
go run ./examples/skia-ripple
go run ./examples/wave-scrawler
go run ./examples/animated-text
go run ./examples/circular-text
go run ./examples/curved-marquee
go run ./examples/dia-text
go run ./examples/animated-chip
go run ./examples/animated-theme-toggle
go run ./examples/aura-lift
go run ./examples/border-beam
go run ./examples/circular-status-bar-iphone-duo
go run ./examples/elastic-slider
go run ./examples/flexi-button
go run ./examples/gooey-switch
go run ./examples/hamburger
```

You get a window with the component and a control for every prop: colour
presets, speed, and the rest, plus pause/resume.

Run the unit tests (pure Go, no window): `go test ./...`

## Use it in your app

```go
import (
	"github.com/mindsgn-studio/mosaic/nebula"
	"github.com/egoist/mygo/ui"
)

func view() {
	p := nebula.DefaultProps() // start here: the zero Props is not the default look
	p.Size = 260
	p.Color = "#1a73f2"
	nebula.Orb(p)
}
```

Props that change while the app runs (signals): give `OrbFunc` a function. It
runs for every frame the orb draws, so read signals with `Peek`:

```go
speed := ui.NewSignal(1.0)
paused := ui.NewSignal(false)

nebula.OrbFunc(func() nebula.Props {
	p := nebula.DefaultProps()
	p.Size = 260
	p.Speed = speed.Peek()
	p.Paused = paused.Peek()
	return p
})
```

`Orb` and `OrbFunc` build into the view being built, like `ui.Text`. They
return nothing, so wrap them in a `ui.Row()`/`ui.Column()` to position them.

## Docs website

`website/` is a React + Vite site, deployed to Cloudflare Workers (static
assets). It is built from one list, `website/src/registry/index.ts`: every
component in it gets a sidebar link, a gallery card, a page at
`/components/<slug>`, a playground with a control for each prop, a props table
and the Go that the controls produce.

```sh
make setup      # go mod tidy + npm install
make dev        # http://localhost:5173, live reload
make deploy     # demos + build + wrangler deploy (see .claude/skills/deploy-website)
```

The orb renders in the page two ways, in tabs:

- **WebGL preview**: a GLSL port of the same shader maths
  (`website/src/registry/nebula-orb/`), with the same defaults and ranges. It is
  a port, not the MyGo component.
- **MyGo (WebAssembly)**: the real component. MyGo compiles native UI to
  WebAssembly and draws it with WebGL 2, so `examples/<slug>` runs in the page
  unchanged. Build it with `sh scripts/build-demo.sh <slug>` (or `--all`);
  until then the tab says it isn't built. Expect roughly 8 to 10 MB of
  WebAssembly per demo (MyGo's own figures), so the tab loads it only when
  opened.

## Adding a component

```sh
make new-component ARGS='ripple --package ripple --func Ripple --title "Ripple" --origin-url https://www.reacticx.com/components/ripple'
```

That writes, and registers, a placeholder that already passes every test:

| Written | What it is |
| --- | --- |
| `ripple/ripple.go`, `ripple/rippleconf/` | the Go package, and its pure-Go props, defaults and clamping, with tests |
| `examples/ripple/main.go` | a runnable demo (also what the WebAssembly tab builds) |
| `website/src/registry/ripple/` | the docs entry and a placeholder preview |
| a line in `website/src/registry/index.ts` | the registration |

Then follow `.claude/skills/port-component/SKILL.md` and
`.claude/skills/add-docs-page/SKILL.md` to make it the real thing. One name, the
**slug**, is the route, the example directory and the demo directory.

## Project rules

- [`CONTRIBUTING.md`](CONTRIBUTING.md): how to contribute, standards, review.
- [`AGENTS.md`](AGENTS.md): rules for AI coding agents (`CLAUDE.md` points at it).
- [`SKILLS.md`](SKILLS.md): step-by-step procedures: `port-component`,
  `add-docs-page`, `deploy-website`, `verify-changes`.

## Tests

| Command | Covers |
| --- | --- |
| `go test ./...` | the pure-Go cores (`nebula/orbconf`, `internal/kit`) |
| `cd website && npm test` | unit tests, **drift tests** (the registry against the Go source: field names, types, defaults, ranges), and server-rendered pages |
| `node --test "tools/*.test.mjs"` | the scaffolder |
| `cd website && npm run e2e` | Playwright in Chromium: the orb draws, animates, pauses; controls change the picture and the Go; navigation; deep links; the not-found page; copy; the WebAssembly tab; reduced motion. A data-driven test visits every registered component, so new ones are covered with no edit |
| `make check` | everything above, as CI runs it (`.github/workflows/ci.yml`) |

## Props

Same names and meaning as reacticx's `NebulaOrb`. Values outside a range are
clamped; a bad colour falls back to the default.

| Prop | Type | Default | Range | Meaning |
| --- | --- | --- | --- | --- |
| `Size` | `float32` | `200` | 0 to 4096 | Width and height in DIPs. **Read once**, at build, as it sets the layout. |
| `Color` | `string` | `#1a73f2` | `#rgb`, `#rrggbb` | Base colour of the cloud. |
| `HighlightColor` | `string` | `""` | same | Bright wisps. Empty derives it by lightening `Color`. |
| `Speed` | `float64` | `1` | 0 to 10 | Animation speed. Changing it never makes the orb jump. |
| `Turbulence` | `float64` | `1` | 0 to 3 | How hard the noise is warped; also the swirl. |
| `Detail` | `float64` | `4` | 1 to 6 | Noise octaves. Fractions fade the next octave in smoothly. |
| `Contrast` | `float64` | `1.5` | 0.2 to 4 | Contrast of the cloud pattern. |
| `EdgeSoftness` | `float64` | `0.08` | 0 to 1 | Feather of the rim, as a fraction of the radius. Always at least ~1.5 px, so the edge is anti-aliased. |
| `Paused` | `bool` | `false` | | Freezes the animation. The frame loop keeps running (resuming shows at once), so a paused orb still costs a little GPU time. |

reacticx's `style` prop has no equivalent: MyGo styles an element, and the orb
is built without handing one back. Wrap it in a container and style that.

## How it works

- `nebula/shader.go`: the orb is one fragment shader in MyGo's shader language
  (Go syntax, forked from Ebitengine's Kage). Per pixel: a sphere normal, the
  sphere spun about its vertical axis and twisted about the view axis,
  **domain-warped fractal value noise** (three `fbm` lookups) mapped through
  the contrast onto dark → `Color` → `HighlightColor`, then a light, an
  atmosphere on the limb and a soft glint. Output is premultiplied.
- `nebula/nebula.go`: the component. A `ui.Box` sized by `Size` whose `Draw`
  runs the shader with the current props and calls `p.AnimationFrame()` while
  it moves, so MyGo draws frames only while the orb animates.
- `nebula/orbconf`: props, defaults, clamping, hex parsing and the animation
  clock, with no MyGo import so it is testable with plain `go test`.
- **CPU fallback.** MyGo's CPU renderer (and `ui.Tester`) runs shaders
  interpreted, seconds for a window. When `p.Accelerated()` is false the orb
  draws a plain lit sphere once (no noise, no animation) instead.
- **No time jumps.** The clock advances by `elapsed × Speed`, stands still
  while paused, and counts a stalled frame (a hidden window) for at most
  100 ms.

## What is verified, and what is not

The authoring environment had **no Go toolchain and no network**, so be exact
about what ran there.

| Ran, and passed | How |
| --- | --- |
| Website unit tests (50+) and the **drift tests** against `nebula/orbconf/orbconf.go` | the real test files, run through a small stand-in for Vitest; I broke a Go default and a Go range on purpose and they failed, then restored them |
| Website type-check | TypeScript 6, `strict`, with loose stand-ins for the React types |
| End-to-end specs (18), in real Chromium with software WebGL 2 | the real spec files and the real Playwright library, run through a small stand-in for `@playwright/test`'s runner, against an esbuild build of the site. I broke the shader on purpose and 6 specs failed with the GLSL compile error |
| Scaffolder tests (8), and a scaffolded second component | `node --test`; the scaffold added a component with no edits and unit tests, type-check and e2e all stayed green |

| Not run | So |
| --- | --- |
| Any Go: `go build`, `go vet`, `go test`, `gofmt` | `go test ./...`, `go vet ./...` and `gofmt -l` pass in this repository. The example has not been opened in a real MyGo window |
| `npm install`, the Vite build, `vitest`, the real Playwright runner | `package-lock.json` is committed; `npm ci`, the type-check, Vitest (54) and the Vite build run here. The Playwright suite is run in CI; it has not been run in this environment |
| `wrangler deploy` | Deployed to Cloudflare Workers at https://mosaic.phumzile.studio. The Worker name is in `website/wrangler.jsonc` |
| `scripts/build-demo.sh` (the WebAssembly demo) | Built and uploaded to the deployed site (`/demo/nebula-orb/app.wasm` returns `application/wasm`) |
| The orb in a real MyGo window | The WebGL preview is a port of the shader maths, not the component |

Also: reacticx's source for the Nebula Orb isn't published on its page (only
the props), so the orb is a **new implementation matched to the documented
props and the "swirling nebula colour and depth" description**, not a
line-by-line port. Default values are mine. In the preview, some phases show a
faint vertical streak near the centre from the noise lattice; if it bothers
you, offset `q` before the twist or swap `hash3` for a different hash.

## CI, CD and deployment

The repository has two GitHub Actions workflows:

| Workflow | When | What |
| --- | --- | --- |
| `CI` (`.github/workflows/ci.yml`) | every push to `main`, every pull request | Go format/vet/test and a WebAssembly build of every example; scaffolder tests and a `VERSION` check; website type-check, unit tests and Playwright e2e |
| `Deploy docs` (`.github/workflows/deploy.yml`) | after `CI` succeeds on `main`, or manually | builds the demos and the website, then `wrangler deploy` to Cloudflare Workers |

The site is live at **https://mosaic.phumzile.studio**. Its Worker is
`mosaic-docs` (see `website/wrangler.jsonc`), with the custom domain in the
`routes` entry.

To turn on the GitHub deployment you need two repository secrets
(Settings → Secrets and variables → Actions):

- `CLOUDFLARE_API_TOKEN`: create it at
  <https://dash.cloudflare.com/profile/api-tokens> from the **Edit Cloudflare
  Workers** template.
- `CLOUDFLARE_ACCOUNT_ID`: on the Workers & Pages overview page, right-hand
  side.

If you connect the repository to **Cloudflare Workers Builds** (the Cloudflare
GitHub app) instead, Cloudflare builds on every push too. Keep one deployment
path: either remove the `workflow_run` trigger from `deploy.yml`, or don't
connect the build in the Cloudflare dashboard. The build settings for
Workers Builds are:

| Setting | Value |
| --- | --- |
| Root directory | `/website` |
| Build command | `npm run build` (or leave it empty: `website/package.json`'s `prepare` builds on install) |
| Deploy command | `npx wrangler deploy` |

Workers Builds always runs `npm clean-install` before the deploy command, and
`prepare` runs on `npm ci`, so a build command of `None` still produces
`website/dist` for `wrangler deploy` to upload. Setting the build command to
`npm run build` is clearer; if you do, you can drop the `prepare` script to
avoid building twice.

## Module path

`github.com/mindsgn-studio/mosaic` is a placeholder (it is also `MODULE_PATH` in
`website/src/registry/site.ts`, which a test checks against `go.mod`). To use your own:

```sh
grep -rl mindsgn/mosaic . | xargs sed -i 's#github.com/mindsgn-studio/mosaic#github.com/YOU/REPO#g'
```

(On macOS use `sed -i ''`.)

## Licence

MIT. reacticx is MIT © rit3zh; this is an independent reimplementation for
MyGo that shares its prop names, not its code.
