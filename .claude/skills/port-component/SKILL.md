---
name: port-component
description: Port a reacticx (React Native) component to a MyGo native UI component in this repository, from scaffold to tests. Use when asked to port, add or reimplement a reacticx component.
---

# Port a reacticx component to MyGo

You are making a Go package that looks and behaves like a reacticx component, drawn by MyGo. The result must have: a Go package with a conf package and tests, a runnable example, and a website entry. Finish with the `add-docs-page` and `verify-changes` skills.

## 1. Read the original

Open `https://www.reacticx.com/components/<name>` and the repo `https://github.com/rit3zh/reacticx`. Write down, before any code:

- **Props**: name, type, default, meaning. (The page's props table; the source if the repo has it.)
- **Look**: what it draws. Look at the live preview, more than once, over time.
- **Motion**: what animates, how fast, what it responds to.
- **Cost**: anything heavy per pixel or per frame.

The source is not always published (the Nebula Orb page lists props only). If you can't read it, match the props and the look and say so in the package comment and the PR: "matched to the documented props, not a line-by-line port".

Don't copy source. Reimplement.

## 2. Decide the Go props

- Names are PascalCase of the reacticx names. `style` is not ported (MyGo styles an element; users wrap the component in a container).
- `Size` is `float32`. Other numbers are `float64`. Colours are hex strings (`"#rrggbb"`). Switches are `bool`. An optional colour is `""` for "derive it".
- Always offer `Paused bool` on anything that animates, and `Speed float64`.
- Give every number a valid range. That range is what `Normalize` clamps to and what the website documents.

## 3. Scaffold

```sh
node tools/new-component.mjs <slug> --package <pkg> --func <Func> --title "<Title>" \
  --origin-url https://www.reacticx.com/components/<name>
gofmt -w <pkg> examples/<slug>
```

Slug is kebab-case and is also the route and the example directory. It writes a placeholder (a pulsing disc) that already passes every test, so you always work from green.

## 4. Props, defaults, ranges (in `<pkg>/<x>conf/<x>conf.go`)

Edit `Props`, `Defaults()` and `Normalize()`. Keep these shapes, because `website/src/registry/registry.test.ts` reads them:

- Fields in `type Props struct { ... }`, one per line: `Name  type // comment`.
- Defaults as literals in `return Props{ ... }`: `Speed: 1,`. A field you leave out is its zero value.
- One clamp line per numeric prop: `p.Speed = kit.Clamp(p.Speed, 0, 10)`.

Add cases to `<x>conf_test.go`. Run `go test ./<pkg>/...`.

## 5. Port the drawing (in `<pkg>/<pkg>.go`)

| reacticx (React Native) | MyGo |
| --- | --- |
| `<Canvas>` + Skia `<Shader>` / `<Fill>` | `ui.Box().Style(s.Width(s.Px(size)), s.Height(s.Px(size))).Draw(func(p *ui.Painter, r ui.Rect) {...})` and `shader.MustCompile(src)` then `sh.Draw(p, r, shader.Options{Uniforms: map[string]any{...}})` |
| Skia `RuntimeEffect` (SkSL) | MyGo shader language: Go syntax, derived from Ebitengine's Kage. `package main`, `func Fragment(dst vec4, pos vec2) vec4`, `rectSize()`, uniforms as `var Name type` |
| Reanimated `useSharedValue`, `useFrameCallback`, `withRepeat` | `p.AnimationFrame()` while it moves, and `kit.Clock` for the phase |
| props that change at runtime | `XFunc(func() Props)`, reading `ui.Signal`s with `.Peek()` |
| `StyleSheet` / `style` | the caller's container; size with `s.Px(size)` |
| `Pressable`, gestures | MyGo input and event APIs: read https://mygo.run/docs/ui before using any |
| Skia paths and paints (not shaders) | the `Painter` drawing calls: read https://mygo.run/docs/ui/drawing |

Facts about MyGo `v1.0.0-beta.2` that matter:

- Type-checked in the maintainer's environment (the compiler's only complaint about the first component was the one below): `ui.Box().Style(...).Draw(...)`, `s.Px(float32)`, `p.Now()`, `p.Accelerated()`, `p.AnimationFrame()`, `shader.MustCompile`, `shader.Options{Uniforms: ...}`, `sh.Draw(p, r, opts)`, uniform values as `float64` and `[]float32`.
- **`p.After` does not exist** on `*ui.Painter` in this version. Don't use it. A paused component therefore keeps calling `p.AnimationFrame()` (the phase just doesn't advance).
- MyGo's docs have several versions and they disagree (`c *ui.Context` is the old API; signals and `ui.View(fn)` are current). Use the shaders, drawing and layout pages of the **current** docs, and when a page's example uses `c *ui.Context`, treat it as stale.
- `Draw` can run more than once a frame, and runs again only while a frame is requested or something invalidates it.

## 6. Shader rules

- Return **premultiplied** colour: `vec4(col*a, a)`.
- Uniform names match exactly between Go and the shader. A typo is a runtime error.
- Loop bounds must be constants. For a variable count, loop to the maximum and weight each step (see `fbm` in `nebula/shader.go`, where `Detail` fades octaves in).
- No implicit conversions: `float(i)`. Write `vec3(x, x, x)` rather than adding a non-constant float to a vector.
- Unused locals are errors, as in Go. No backticks inside the Go raw string.
- Avoid `sin`-based hashes: the GPU and CPU disagree on them.
- Keep the per-pixel cost bounded, and look at it at 2x display scale.

## 7. CPU fallback, pause, no jumps

- If the drawing is more than a gradient, check `p.Accelerated()`; when false, draw a cheap static version once and don't request frames.
- Use `kit.Clock.Advance(p.Now(), speed, paused)` for the phase: it never jumps when `Speed` changes or a window was hidden.

## 8. The example

`examples/<slug>/main.go` shows the component with a control for each prop where practical (sliders, a pause button), so a person can compare it with reacticx's. It is also what the website's WebAssembly tab builds.

## 9. Check

```sh
gofmt -l .                      # must print nothing
go vet ./...
go test ./...
GOOS=js GOARCH=wasm go build -o /dev/null ./examples/<slug>
go run ./examples/<slug>        # look at it, next to reacticx's live preview
```

Then the `add-docs-page` skill, then `verify-changes`.

## Done when

- `go test ./...` passes and the example runs in a window that you looked at.
- The look and motion match reacticx's closely enough that you would say so, and you wrote down any difference.
- Props, defaults and ranges are in the Go conf package and tested.
- The PR links the reacticx page and says what you ran.
