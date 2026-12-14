import { describe, expect, it } from "vitest";
import { demoBase, isWasmResponse } from "./wasm";

const res = (ok: boolean, type: string | null) => ({ ok, headers: { get: () => type } });

describe("isWasmResponse", () => {
  it("accepts a real WebAssembly file", () => {
    expect(isWasmResponse(res(true, "application/wasm"))).toBe(true);
  });
  it("rejects index.html served for a missing file (single-page-app routing answers 200)", () => {
    expect(isWasmResponse(res(true, "text/html; charset=utf-8"))).toBe(false);
  });
  it("rejects errors and a missing content type", () => {
    expect(isWasmResponse(res(false, "application/wasm"))).toBe(false);
    expect(isWasmResponse(res(true, null))).toBe(false);
  });
});

describe("demoBase", () => {
  it("is /demo/<slug>", () => expect(demoBase("nebula-orb")).toBe("/demo/nebula-orb"));
});
