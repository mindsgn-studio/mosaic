import { useEffect, useId, useRef, useState } from "react";
import type { PreviewProps } from "../types";
import { useReducedMotion } from "../../lib/useReducedMotion";

const num = (v: unknown, fallback: number): number => {
  const n = Number(v);
  return Number.isFinite(n) ? n : fallback;
};
const clamp = (v: number, lo: number, hi: number): number => Math.min(Math.max(v, lo), hi);
const interp = (t: number, pts: number[], vals: number[]): number => {
  if (t <= pts[0]) return vals[0];
  for (let i = 1; i < pts.length; i++) {
    if (t <= pts[i]) {
      const f = (t - pts[i - 1]) / (pts[i] - pts[i - 1]);
      return vals[i - 1] + (vals[i] - vals[i - 1]) * f;
    }
  }
  return vals[vals.length - 1];
};

export function GooeySwitchPreview({ values }: PreviewProps) {
  const size = num(values.size, 200);
  const inactiveColor = String(values.inactiveColor);
  const activeColor = String(values.activeColor);
  const trackColor = String(values.trackColor);
  const iconTint = String(values.iconTint);
  const threshold = clamp(num(values.toggleThreshold, 0.5), 0, 1);
  const disabled = Boolean(values.isDisabled);
  const showIcons = Boolean(values.showIcons);
  const gooey = num(values.gooey, 35);
  const stretchX = num(values.stretchX, 1.18);
  const squishY = num(values.squishY, 0.88);
  const sideBlobScale = num(values.sideBlobScale, 0.82);
  const connectorShow = Boolean(values.connectorShow);
  const connectorHeight = num(values.connectorHeight, 0.35);
  const connectorOffset = num(values.connectorOffset, 0);
  const speed = num(values.speed, 1);
  const paused = Boolean(values.paused);
  const reduce = useReducedMotion();
  const filterId = useId().replace(/:/g, "");

  const activeProp = Boolean(values.active);
  const [active, setActive] = useState(activeProp);
  const [progress, setProgress] = useState(activeProp ? 1 : 0);
  const [dragging, setDragging] = useState(false);
  const progressRef = useRef(progress);
  const velRef = useRef(0);
  const targetRef = useRef(activeProp ? 1 : 0);
  const dragRef = useRef({ startX: 0, startProgress: 0, lastX: 0, lastTime: 0, velocity: 0, moved: false, active: false });
  const activeRef = useRef(active);
  activeRef.current = active;

  const prevActiveProp = useRef(activeProp);
  useEffect(() => {
    if (activeProp !== prevActiveProp.current) {
      prevActiveProp.current = activeProp;
      if (!dragging) {
        setActive(activeProp);
        targetRef.current = activeProp ? 1 : 0;
      }
    }
  }, [activeProp, dragging]);

  useEffect(() => {
    if (dragging) return;
    if (reduce) {
      progressRef.current = targetRef.current;
      setProgress(targetRef.current);
      return;
    }
    if (paused) return;
    let raf = 0;
    let last = performance.now();
    const tick = (now: number) => {
      const dt = Math.min((now - last) / 1000, 1 / 30) * speed;
      last = now;
      let pos = progressRef.current;
      let vel = velRef.current;
      const target = targetRef.current;
      const steps = Math.max(1, Math.ceil(dt / (1 / 120)));
      const h = dt / steps;
      for (let i = 0; i < steps; i++) {
        const a = (-120 * (pos - target) - 15 * vel) / 0.8;
        vel += a * h;
        pos += vel * h;
      }
      if (Math.abs(pos - target) < 0.001 && Math.abs(vel) < 0.001) {
        pos = target;
        vel = 0;
      }
      progressRef.current = pos;
      velRef.current = vel;
      setProgress(pos);
      if (pos !== target || vel !== 0) raf = requestAnimationFrame(tick);
    };
    raf = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(raf);
  }, [dragging, paused, reduce, speed, active]);

  const toggle = (next: boolean) => {
    if (disabled) return;
    setActive(next);
    targetRef.current = next ? 1 : 0;
    velRef.current = 0;
  };

  const h = size * 0.6;
  const cy = h / 2;
  const leftX = size * 0.28;
  const rightX = size * 0.72;
  const blobR = size * 0.22;
  const sideR = blobR * sideBlobScale;
  const p = clamp(progress, 0, 1);
  const mainX = leftX + (rightX - leftX) * p;
  const pts = [0, 0.2, 0.5, 0.8, 1];
  const rx = blobR * interp(p, pts, [1, 1 + (stretchX - 1) * 0.6, stretchX, 1 + (stretchX - 1) * 0.6, 1]);
  const ry = blobR * interp(p, pts, [1, 1 - (1 - squishY) * 0.6, squishY, 1 - (1 - squishY) * 0.6, 1]);
  const bridgeH = h * connectorHeight * interp(p, [0, 0.25, 0.5, 0.75, 1], [0.6, 1, 0.8, 1, 0.6]);
  const bridgeX = p <= 0.5 ? leftX : mainX;
  const bridgeW = p <= 0.5 ? mainX - leftX : rightX - mainX;
  const iconDx = interp(p, [0, 1], [-size * 0.22, size * 0.22]);
  const iconSx = interp(p, pts, [1, 1.08, 1.12, 1.08, 1]);
  const iconSy = interp(p, pts, [1, 0.94, 0.9, 0.94, 1]);
  const activeOp = clamp((p - 0.6) / 0.4, 0, 1);
  const activeSc = interp(p, [0.6, 1], [0.5, 1]);
  const inactiveOp = 1 - clamp(p / 0.4, 0, 1);
  const inactiveSc = interp(p, [0, 0.4], [1, 0.5]);
  const iconSize = size * 0.12;
  const xSize = size * 0.1;
  const blur = size * 0.05;

  return (
    <div
      data-testid="gooey-switch-preview"
      data-active={active}
      role="switch"
      aria-checked={active}
      aria-disabled={disabled}
      aria-label="Gooey Switch"
      style={{
        width: size,
        height: h,
        position: "relative",
        cursor: disabled ? "default" : "pointer",
        opacity: disabled ? 0.5 : 1,
        touchAction: "none",
        userSelect: "none",
      }}
      onPointerDown={(e) => {
        if (disabled) return;
        e.currentTarget.setPointerCapture(e.pointerId);
        dragRef.current = {
          startX: e.clientX,
          startProgress: progressRef.current,
          lastX: e.clientX,
          lastTime: performance.now(),
          velocity: 0,
          moved: false,
          active: true,
        };
        setDragging(true);
      }}
      onPointerMove={(e) => {
        const d = dragRef.current;
        if (!d.active || disabled) return;
        const dx = e.clientX - d.startX;
        if (Math.abs(dx) > 3) d.moved = true;
        if (!d.moved) return;
        const next = clamp(d.startProgress + dx / (size * 0.44), 0, 1);
        const now = performance.now();
        const dt = (now - d.lastTime) / 1000;
        if (dt > 0.001) d.velocity = d.velocity * 0.5 + ((e.clientX - d.lastX) / dt) * 0.5;
        d.lastX = e.clientX;
        d.lastTime = now;
        progressRef.current = next;
        velRef.current = 0;
        setProgress(next);
      }}
      onPointerUp={(e) => {
        const d = dragRef.current;
        if (!d.active) return;
        d.active = false;
        e.currentTarget.releasePointerCapture(e.pointerId);
        setDragging(false);
        if (!d.moved) {
          toggle(!activeRef.current);
          return;
        }
        let shouldBeOn = progressRef.current > threshold;
        if (Math.abs(d.velocity) > 500) shouldBeOn = d.velocity > 0;
        if (shouldBeOn !== activeRef.current) {
          setActive(shouldBeOn);
          targetRef.current = shouldBeOn ? 1 : 0;
        }
      }}
      onPointerCancel={() => {
        dragRef.current.active = false;
        setDragging(false);
        targetRef.current = activeRef.current ? 1 : 0;
      }}
    >
      <svg width={size} height={h} viewBox={`0 0 ${size} ${h}`} style={{ position: "absolute", inset: 0, overflow: "visible" }}>
        <defs>
          <filter id={filterId} x="-50%" y="-50%" width="200%" height="200%">
            <feGaussianBlur stdDeviation={blur} />
            <feColorMatrix type="matrix" values={`1 0 0 0 0  0 1 0 0 0  0 0 1 0 0  0 0 0 ${gooey} -14`} />
          </filter>
        </defs>
        <g filter={`url(#${filterId})`}>
          <circle cx={leftX} cy={cy} r={sideR} fill={trackColor} />
          <circle cx={rightX} cy={cy} r={sideR} fill={trackColor} />
          {connectorShow && bridgeW > 0.5 && (
            <rect x={bridgeX} y={cy + connectorOffset - bridgeH / 2} width={bridgeW} height={bridgeH} rx={bridgeH / 2} fill={trackColor} />
          )}
          <ellipse cx={mainX} cy={cy} rx={rx} ry={ry} fill={trackColor} />
        </g>
        <ellipse cx={mainX} cy={cy} rx={Math.max(rx - 1, 0.5)} ry={Math.max(ry - 1, 0.5)} fill={inactiveColor} />
        <ellipse
          cx={mainX}
          cy={cy}
          rx={Math.max(rx - 1, 0.5)}
          ry={Math.max(ry - 1, 0.5)}
          fill={activeColor}
          opacity={p}
        />
      </svg>
      {showIcons && (
        <div
          aria-hidden
          style={{
            position: "absolute",
            left: size / 2 - blobR + iconDx,
            top: cy - blobR,
            width: blobR * 2,
            height: blobR * 2,
            display: "flex",
            alignItems: "center",
            justifyContent: "center",
            transform: `scale(${iconSx}, ${iconSy})`,
            pointerEvents: "none",
          }}
        >
          <svg
            width={iconSize}
            height={iconSize}
            viewBox="0 0 24 24"
            style={{
              position: "absolute",
              opacity: activeOp,
              transform: `scale(${activeSc})`,
            }}
          >
            <path d="M4 12.5 L9.5 18 L20 6.5" fill="none" stroke={iconTint} strokeWidth={3.2} strokeLinecap="round" strokeLinejoin="round" />
          </svg>
          <svg
            width={xSize}
            height={xSize}
            viewBox="0 0 24 24"
            style={{
              position: "absolute",
              opacity: inactiveOp,
              transform: `scale(${inactiveSc})`,
            }}
          >
            <path d="M5 5 L19 19 M19 5 L5 19" fill="none" stroke={iconTint} strokeWidth={3} strokeLinecap="round" />
          </svg>
        </div>
      )}
    </div>
  );
}
