import type { ComponentDef } from "../types";
import { NebulaOrbPreview } from "./Preview";

// Keep this in step with nebula/orbconf/orbconf.go: tests in registry.test.ts
// compare the field names, types, defaults and ranges with the Go source.
export const nebulaOrb: ComponentDef = {
  slug: "nebula-orb",
  title: "Nebula Orb",
  summary: "A sphere of swirling nebula colour with depth.",
  goPackage: "nebula",
  goDir: "nebula",
  goFunc: "Orb",
  origin: { name: "reacticx Nebula Orb", url: "https://www.reacticx.com/components/nebula-orb" },
  playgroundValues: { size: 280 },
  thumbnailValues: { color: "#8b5cf6", speed: 0.8 },
  Preview: NebulaOrbPreview,
  props: [
    {
      key: "size", goField: "Size", goType: "float32", kind: "number", label: "Size",
      description: "Width and height in DIPs.", note: "Read once, when the orb is built, because it sets the layout.",
      default: 200, range: [1, 4096], slider: { min: 80, max: 360, step: 10 },
    },
    {
      key: "color", goField: "Color", kind: "color", label: "Color",
      description: "Base colour of the cloud: #rgb or #rrggbb.", default: "#1a73f2",
      swatches: [
        { label: "Blue", value: "#1a73f2" }, { label: "Violet", value: "#8b5cf6" },
        { label: "Ember", value: "#f97316" }, { label: "Emerald", value: "#10b981" },
      ],
    },
    {
      key: "highlightColor", goField: "HighlightColor", kind: "color", optional: true, label: "Highlight color",
      description: "Colour of the bright wisps. Empty lightens Color.", default: "",
    },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "Animation speed. Changing it never makes the orb jump.",
      default: 1, range: [0, 10], slider: { min: 0, max: 4, step: 0.05 },
    },
    {
      key: "turbulence", goField: "Turbulence", goType: "float64", kind: "number", label: "Turbulence",
      description: "How hard the noise is warped, and the swirl.",
      default: 1, range: [0, 3], slider: { min: 0, max: 3, step: 0.05 },
    },
    {
      key: "detail", goField: "Detail", goType: "float64", kind: "number", label: "Detail",
      description: "Noise octaves. Fractions fade the next octave in.",
      default: 4, range: [1, 6], slider: { min: 1, max: 6, step: 0.1 },
    },
    {
      key: "contrast", goField: "Contrast", goType: "float64", kind: "number", label: "Contrast",
      description: "Contrast of the cloud pattern.",
      default: 1.5, range: [0.2, 4], slider: { min: 0.5, max: 3, step: 0.05 },
    },
    {
      key: "edgeSoftness", goField: "EdgeSoftness", goType: "float64", kind: "number", label: "Edge softness",
      description: "Feather of the rim as a fraction of the radius.",
      note: "The edge is always at least about 1.5 pixels soft.",
      default: 0.08, range: [0, 1], slider: { min: 0, max: 0.6, step: 0.01 },
    },
    {
      key: "paused", goField: "Paused", kind: "boolean", label: "Paused",
      description: "Freezes the animation.", default: false,
    },
  ],
  usage: [
    {
      title: "Props that change at runtime",
      description:
        "Give OrbFunc a function. It runs for every frame the orb draws, so read signals with Peek and the orb follows them.",
      code: `speed := ui.NewSignal(1.0)
paused := ui.NewSignal(false)

nebula.OrbFunc(func() nebula.Props {
	p := nebula.DefaultProps()
	p.Size = 260 // read once, as the orb is built
	p.Speed = speed.Peek()
	p.Paused = paused.Peek()
	return p
})

ui.Slider(speed, 0, 4).Label("Speed")`,
    },
  ],
  notes: [
    { title: "GPU", body: "The orb is a fragment shader: domain-warped fractal noise on a lit, spinning sphere. It costs the GPU a few hundred noise lookups a pixel and the CPU nothing." },
    { title: "CPU renderers", body: "Where MyGo draws on the CPU (a virtual machine without a GPU, ui.Tester), shaders run interpreted and slowly, so the orb draws a plain lit sphere once instead, with no animation." },
    { title: "Paused", body: "A paused orb stands still but keeps its frame loop running, so resuming shows at once and it still costs a little GPU time." },
    { title: "No time jumps", body: "The animation clock counts a stalled frame, such as a hidden window, for at most 100 ms." },
  ],
};
