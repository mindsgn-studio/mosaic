#!/usr/bin/env sh
# Builds the real MyGo build of a component for browsers. MyGo compiles native
# UI to WebAssembly and draws it with WebGL 2, so examples/<slug> runs in a page
# unchanged. The result goes in website/public/demo/<slug>/, which the
# "MyGo (WebAssembly)" tab on the component's page loads.
#
#   sh scripts/build-demo.sh nebula-orb     one component
#   sh scripts/build-demo.sh --all          every directory in examples/
#
# Needs Go 1.27.3 or later and the project's dependencies (go mod tidy).
set -eu
cd "$(dirname "$0")/.."

usage() {
  echo "usage: sh scripts/build-demo.sh <slug> | --all" >&2
  exit 2
}

build_one() {
  slug="$1"
  if [ ! -f "examples/$slug/main.go" ]; then
    echo "error: examples/$slug/main.go not found" >&2
    exit 1
  fi
  out="website/public/demo/$slug"
  mkdir -p "$out"

  echo "Compiling examples/$slug to WebAssembly..."
  GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o "$out/app.wasm" "./examples/$slug"

  # Go's loader of WebAssembly: lib/wasm since Go 1.24, misc/wasm before.
  goroot="$(go env GOROOT)"
  if [ -f "$goroot/lib/wasm/wasm_exec.js" ]; then
    cp "$goroot/lib/wasm/wasm_exec.js" "$out/wasm_exec.js"
  else
    cp "$goroot/misc/wasm/wasm_exec.js" "$out/wasm_exec.js"
  fi

  cat > "$out/index.html" <<'HTML'
<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width,initial-scale=1">
    <title>MyGo demo</title>
    <style>html,body{margin:0;height:100%;overflow:hidden}</style>
    <script src="wasm_exec.js"></script>
    <script>
      const go = new Go();
      WebAssembly.instantiateStreaming(fetch("app.wasm"), go.importObject)
        .then((r) => go.run(r.instance));
    </script>
  </head>
  <body></body>
</html>
HTML

  echo "Built $out ($(du -h "$out/app.wasm" | cut -f1) of WebAssembly)."
}

[ $# -eq 1 ] || usage
if [ "$1" = "--all" ]; then
  for dir in examples/*/; do
    build_one "$(basename "$dir")"
  done
else
  build_one "$1"
fi
echo "Preview the site:  cd website && npm run preview"
