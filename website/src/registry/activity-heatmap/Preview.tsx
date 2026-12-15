import type { PreviewProps } from "../types";

// The browser rendering of the Activity Heatmap: the same grid, shades,
// figures and legend as the Go component, drawn as SVG. It is a port of the
// component's maths, not the component: the WebAssembly tab runs the real one.
// Keep the constants in step with activityheatmap/activityheatmapconf.

const DAY_MS = 86_400_000;
const DEFAULT_GROUND = "#f3f2ee";
const TEXT = "#141414";
const SECONDARY = "#5c5a56";

function startOfDay(d: Date): Date {
  return new Date(d.getFullYear(), d.getMonth(), d.getDate());
}

function addDays(d: Date, n: number): Date {
  return new Date(d.getFullYear(), d.getMonth(), d.getDate() + n);
}

/** Whole days from a to b, both at midnight: noon avoids DST's missing hours. */
function daysBetween(a: Date, b: Date): number {
  const noon = (d: Date) => new Date(d.getFullYear(), d.getMonth(), d.getDate(), 12);
  return Math.round((noon(b).getTime() - noon(a).getTime()) / DAY_MS);
}

function parseHex(hex: string): [number, number, number] {
  const h = hex.replace("#", "");
  const full = h.length === 3 ? h.split("").map((c) => c + c).join("") : h.slice(0, 6);
  const n = parseInt(full, 16);
  return [(n >> 16) & 255, (n >> 8) & 255, n & 255];
}

function mix(a: string, b: string, t: number): string {
  const [ar, ag, ab] = parseHex(a);
  const [br, bg, bb] = parseHex(b);
  const to = (x: number, y: number) => Math.round(x + (y - x) * t).toString(16).padStart(2, "0");
  return `#${to(ar, br)}${to(ag, bg)}${to(ab, bb)}`;
}

/** A deterministic half year of practice minutes: bursts, a week off, a long run. */
function sample(): Map<number, number> {
  const out = new Map<number, number>();
  let seed = 0x9e3779b9;
  const random = () => {
    seed = (seed * 1664525 + 1013904223) >>> 0;
    return seed / 2 ** 32;
  };
  for (let back = 0; back < 140; back++) {
    const r = random();
    const weekend = back % 7 === 0 || back % 7 === 6;
    let active: boolean;
    if (back === 0 || back <= 11 || (back >= 48 && back <= 78)) active = true;
    else if (back === 12 || (back >= 41 && back <= 47) || back === 79) active = false;
    else if (back <= 40) active = r > (weekend ? 0.45 : 0.18);
    else active = r > (weekend ? 0.7 : 0.45);
    if (active) out.set(back, Math.round((back > 80 ? 15 : 25) + r * 70));
  }
  out.set(0, 35);
  return out;
}

const SAMPLES = sample();

function quantile(sorted: number[], p: number): number {
  const pos = (sorted.length - 1) * p;
  const low = Math.floor(pos);
  const high = Math.min(low + 1, sorted.length - 1);
  return sorted[low] + (sorted[high] - sorted[low]) * (pos - low);
}

export function ActivityHeatmapPreview({ values }: PreviewProps) {
  const weeks = Math.max(1, Math.round(Number(values.weeks)));
  const gap = Number(values.cellSpacing);
  const minCell = Number(values.minCellSize);
  const maxCell = Number(values.maxCellSize);
  const radius = Math.min(Number(values.cellRadius), maxCell / 2);
  const accent = String(values.accent);
  const ground = String(values.ground) || DEFAULT_GROUND;
  const summary = Boolean(values.showsSummary);
  const legend = Boolean(values.showsLegend);
  const widthProp = Number(values.width);

  const pad = 16;
  const labelW = 28;
  const headerH = 18;

  const today = startOfDay(new Date());
  const back = today.getDay(); // Sunday first
  const start = addDays(today, -(back + (weeks - 1) * 7));
  const total = weeks * 7;
  const days = Array.from({ length: total }, (_, i) => addDays(start, i));
  let lastIndex = -1;
  for (let i = total - 1; i >= 0; i--) {
    if (days[i].getTime() <= today.getTime()) {
      lastIndex = i;
      break;
    }
  }
  const valuesByIndex = days.map((d) => (lastIndex >= 0 && d <= today ? SAMPLES.get(daysBetween(d, today)) ?? 0 : 0));
  const shown = valuesByIndex.slice(0, Math.max(lastIndex + 1, 0));

  let cuts: number[] = [];
  let top = 0;
  const positive = shown.filter((v) => v > 0).sort((a, b) => a - b);
  if (positive.length > 0) {
    top = positive[positive.length - 1];
    cuts = [0.25, 0.5, 0.75].map((q) => quantile(positive, q));
  }
  const step = (v: number): number => {
    if (!(v > 0)) return 0;
    if (cuts.length !== 3 || v >= top) return 4;
    if (v <= cuts[0]) return 1;
    if (v <= cuts[1]) return 2;
    return v <= cuts[2] ? 3 : 4;
  };
  const levels = shown.map(step);

  let active = 0;
  let run = 0;
  let longest = 0;
  for (const v of shown) {
    if (v > 0) {
      active++;
      run++;
      longest = Math.max(longest, run);
    } else run = 0;
  }
  let current = 0;
  for (let back = valuesByIndex[lastIndex] > 0 ? 0 : 1; back < 140; back++) {
    if ((SAMPLES.get(back) ?? 0) > 0) current++;
    else break;
  }

  let cell = maxCell;
  if (widthProp > 0) {
    const fit = (widthProp - 2 * pad - labelW - gap * (weeks - 1)) / weeks;
    cell = Math.floor(Math.min(Math.max(fit, minCell), maxCell) * 2) / 2;
  }
  const stride = cell + gap;
  const gridW = weeks * stride - gap;
  const gridH = 7 * stride - gap;
  const summaryH = summary ? 68 : 0;
  const legendH = legend ? 24 : 0;
  const gridX = pad + labelW;
  const gridY = pad + headerH + (summary ? summaryH + 14 : 0);
  const width = widthP(widthProp, pad, labelW, gridW);
  const height = gridY + gridH + pad + (legend ? 10 + legendH : 0);

  const fill = (level: number): string => {
    if (level <= 0) return mix(ground, TEXT, 0.08);
    if (level >= 4) return accent;
    return mix(ground, accent, [0.2, 0.4, 0.6][level - 1]);
  };

  const monthLabels: { column: number; text: string }[] = [];
  if (lastIndex >= 0) {
    for (let col = 0; col < weeks; col++) {
      for (let row = 0; row < 7; row++) {
        const i = col * 7 + row;
        if (i > lastIndex) break;
        if (days[i].getDate() === 1) {
          monthLabels.push({ column: col, text: days[i].toLocaleString("en-US", { month: "short" }) });
          break;
        }
      }
    }
    if (monthLabels.length === 0 || monthLabels[0].column !== 0) {
      monthLabels.unshift({ column: 0, text: days[0].toLocaleString("en-US", { month: "short" }) });
    }
  }

  const selected = lastIndex >= 0 ? lastIndex : -1;
  const selCol = Math.floor(selected / 7);
  const selRow = selected % 7;
  const selX = gridX + selCol * stride;
  const selY = gridY + selRow * stride;
  const selValue = selected >= 0 ? valuesByIndex[selected] : 0;
  const calloutW = 118;
  const calloutH = 58;
  const calloutX = Math.min(Math.max(selX + cell / 2 - calloutW / 2, 4), width - calloutW - 4);
  // Above the day, or below it near the top; never over the summary.
  const calloutY = Math.min(Math.max(selY - calloutH - 6 < gridY ? selY + cell + 6 : selY - calloutH - 6, gridY), height - calloutH - 4);

  return (
    <svg
      role="img"
      aria-label="Activity Heatmap"
      data-testid="preview"
      viewBox={`0 0 ${width} ${height}`}
      width={width}
      height={height}
      style={{ maxWidth: "100%", height: "auto" }}
    >
      {summary && (
        <g>
          <rect x={pad} y={pad} width={118} height={24} rx={12} fill="#ececea" />
          <circle cx={pad + 15} cy={pad + 12} r={4} fill={accent} />
          <text x={pad + 25} y={pad + 16} fontSize={12} fontWeight={600} fill={SECONDARY}>
            Current streak
          </text>
          <text x={pad} y={pad + 24 + 6 + 27} fontSize={34} fontWeight={600} fill={TEXT}>
            {current}
          </text>
          <text x={pad + 22 + String(current).length * 20} y={pad + 24 + 6 + 38} fontSize={13} fontWeight={600} fill={SECONDARY}>
            {current === 1 ? "day" : "days"}
          </text>
          <text x={width - pad} y={pad + 24 + 6 + 18} textAnchor="end" fontSize={18} fontWeight={600} fill={TEXT}>
            {active}
          </text>
          <text x={width - pad} y={pad + 24 + 6 + 38} textAnchor="end" fontSize={11} fontWeight={600} fill={SECONDARY}>
            Active
          </text>
          <line x1={width - pad - 44} y1={pad + 30} x2={width - pad - 44} y2={pad + 62} stroke={SECONDARY} strokeOpacity={0.25} />
          <text x={width - pad - 58} y={pad + 24 + 6 + 18} textAnchor="end" fontSize={18} fontWeight={600} fill={TEXT}>
            {Math.max(longest, current)}
          </text>
          <text x={width - pad - 58} y={pad + 24 + 6 + 38} textAnchor="end" fontSize={11} fontWeight={600} fill={SECONDARY}>
            Longest
          </text>
        </g>
      )}

      {monthLabels.map((m) => (
        <text
          key={`${m.column}-${m.text}`}
          x={gridX + m.column * stride}
          y={pad + (summary ? summaryH + 14 : 0) + 12}
          fontSize={10}
          fontWeight={600}
          fill={SECONDARY}
        >
          {m.text}
        </text>
      ))}

      {[1, 3, 5].map((row) => (
        <text
          key={row}
          x={gridX - 7}
          y={gridY + row * stride + cell / 2 + 3.5}
          textAnchor="end"
          fontSize={10}
          fontWeight={600}
          fill={SECONDARY}
        >
          {["Mon", "Wed", "Fri"][[1, 3, 5].indexOf(row)]}
        </text>
      ))}

      {Array.from({ length: Math.max(lastIndex + 1, 0) }, (_, i) => {
        const x = gridX + (i >> 3) * stride;
        const y = gridY + (i % 7) * stride;
        return <rect key={i} x={x} y={y} width={cell} height={cell} rx={radius} fill={fill(levels[i] ?? 0)} />;
      })}

      {lastIndex >= 0 && (
        <rect
          x={gridX + (lastIndex >> 3) * stride + 0.75}
          y={gridY + (lastIndex % 7) * stride + 0.75}
          width={cell - 1.5}
          height={cell - 1.5}
          rx={Math.max(radius - 0.75, 0)}
          fill="none"
          stroke={TEXT}
          strokeWidth={1.5}
        />
      )}

      {legend && (
        <g>
          <rect x={width - pad - 168} y={height - pad - legendH} width={168} height={legendH} rx={12} fill="#ececea" />
          <text x={width - pad - 157} y={height - pad - legendH + 16} fontSize={11} fontWeight={600} fill={SECONDARY}>
            Less
          </text>
          {[0, 1, 2, 3, 4].map((step) => (
            <rect
              key={step}
              x={width - pad - 128 + step * 14}
              y={height - pad - legendH + 6.5}
              width={11}
              height={11}
              rx={2.5}
              fill={fill(step)}
            />
          ))}
          <text x={width - pad - 47} y={height - pad - legendH + 16} fontSize={11} fontWeight={600} fill={SECONDARY}>
            More
          </text>
        </g>
      )}

      {selected >= 0 && (
        <g>
          <rect x={selX - 1.5} y={selY - 1.5} width={cell + 3} height={cell + 3} rx={radius + 1.5} fill={fill(levels[selected] ?? 0)} />
          <rect x={calloutX} y={calloutY} width={calloutW} height={calloutH} rx={12} fill="#ffffff" stroke="#00000014" />
          <text x={calloutX + 10} y={calloutY + 19} fontSize={11} fontWeight={600} fill={SECONDARY}>
            Today
          </text>
          <rect x={calloutX + 10} y={calloutY + 30} width={10} height={10} rx={3} fill={fill(levels[selected] ?? 0)} />
          <text x={calloutX + 25} y={calloutY + 40} fontSize={15} fontWeight={600} fill={TEXT}>
            {selValue > 0 ? Math.round(selValue) : "No activity"}
          </text>
        </g>
      )}
    </svg>
  );
}

function widthP(widthProp: number, pad: number, labelW: number, gridW: number): number {
  return widthProp > 0 ? widthProp : 2 * pad + labelW + gridW;
}
