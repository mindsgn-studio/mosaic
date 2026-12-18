import { useId, useState } from "react";
import { formatNumber, goSnippet } from "../lib/goSnippet";
import { defaultValues, normalizeValues } from "../lib/props";
import type { ComponentDef, PropDef, PropValues } from "../registry/types";
import { CodeBlock } from "./CodeBlock";
import { WasmFrame } from "./WasmFrame";

function Control({ p, values, set }: { p: PropDef; values: PropValues; set: (key: string, v: number | string | boolean) => void }) {
  const id = useId();
  const v = values[p.key];
  if (p.kind === "number") {
    return (
      <div className="ctl">
        <label htmlFor={id}>{p.label} <b>{formatNumber(Number(v))}</b></label>
        <input
          id={id} type="range" data-testid={`control-${p.key}`}
          min={p.slider.min} max={p.slider.max} step={p.slider.step} value={Number(v)}
          onChange={(e) => set(p.key, Number(e.target.value))}
        />
      </div>
    );
  }
  if (p.kind === "boolean") {
    return (
      <div className="ctl">
        <label htmlFor={id}>
          <span><input id={id} type="checkbox" data-testid={`control-${p.key}`} checked={Boolean(v)} onChange={(e) => set(p.key, e.target.checked)} /> {p.label}</span>
        </label>
      </div>
    );
  }
  if (p.kind === "text") {
    if (p.options) {
      return (
        <div className="ctl">
          <label htmlFor={id}>{p.label}</label>
          <select id={id} data-testid={`control-${p.key}`} value={String(v)} onChange={(e) => set(p.key, e.target.value)}>
            {p.options.map((o) => <option key={o} value={o}>{o}</option>)}
          </select>
        </div>
      );
    }
    return (
      <div className="ctl">
        <label htmlFor={id}>{p.label}</label>
        <input
          id={id} type="text" data-testid={`control-${p.key}`} value={String(v)}
          placeholder={p.placeholder} onChange={(e) => set(p.key, e.target.value)}
        />
      </div>
    );
  }
  const auto = Boolean(p.optional) && v === "";
  return (
    <div className="ctl">
      <label htmlFor={id}>{p.label}</label>
      <div className="swatches">
        {p.swatches?.map((s) => (
          <button
            key={s.value} type="button" className="sw" aria-label={s.label} title={s.label}
            data-testid={`swatch-${p.key}-${s.label.toLowerCase()}`}
            style={{ background: s.value }} onClick={() => set(p.key, s.value)}
          />
        ))}
        <input
          id={id} type="color" data-testid={`control-${p.key}`}
          value={auto ? "#ffffff" : String(v)} onChange={(e) => set(p.key, e.target.value)}
        />
        {p.optional && (
          <label className="inline">
            <input
              type="checkbox" data-testid={`auto-${p.key}`} checked={auto}
              onChange={(e) => set(p.key, e.target.checked ? "" : "#ffffff")}
            /> auto
          </label>
        )}
      </div>
    </div>
  );
}

export function Playground({ def }: { def: ComponentDef }) {
  const initial = (): PropValues => normalizeValues(def, { ...defaultValues(def), ...def.playgroundValues });
  const [values, setValues] = useState<PropValues>(initial);
  const [tab, setTab] = useState<"webgl" | "wasm">("webgl");
  const set = (key: string, v: number | string | boolean) =>
    setValues((cur) => normalizeValues(def, { ...cur, [key]: v }));
  const Preview = def.Preview;

  return (
    <section aria-label="Playground">
      <div className="tabs" role="tablist" aria-label="Preview">
        <button className="tab" role="tab" id="tab-webgl" aria-selected={tab === "webgl"} aria-controls="pane-webgl" onClick={() => setTab("webgl")}>
          WebGL preview
        </button>
        <button className="tab" role="tab" id="tab-wasm" aria-selected={tab === "wasm"} aria-controls="pane-wasm" onClick={() => setTab("wasm")}>
          MyGo (WebAssembly)
        </button>
      </div>
      <div className="stage">
        {tab === "webgl" ? (
          <div role="tabpanel" id="pane-webgl" aria-labelledby="tab-webgl"><Preview values={values} /></div>
        ) : (
          <div role="tabpanel" id="pane-wasm" aria-labelledby="tab-wasm" className="fill"><WasmFrame slug={def.slug} title={def.title} /></div>
        )}
      </div>
      <p className="hint">
        The <b>WebGL preview</b> runs the same shader maths as the component in the browser, so you can play with the props here.
        The <b>MyGo (WebAssembly)</b> tab runs the real component, compiled by MyGo.
      </p>
      {tab === "webgl" && (
        <>
          <div className="controls" data-testid="controls">
            {def.props.map((p) => <Control key={p.key} p={p} values={values} set={set} />)}
            <div className="ctl">
              <button type="button" className="tab reset" data-testid="reset" onClick={() => setValues(initial())}>Reset</button>
            </div>
          </div>
          <p className="after-controls">The Go for what you see:</p>
          <CodeBlock code={goSnippet(def, values)} testId="snippet" />
        </>
      )}
    </section>
  );
}
