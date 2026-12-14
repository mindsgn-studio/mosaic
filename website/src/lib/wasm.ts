/** Where the real MyGo build of a component lives once scripts/build-demo.sh has run. */
export const demoBase = (slug: string): string => `/demo/${slug}`;

/**
 * True only for a real WebAssembly file. A static host with single-page-app
 * routing (Cloudflare's included) answers a missing file with index.html and
 * status 200, so the status alone proves nothing: check the content type.
 */
export function isWasmResponse(res: { ok: boolean; headers: { get(name: string): string | null } }): boolean {
  return res.ok && (res.headers.get("content-type") ?? "").toLowerCase().includes("wasm");
}
