import { CodeBlock } from "../components/CodeBlock";
import { Playground } from "../components/Playground";
import { PropsTable } from "../components/PropsTable";
import { goImport } from "../lib/goSnippet";
import { Link, usePageTitle } from "../lib/router";
import { MODULE_PATH } from "../registry/site";
import type { ComponentDef } from "../registry/types";

export function ComponentPage({ def }: { def: ComponentDef }) {
  usePageTitle(`${def.title} · mosaic`);
  const staticUsage = `import "${goImport(def)}"

func view() {
	p := ${def.goPackage}.DefaultProps() // start here: the zero Props is not the default look
	${def.goPackage}.${def.goFunc}(p)
}`;
  return (
    <>
      <h1>{def.title}</h1>
      <p className="lead">
        {def.summary} A port of <a href={def.origin.url}>{def.origin.name}</a>.
      </p>

      <Playground def={def} />

      <h2>Installation</h2>
      <CodeBlock code={`go get ${MODULE_PATH}@latest`} />
      <p>See <Link to="/installation">Installation</Link> for the requirements.</p>

      <h2>Usage</h2>
      <CodeBlock code={staticUsage} />
      <p>
        <code>{def.goFunc}</code> builds into the view being built, like <code>ui.Text</code>, and returns nothing: wrap it in a{" "}
        <code>ui.Row()</code> or <code>ui.Column()</code> to position it.
      </p>
      {def.usage.map((u) => (
        <section key={u.title}>
          <h3>{u.title}</h3>
          {u.description && <p>{u.description}</p>}
          <CodeBlock code={u.code} />
        </section>
      ))}

      <h2>Props</h2>
      <p>
        Same names and meaning as the reacticx component. A value outside its range is clamped and a bad colour falls back to the
        default.
      </p>
      <PropsTable props={def.props} />

      {def.notes.length > 0 && (
        <>
          <h2>Notes</h2>
          <ul>
            {def.notes.map((n) => <li key={n.title}><b>{n.title}.</b> {n.body}</li>)}
          </ul>
        </>
      )}
    </>
  );
}
