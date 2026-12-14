# Contributing to mygoix

Thank you for helping. mygoix is a library of native UI components for [MyGo](https://mygo.run), ported from [reacticx](https://github.com/rit3zh/reacticx), and a docs website for them. The aim is that anyone can take a component, and that adding another is a small, well-lit job.

## Ways to help

- **Port a component.** The main one. See below.
- **Improve a port**: a closer look, better performance, a missing prop.
- **Fix the docs or the website.**
- **Report a bug**: say the MyGo version, your OS and GPU, and what you saw against what you expected. A screenshot of the component next to reacticx's helps.

## Set up

You need Go 1.27.3 or later (MyGo's requirement) and Node 22 or later.

```sh
make setup        # go mod tidy, npm install
make dev          # the website with live reload
make check        # everything CI runs
```

`make help` lists the targets. If you use an AI coding agent, point it at [`AGENTS.md`](AGENTS.md); the step-by-step procedures are in [`SKILLS.md`](SKILLS.md).

## Porting a component

1. **Open an issue first** for anything big: name the reacticx component (with its URL) and say you're on it, so two people don't port the same one.
2. **Scaffold it**:
   ```sh
   make new-component ARGS='ripple --package ripple --func Ripple --title "Ripple" --origin-url https://www.reacticx.com/components/ripple'
   ```
3. **Port it**, following [`.claude/skills/port-component/SKILL.md`](.claude/skills/port-component/SKILL.md): props, drawing, CPU fallback, tests, example.
4. **Document it**, following [`.claude/skills/add-docs-page/SKILL.md`](.claude/skills/add-docs-page/SKILL.md): the registry entry and the browser preview.
5. **Check it**: `make check`, then run the example in a real window.
6. **Open a pull request** and fill in its checklist honestly, including what you didn't run.

## Standards

**Go**
- `gofmt`, `go vet`, and tests for everything that doesn't need a window. Put pure logic in the component's `*conf` package, or in `internal/kit`, so `go test` can reach it.
- One package per component with `Props`, `DefaultProps()`, `X(props)` and `XFunc(func() Props)`. Zero `Props` is not the default look; `DefaultProps()` is.
- Use only MyGo APIs you have seen in its docs or compiled. MyGo is a beta: expect it to move, and say which version you tested.
- Shaders must be GPU-only with a cheap CPU fallback, and output premultiplied colour.
- Animated components expose `Paused` and never jump when `Speed` changes.

**Website (TypeScript, React)**
- `strict` TypeScript with no unused locals or parameters. Two runtime dependencies (`react`, `react-dom`): adding one needs a reason in the PR.
- The registry is the single list of components. Don't hard-code a component anywhere else.
- Accessible by default: real buttons and labels, `aria-selected` on tabs, and animation that stops for `prefers-reduced-motion`.

**Tests**
- A bug fix comes with a test that fails without the fix.
- Props, defaults and ranges live in Go and are copied into the registry; the drift tests keep them equal. Never edit a drift test to make it pass.
- End-to-end tests cover what a visitor sees. The component smoke test runs for every registered component automatically.

**Commits and pull requests**
- [Conventional Commits](https://www.conventionalcommits.org): `feat(ripple): add Ripple`, `fix(nebula): keep the rim anti-aliased`, `docs:`, `test:`, `chore:`.
- Small, focused pull requests. Say what you ran and what you didn't.

## Licence and attribution

mygoix is MIT licensed, and so is reacticx (© rit3zh). A port is an **independent reimplementation**: read the original's props, defaults and look, and write your own code. Do not paste reacticx source. Link the original component in the docs (`origin` in the registry) and in the package comment. If you couldn't read the source and matched only the documented props and the look, say that.

## Review

A maintainer looks for: does it match the original's look and props, do the checks pass, is the example runnable, are the docs true, and did the author say honestly what they ran. We would rather merge "this part is untested, here's why" than a confident claim that turns out wrong.
