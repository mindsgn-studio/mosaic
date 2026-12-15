import { CodeBlock } from "../components/CodeBlock";
import { Link, usePageTitle } from "../lib/router";
import { GO_VERSION, MODULE_PATH, MYGO_VERSION } from "../registry/site";

const APP = `package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"${MODULE_PATH}/nebula"
)

func view() {
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
	).Children(func() {
		p := nebula.DefaultProps()
		p.Size = 260
		nebula.Orb(p)
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Orb", Content: ui.View(view)})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}`;

export function Installation() {
  usePageTitle("Installation · mosaic");
  return (
    <>
      <h1>Installation</h1>
      <p className="lead">mosaic is a Go module. There is no CLI and no generated code: you import the packages you want.</p>

      <h2>Requirements</h2>
      <ul>
        <li><b>Go {GO_VERSION} or later</b>, which is MyGo's requirement.</li>
        <li>A MyGo app of native UI. mosaic targets <b>MyGo {MYGO_VERSION}</b> on macOS, Windows or Linux.</li>
      </ul>

      <h2>1. Start a native MyGo app</h2>
      <p>Skip this if you already have one.</p>
      <CodeBlock code={`go run github.com/egoist/mygo/cmd/mygo@${MYGO_VERSION} init -template native my-app\ncd my-app`} />

      <h2>2. Add mosaic</h2>
      <CodeBlock code={`go get ${MODULE_PATH}@latest`} />
      <div className="callout">
        The module path <code>{MODULE_PATH}</code> is a placeholder until the repository is published. To use a local copy
        meanwhile, add a <code>replace</code> line to your <code>go.mod</code>:
        <CodeBlock code={`replace ${MODULE_PATH} => ../mosaic`} />
      </div>

      <h2>3. Use a component</h2>
      <p>Import the component's package and build it inside any view, as you would <code>ui.Text</code>.</p>
      <CodeBlock code={APP} />
      <CodeBlock code={"go mod tidy\ngo run ."} />

      <h2>Run the demos from the repo</h2>
      <CodeBlock code={"go mod tidy\ngo run ./examples/nebula-orb"} />

      <h2>In a browser</h2>
      <p>
        MyGo compiles native UI to WebAssembly and draws it with WebGL 2, so a mosaic component runs in a page unchanged. This
        site uses that for the <b>MyGo (WebAssembly)</b> tab on each component's page; <code>sh scripts/build-demo.sh --all</code> builds them.
      </p>

      <h2>Updating</h2>
      <CodeBlock code={`go get -u ${MODULE_PATH}\ngo mod tidy`} />

      <h2>Using an AI agent?</h2>
      <p>
        See <Link to="/skills">Skills</Link> for the step-by-step procedures an agent can follow, and how to install them.
      </p>
    </>
  );
}
