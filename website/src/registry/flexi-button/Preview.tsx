import { useEffect, useState } from "react";
import type { PreviewProps } from "../types";
import { useReducedMotion } from "../../lib/useReducedMotion";

const num = (v: unknown, fallback: number): number => {
  const n = Number(v);
  return Number.isFinite(n) ? n : fallback;
};

export function FlexiButtonPreview({ values }: PreviewProps) {
  const collapsed = num(values.collapsedWidth, 40);
  const expandedWidth = num(values.expandedWidth, 120);
  const text = String(values.text ?? "Clear All");
  const background = String(values.backgroundColor);
  const speed = num(values.speed, 1);
  const paused = Boolean(values.paused);
  const reduce = useReducedMotion();
  const expandedProp = Boolean(values.expanded);
  const [expanded, setExpanded] = useState(expandedProp);
  useEffect(() => setExpanded(expandedProp), [expandedProp]);
  const duration = paused || reduce ? 0 : Math.round(320 / Math.max(speed, 0.01));
  const transition = duration === 0 ? "none" : `width ${duration}ms cubic-bezier(0.22, 1, 0.36, 1)`;

  return (
    <div
      style={{
        width: expandedWidth,
        height: 40,
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
      }}
    >
      <button
        type="button"
        aria-label={text}
        aria-pressed={expanded}
        data-testid="flexi-button-preview"
        data-expanded={expanded}
        onClick={() => setExpanded((v) => !v)}
        style={{
          position: "relative",
          width: expanded ? expandedWidth : collapsed,
          height: 40,
          borderRadius: 20,
          border: "none",
          padding: 0,
          overflow: "hidden",
          cursor: "pointer",
          background,
          transition,
        }}
      >
        <svg
          aria-hidden
          data-testid="flexi-icon"
          width="18"
          height="18"
          viewBox="0 0 18 18"
          style={{
            position: "absolute",
            left: "50%",
            top: "50%",
            transform: `translate(-50%, -50%) scale(${expanded ? 0.8 : 1})`,
            opacity: expanded ? 0 : 1,
            transition: duration === 0 ? "none" : `transform ${duration}ms, opacity ${duration}ms`,
          }}
        >
          <path
            d="M4.5 12.5 C4.5 11 5.5 10.5 5.5 7.5 C5.5 4.6 7 3 9 3 C11 3 12.5 4.6 12.5 7.5 C12.5 10.5 13.5 11 13.5 12.5 L14 13.5 L4 13.5 Z M8 15 C8.3 15.8 9.7 15.8 10 15 Z"
            fill="#ffffff"
          />
        </svg>
        <span
          style={{
            position: "absolute",
            inset: 0,
            display: "flex",
            alignItems: "center",
            justifyContent: "center",
            color: "#ffffff",
            fontSize: 14,
            fontWeight: 600,
            whiteSpace: "nowrap",
            opacity: expanded ? 1 : 0,
            transform: `scale(${expanded ? 1 : 0.8})`,
            transition: duration === 0 ? "none" : `transform ${duration}ms, opacity ${duration}ms`,
          }}
        >
          {text}
        </span>
      </button>
    </div>
  );
}
