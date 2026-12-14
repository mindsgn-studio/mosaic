---
name: verify-changes
description: Run the right checks for what you changed and report honestly what ran and what did not. Use before saying any change is done, opening a PR, or answering "does it work?".
---

# Verify before you say it's done

## 1. Run what matches what you changed

| You changed | Run | It proves |
| --- | --- | --- |
| Go code | `gofmt -l .` (prints nothing), `go vet ./...`, `go test ./...` | formatted, type-checks, pure logic works |
| An example or a component's drawing | `GOOS=js GOARCH=wasm go build -o /dev/null ./examples/<slug>` and `go run ./examples/<slug>` | it compiles for the browser, and you looked at it in a window |
| Props, defaults or ranges (Go or website) | `cd website && npm test` | the Go and the registry agree (drift tests) |
| Website code | `cd website && npm run typecheck && npm test` | strict types, units, server-rendered pages |
| Anything a visitor sees | `cd website && npm run e2e` | real Chromium: it draws, animates, pauses, navigates, copies, falls back |
| `tools/` | `node --test "tools/*.test.mjs"` | the scaffolder |
| Not sure | `make check` | everything CI runs |

## 2. Look at it

Tests pass on a broken-looking orb. Open the example and the page. Compare with the reacticx original. Check dark mode, a narrow window, and reduced motion.

## 3. Report exactly

Say what you ran, what passed, and what you could not run, with the reason. Examples of honest wording:

- "`go test ./...` and `npm test` pass. I could not run the example: no display. Unverified: the look in a MyGo window."
- "Type-checked and unit-tested; `npm install` failed (no network), so the Vite build and Playwright did not run."

Never write "compiled", "tested", "works" or "verified" for something you didn't run. If a check fails, say so and say what you did about it. Don't edit a test to make it pass unless the test was wrong, and then say why.

## 4. Make failures real

A check that can't fail proves nothing. When you add a test, break the thing it guards on purpose once and watch it fail, then restore it.
