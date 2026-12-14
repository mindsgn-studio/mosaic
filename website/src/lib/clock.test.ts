import { describe, expect, it } from "vitest";
import { MAX_STEP, PhaseClock } from "./clock";

// Mirrors TestClock in nebula/orbconf/orbconf_test.go.
describe("PhaseClock", () => {
  it("starts at zero and advances by elapsed * speed", () => {
    const c = new PhaseClock();
    expect(c.advance(1000, 1, false)).toBe(0);
    expect(c.advance(1050, 2, false)).toBeCloseTo(0.1, 9);
  });
  it("stands still while paused", () => {
    const c = new PhaseClock();
    c.advance(0, 1, false);
    const before = c.advance(50, 1, false);
    expect(c.advance(100, 1, true)).toBe(before);
  });
  it("counts a stall for at most MAX_STEP", () => {
    const c = new PhaseClock();
    c.advance(0, 1, false);
    expect(c.advance(10_000, 1, false)).toBeCloseTo(MAX_STEP, 9);
  });
  it("never runs backwards", () => {
    const c = new PhaseClock();
    c.advance(500, 1, false);
    expect(c.advance(100, 1, false)).toBe(0);
  });
  it("counts nothing for the first frame after reset", () => {
    const c = new PhaseClock();
    c.advance(0, 1, false);
    c.advance(50, 1, false);
    c.reset();
    expect(c.advance(5000, 1, false)).toBeCloseTo(0.05, 9);
  });
});
