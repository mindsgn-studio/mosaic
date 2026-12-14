/** Longest gap (in seconds) one advance counts: a hidden tab or stalled frame never jumps the animation. */
export const MAX_STEP = 0.1;

/**
 * Turns frame timestamps into animation phase, like the Go orbconf.Clock:
 * phase advances by elapsed*speed, stands still while paused, and a stall
 * counts for at most MAX_STEP.
 */
export class PhaseClock {
  private last: number | null = null;
  private phase = 0;

  /** Forget the last timestamp, so the next advance counts nothing (after a pause or while off screen). */
  reset(): void {
    this.last = null;
  }

  /** `nowMs` is a timestamp in milliseconds, as requestAnimationFrame gives. */
  advance(nowMs: number, speed: number, paused: boolean): number {
    if (this.last !== null) {
      const dt = Math.min(Math.max((nowMs - this.last) / 1000, 0), MAX_STEP);
      if (!paused) this.phase += dt * speed;
    }
    this.last = nowMs;
    return this.phase;
  }
}
