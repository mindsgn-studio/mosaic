import { useEffect, useState } from "react";
import type { PreviewProps } from "../types";
import { useReducedMotion } from "../../lib/useReducedMotion";

const SUN_RAYS = [
  [12.5, 4.9, 12.5, 1.7],
  [12.5, 20.1, 12.5, 23.3],
  [4.9, 12.5, 1.7, 12.5],
  [20.1, 12.5, 23.3, 12.5],
  [7.13, 7.13, 4.87, 4.87],
  [17.87, 17.87, 20.13, 20.13],
  [4.87, 17.87, 7.13, 20.13],
  [20.13, 4.87, 17.87, 7.13],
];

// A crescent in a 25 by 25 box, matching the Go's crescent helper.
const MOON_PATH =
  "M14 4 C3.5 4.5 3 12.5 3 12.5 C3 17.5 8.5 20.5 14 21 C19.5 16.5 21.5 14.5 20.5 8.5 C20 5.5 17.5 5 14 4 Z";

export function AnimatedThemeTogglePreview({ values }: PreviewProps) {
  const darkProp = Boolean(values.isDark);
  const [dark, setDark] = useState(darkProp);
  const reduce = useReducedMotion();
  useEffect(() => setDark(darkProp), [darkProp]);

  const size = Number(values.size);
  const duration = Number(values.duration);
  const color = String(values.color);
  const stroke = Number(values.strokeWidth);
  const progress = dark ? 1 : 0;
  const sunScale = 1 - progress;
  const moonScale = progress;
  const sunLength = sunScale <= 0.6 ? 0 : (sunScale - 0.6) / 0.4;
  const moonLength = moonScale <= 0.6 ? 0 : (moonScale - 0.6) / 0.4;
  const transition = reduce ? "none" : `transform ${duration}ms ease-in-out, opacity ${duration}ms ease-in-out, stroke-dashoffset ${duration}ms ease-in-out`;

  return (
    <button
      type="button"
      aria-label="Theme toggle"
      aria-pressed={dark}
      data-testid="theme-toggle"
      data-dark={dark}
      onClick={() => setDark((v) => !v)}
      style={{
        width: size,
        height: size,
        padding: 0,
        border: "none",
        background: "transparent",
        cursor: "pointer",
        display: "inline-flex",
      }}
    >
      <svg width={size} height={size} viewBox="0 0 25 25" fill="none" data-testid="theme-toggle-svg">
        <g
          data-testid="sun"
          style={{
            transformOrigin: "12.5px 12.5px",
            transform: `scale(${sunScale})`,
            transition,
          }}
        >
          <circle
            cx={12.5}
            cy={12.5}
            r={5}
            stroke={color}
            strokeWidth={stroke}
            strokeDasharray={Math.PI * 10}
            strokeDashoffset={Math.PI * 10 * (1 - sunLength)}
            style={{ transition }}
          />
          {SUN_RAYS.map(([x1, y1, x2, y2], i) => (
            <line
              key={i}
              x1={x1}
              y1={y1}
              x2={x2}
              y2={y2}
              stroke={color}
              strokeWidth={stroke}
              strokeLinecap="round"
              strokeDasharray={4}
              strokeDashoffset={4 * (1 - sunLength)}
              style={{ transition }}
            />
          ))}
        </g>
        <g
          data-testid="moon"
          style={{
            transformOrigin: "12.5px 12.5px",
            transform: `scale(${moonScale})`,
            transition,
          }}
        >
          <path
            d={MOON_PATH}
            stroke={color}
            strokeWidth={stroke}
            strokeLinejoin="round"
            pathLength={1}
            strokeDasharray={1}
            strokeDashoffset={1 - moonLength}
            style={{ transition }}
          />
        </g>
      </svg>
    </button>
  );
}
