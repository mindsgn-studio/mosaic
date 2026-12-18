import { useEffect, useState } from "react";
import type { PreviewProps } from "../types";
import { useReducedMotion } from "../../lib/useReducedMotion";

const HEIGHT = 50;
const PADDING = 15;
const ICON = 24;
const LABEL_GAP = 8;

function labelsOf(values: PreviewProps["values"]): string[] {
  return [0, 1, 2, 3]
    .map((i) => String(values[`label${i}`] ?? ""))
    .filter((s) => s !== "");
}

export function AnimatedChipPreview({ values }: PreviewProps) {
  const chips = labelsOf(values);
  const selectedProp = Math.min(Math.max(Math.round(Number(values.selected)), 0), Math.max(chips.length - 1, 0));
  const [selected, setSelected] = useState(selectedProp);
  const reduce = useReducedMotion();
  useEffect(() => setSelected(selectedProp), [selectedProp]);

  const gap = Number(values.gap);
  const active = String(values.activeColor);
  const inactive = String(values.inactiveColor);
  const ink = String(values.labelColor);

  return (
    <div
      role="tablist"
      aria-label="Animated Chips"
      data-testid="animated-chip-preview"
      style={{ display: "flex", alignItems: "center", gap, height: HEIGHT, padding: 8 }}
    >
      {chips.map((label, i) => {
        const on = i === selected;
        const width = on ? 54 + LABEL_GAP + label.length * 8.5 : 54;
        return (
          <button
            key={i}
            type="button"
            role="tab"
            aria-selected={on}
            aria-pressed={on}
            data-testid={`chip-${i}`}
            data-selected={on}
            onClick={() => setSelected(i)}
            style={{
              position: "relative",
              height: HEIGHT,
              width,
              flex: "0 0 auto",
              borderRadius: HEIGHT / 2,
              border: "none",
              padding: 0,
              overflow: "hidden",
              cursor: "pointer",
              backgroundColor: on ? active : inactive,
              transition: reduce ? "none" : "width 320ms cubic-bezier(0.22, 1, 0.36, 1), background-color 320ms",
            }}
          >
            <span
              style={{
                position: "absolute",
                left: PADDING + (ICON - 10) / 2,
                top: (HEIGHT - 10) / 2,
                width: 10,
                height: 10,
                borderRadius: "50%",
                background: ink,
                opacity: 0.35 + (on ? 0.65 : 0),
              }}
            />
            <span
              style={{
                position: "absolute",
                left: PADDING + ICON + LABEL_GAP - (on ? 0 : 12),
                top: 0,
                height: HEIGHT,
                display: "flex",
                alignItems: "center",
                whiteSpace: "nowrap",
                color: ink,
                fontSize: 15,
                fontWeight: 600,
                opacity: on ? 1 : 0,
                transition: reduce ? "none" : "opacity 200ms, left 320ms cubic-bezier(0.22, 1, 0.36, 1)",
              }}
            >
              {label}
            </span>
          </button>
        );
      })}
    </div>
  );
}
