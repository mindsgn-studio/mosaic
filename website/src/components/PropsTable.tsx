import { formatNumber } from "../lib/goSnippet";
import type { PropDef } from "../registry/types";

function defaultText(p: PropDef): string {
  if (p.kind === "number") return formatNumber(p.default);
  if (p.kind === "color" || p.kind === "text") return JSON.stringify(p.default);
  return String(p.default);
}

function rangeText(p: PropDef): string {
  return p.kind === "number" ? `${formatNumber(p.range[0])} to ${formatNumber(p.range[1])}` : "";
}

export function PropsTable({ props }: { props: PropDef[] }) {
  return (
    <div className="scroll-x">
      <table data-testid="props-table">
        <thead>
          <tr><th>Prop</th><th>Type</th><th>Default</th><th>Description</th></tr>
        </thead>
        <tbody>
          {props.map((p) => (
            <tr key={p.key}>
              <td><code>{p.goField}</code></td>
              <td><code>{p.kind === "number" ? p.goType : p.kind === "color" || p.kind === "text" ? "string" : "bool"}</code></td>
              <td><code>{defaultText(p)}</code></td>
              <td>
                {p.description}
                {rangeText(p) && <> Range: {rangeText(p)}.</>}
                {p.kind === "number" && p.note && <> {p.note}</>}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
