# AGENTS.md

Rules for AI coding agents (and a fast orientation for people). Claude Code reads this through `CLAUDE.md`; other agents read it directly.

**mosaic** is a library of native UI components for [MyGo](https://mygo.run) (Go), ported from [reacticx](https://github.com/rit3zh/reacticx) (React Native), plus the website that documents them.

## Map

| Path | What it is |
| --- | --- |
| `<pkg>/` (e.g. `nebula/`) | One Go package per component: `Props`, `DefaultProps()`, `X(props)`, `XFunc(func() Props)` |
| `<pkg>/<x>conf/` | The package's pure-Go core (props, defaults, clamping), with no MyGo import so `go test` runs anywhere |
| `internal/kit/` | Shared pure-Go helpers: colour parsing, clamping, animation clock |
| `examples/<slug>/` | A runnable demo per component. Also what the website's WebAssembly tab builds |
| `website/` | React + Vite docs site on Cloudflare Workers. `src/registry/` lists every component |
| `tools/new-component.mjs` | The scaffolder: Go package, example, website entry, registry line |
| `scripts/build-demo.sh` | Builds examples to WebAssembly into `website/public/demo/` |
| `.claude/skills/` | Step-by-step procedures. **Read the matching one before you start** (see `SKILLS.md`) |

One name ties a component together: the **slug** (`nebula-orb`) is the route `/components/nebula-orb`, the directory `examples/nebula-orb/`, and the demo directory `website/public/demo/nebula-orb/`.

## Commands

```sh
make setup           # go mod tidy + npm install
make dev             # the website, live reload
make check           # everything CI runs
make test            # every unit test (Go, website, scaffolder)
make e2e             # Playwright against the built site
make new-component ARGS='ripple --package ripple --func Ripple --title "Ripple" --origin-url https://www.reacticx.com/components/ripple'
make deploy          # build and deploy to Cloudflare
```

## Rules

1. **Never say it works unless you ran it.** Say exactly what you ran and what you didn't (for example "`go test ./...` passes; I did not open the example in a window"). A claim of "compiled" or "tested" that you did not earn is the worst thing you can do here. If a tool is missing, say so and name what is therefore unverified.
2. **Go and the website must agree.** The Go conf package is the source of truth for props, types, defaults and ranges. `website/src/registry/<slug>/index.ts` copies them, and `registry.test.ts` fails on any drift. Change both in the same commit; never edit a test to make drift pass.
3. **Use the scaffolder for a new component** (`tools/new-component.mjs`), then follow `.claude/skills/port-component/SKILL.md`. Don't hand-copy a component directory.
4. **Port, don't copy.** Read the reacticx component for its props, defaults and look, then write your own implementation. Don't paste reacticx source. Link the original in the docs (`origin` in the registry) and in the package comment.
5. **Only use MyGo APIs you have seen in its docs or compiled.** MyGo is a beta (`v1.0.0-beta.2`) and its docs pages disagree between versions. Known: `p.After` does **not** exist on `*ui.Painter`. When unsure, read https://mygo.run/docs/ui (the pages for shaders, drawing and layout) and say which you relied on.
6. **Shaders: GPU only, with a CPU fallback.** On a CPU renderer (`!p.Accelerated()`) a heavy shader takes seconds a frame. Draw a cheap static version there. Output premultiplied colour.
7. **Keep the preview honest.** The website's WebGL/canvas preview is a *port* of the component's maths, not the component. Keep the shader constants in step with the Go, and keep the "MyGo (WebAssembly)" tab, which runs the real thing.
8. **Respect motion preferences.** Animated previews stop for `prefers-reduced-motion`; animated components expose `Paused`.
9. **Dependencies:** the website has two runtime dependencies (`react`, `react-dom`) on purpose. Don't add one without a reason you can state in the PR. The Go module depends only on MyGo.
10. **Don't commit generated or built files:** `website/dist/`, `website/public/demo/*` (CI builds them), `node_modules/`.
11. **Formatting:** `gofmt` for Go (tabs), 2 spaces elsewhere (`.editorconfig`). TypeScript is `strict`, with unused locals and parameters as errors.
12. **Commits:** [Conventional Commits](https://www.conventionalcommits.org) (`feat(ripple): add Ripple`, `fix(nebula): ...`, `docs:`, `test:`, `chore:`).

## Always (every change)

These are not optional. If one cannot be done, say so and why before finishing.

1. **Check out the branch first.** `git checkout <branch>` before touching a file, and never commit to a branch you did not intend. Use `main` only when the user asked for a direct push; otherwise work on a topic branch.
2. **Write unit tests** for the behaviour you add or change (Go `*_test.go`, Vitest for the website, `node --test` for the scaffolder).
3. **Write end-to-end tests** for anything a user can see or click: extend `website/e2e/` (Playwright), or add a runnable `examples/<slug>/` for a component.
4. **Test before you claim anything.** Run the narrowest target and then `make check` when you can. The Playwright browser is optional locally (`CHROMIUM_PATH`); say when you skipped it.
5. **Update the version.** Bump `VERSION` and `website/package.json` (`version`) in the same change: patch for a fix, minor for a component or feature, major for a breaking API change.
6. **Commit** with [Conventional Commits](https://www.conventionalcommits.org), one logical change per commit.
7. **Push** the branch (`git push -u origin <branch>`) or `main` when the user asked for it, and say where it went.

## Definition of done

- [ ] `make check` passes, or you listed exactly what you couldn't run.
- [ ] Unit tests and end-to-end tests cover the change.
- [ ] `VERSION` and `website/package.json` are bumped.
- [ ] The branch is committed and pushed.
- [ ] A new component has: Go package + conf package + tests, `examples/<slug>/`, a registry entry with a real `Preview`, and passes the drift tests.
- [ ] The docs page reads well: summary, props table, usage, notes.
- [ ] You ran the example in a real window, or you said you didn't.

## Gotchas

- `ui.Box().Style(...).Draw(func(p *ui.Painter, r ui.Rect) {...})` runs for every frame while `p.AnimationFrame()` is requested; it may run more than once a frame. Keep state in closures made when the component is built, and read props with `Peek` through the provider function.
- Shader uniforms are matched by name: a typo or an extra name is a runtime error, not a compile error. Declare the same names in Go and in the shader.
- Don't put a backtick in a Go raw-string shader.
- A single-page-app host (Cloudflare's included) answers a missing file with `index.html` and status 200, so "does `app.wasm` exist" must check the content type (`website/src/lib/wasm.ts` does).
