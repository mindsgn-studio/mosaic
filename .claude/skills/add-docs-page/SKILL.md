---
name: add-docs-page
description: Write or fix a component's page on the docs website (registry entry, browser preview, usage, tests). Use after a component's Go side exists, or when its docs are wrong.
---

# Add or fix a component's docs page

The website is built from one list: `website/src/registry/index.ts`. A component's entry gives the sidebar link, the gallery card, the route `/components/<slug>`, the playground controls, the props table and the Go snippet. You write data and one preview component; there is no page to write.

## 1. Fill in `website/src/registry/<slug>/index.ts`

The scaffolder made it. Make it true:

- `props`: one per Go field. `key` is camelCase (the shared values object), `goField` is the exact Go name, `goType` is `float32`/`float64` for numbers. `default` is `Defaults()`. `range` is exactly what `Normalize` clamps to. `slider` is what the playground offers (may be narrower).
- A colour that can be unset (`HighlightColor`) is `kind: "color"`, `optional: true`, `default: ""`.
- `playgroundValues`: values the playground starts from over the defaults (a bigger `size`, so the preview is easy to see). `thumbnailValues`: for the gallery card.
- `summary`: one sentence on what it looks like. `usage`: extra code sections (runtime props with `XFunc` and signals). `notes`: GPU cost, CPU fallback, anything surprising.

`npm test` fails with a precise message if a field, type, default or range disagrees with the Go. Fix the data, or the Go, never the test.

## 2. The preview

`Preview.tsx` receives `{ values }`, already normalized. It must:

- size itself from `values.size`;
- stop animating when `values.paused` is true **and** when the visitor prefers reduced motion (`useReducedMotion`);
- clean up on unmount (cancel frames, delete GL objects);
- show a short message instead of crashing when the browser can't draw it;
- put a `data-testid` on the thing that draws (`orb-canvas`), for the e2e test.

Pick the lightest way to draw it: CSS, then canvas 2D, then WebGL 2. For a shader, port the maths to GLSL ES 3.00 in `shader.ts` (constants identical to the Go), with `webgl.ts` for the program and `Preview.tsx` for the React side; copy `nebula-orb/` as the pattern. `lib/clock.ts` (`PhaseClock`) and `lib/color.ts` mirror the Go helpers.

The preview is a **port**, not the component. Don't claim it is identical. The "MyGo (WebAssembly)" tab runs the real one once you build it:

```sh
sh scripts/build-demo.sh <slug>      # needs Go; writes website/public/demo/<slug>/
```

## 3. Tests

- Pure logic you add (a new helper) gets a unit test next to it (`*.test.ts`).
- Registry, drift and page rendering are tested for you.
- The data-driven e2e test (`e2e/components.spec.ts`) visits every component in the sidebar and fails on any console error. Nothing to edit.
- Behaviour special to this component (it draws, it animates, it pauses, its colours change the picture) goes in `e2e/<slug>.spec.ts`. Copy `e2e/nebula-orb.spec.ts`. The "drew something" check compares a canvas screenshot's size with a blank one's.

## 4. Run

```sh
cd website
npm run typecheck && npm test && npm run e2e
npm run dev            # look at it
```

## Done when

- The page shows the preview, working controls, the props table and a Go snippet that is valid.
- All three commands pass.
- You looked at the page in a browser, in light and dark, and at a narrow width.
