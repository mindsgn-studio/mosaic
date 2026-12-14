import { Link, usePageTitle } from "../lib/router";
import { defaultValues, normalizeValues } from "../lib/props";
import { components } from "../registry";
import { MYGO_VERSION } from "../registry/site";
import type { ComponentDef } from "../registry/types";

function Thumb({ def, size, className }: { def: ComponentDef; size: number; className?: string }) {
  const values = normalizeValues(def, { ...defaultValues(def), ...def.thumbnailValues, size });
  const Preview = def.Preview;
  return <div className={className}><Preview values={values} /></div>;
}

export function Home() {
  usePageTitle("mygoix: native UI components for MyGo");
  const hero = components[0];
  return (
    <>
      <div className="hero">
        {hero && <Thumb def={hero} size={220} className="orbwrap" />}
        <div className="text">
          <h1>mygoix</h1>
          <p className="lead">
            Native UI components for <a href="https://mygo.run">MyGo</a>, ported from{" "}
            <a href="https://www.reacticx.com">reacticx</a>. Pure Go, drawn on the GPU, no webview.
          </p>
          <Link to="/installation" className="btn">Get started</Link>{" "}
          {hero && <Link to={`/components/${hero.slug}`} className="btn ghost">{hero.title}</Link>}
        </div>
      </div>

      <h2>What it is</h2>
      <p>
        reacticx is a library of React Native components you copy into your app. mygoix is the same idea for Go: components for
        MyGo's native UI that you import as a normal Go module. Shaders that were Skia in React Native are MyGo shaders here, so
        effects run on the GPU in a window of a few megabytes.
      </p>
      <p>Each component is one package with a small API: a <code>Props</code> struct, a <code>DefaultProps()</code> function and a function that builds the component into your view.</p>

      <h2>Components</h2>
      <div className="cards" data-testid="gallery">
        {components.map((c) => (
          <Link key={c.slug} to={`/components/${c.slug}`} className="card" data-testid={`card-${c.slug}`}>
            <Thumb def={c} size={150} className="thumb" />
            <div className="body"><b>{c.title}</b><span>{c.summary}</span></div>
          </Link>
        ))}
      </div>

      <h2>Status</h2>
      <div className="callout warn">
        mygoix targets MyGo <code>{MYGO_VERSION}</code>, which is itself a beta. Expect the API to move until both settle.
      </div>
    </>
  );
}
