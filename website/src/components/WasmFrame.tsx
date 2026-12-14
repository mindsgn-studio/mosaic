import { useEffect, useState } from "react";
import { demoBase, isWasmResponse } from "../lib/wasm";

type State = "checking" | "ready" | "missing";

/** The real component, built by MyGo to WebAssembly (scripts/build-demo.sh), when it has been built. */
export function WasmFrame({ slug, title }: { slug: string; title: string }) {
  const [state, setState] = useState<State>("checking");
  useEffect(() => {
    let live = true;
    fetch(`${demoBase(slug)}/app.wasm`, { method: "HEAD" })
      .then((res) => live && setState(isWasmResponse(res) ? "ready" : "missing"))
      .catch(() => live && setState("missing"));
    return () => {
      live = false;
    };
  }, [slug]);

  if (state === "checking") return <p className="note" role="status">Loading…</p>;
  if (state === "missing") {
    return (
      <div className="note" data-testid="wasm-missing">
        <b>The MyGo build isn't here yet.</b>
        <br />
        From the repo root run <code>sh scripts/build-demo.sh {slug}</code>, then reload this page. It compiles{" "}
        <code>examples/{slug}</code> to WebAssembly into <code>website/public/demo/{slug}/</code>.
      </div>
    );
  }
  return <iframe src={`${demoBase(slug)}/index.html`} title={`${title}, built with MyGo`} data-testid="wasm-frame" />;
}
