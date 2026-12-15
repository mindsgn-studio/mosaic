import type { ComponentDef } from "../types";
import { GrainyGradientPreview } from "./Preview";

// Keep this in step with grainy/grainygradientconf/grainygradientconf.go: tests
// in registry.test.ts compare the field names, types, defaults and ranges with
// the Go source.
export const grainyGradient: ComponentDef = {
  slug: "grainy-gradient",
  title: "Grainy Gradient",
  summary: "Drifting blobs of colour under fine film grain.",
  goPackage: "grainy",
  goDir: "grainy",
  goFunc: "GrainyGradient",
  origin: { name: "reacticx Grainy Gradient", url: "https://www.reacticx.com/components/grainy-gradient" },
  playgroundValues: { width: 480, height: 300 },
  thumbnailValues: { width: 280, height: 175 },
  Preview: GrainyGradientPreview,
  props: [
    {
      key: "width", goField: "Width", goType: "float32", kind: "number", label: "Width",
      description: "Width in DIPs.", note: "Read once, when the gradient is built, because it sets the layout.",
      default: 320, range: [1, 4096], slider: { min: 120, max: 640, step: 10 },
    },
    {
      key: "height", goField: "Height", goType: "float32", kind: "number", label: "Height",
      description: "Height in DIPs.", note: "Read once, when the gradient is built.",
      default: 200, range: [1, 4096], slider: { min: 60, max: 400, step: 10 },
    },
    {
      key: "color0", goField: "Color0", kind: "color", label: "Colour 0",
      description: "First blob colour: #rgb or #rrggbb.", default: "#5b0bb5",
      swatches: [
        { label: "Violet", value: "#5b0bb5" }, { label: "Indigo", value: "#7c3aed" },
        { label: "Ember", value: "#fb923c" }, { label: "Rose", value: "#db2777" },
      ],
    },
    {
      key: "color1", goField: "Color1", kind: "color", label: "Colour 1",
      description: "Second blob colour.", default: "#7c3aed",
      swatches: [
        { label: "Indigo", value: "#7c3aed" }, { label: "Sky", value: "#38bdf8" },
        { label: "Lime", value: "#a3e635" }, { label: "Rose", value: "#db2777" },
      ],
    },
    {
      key: "color2", goField: "Color2", kind: "color", label: "Colour 2",
      description: "Third blob colour.", default: "#fb923c",
      swatches: [
        { label: "Ember", value: "#fb923c" }, { label: "Gold", value: "#facc15" },
        { label: "Coral", value: "#f87171" }, { label: "Teal", value: "#2dd4bf" },
      ],
    },
    {
      key: "color3", goField: "Color3", kind: "color", label: "Colour 3",
      description: "Fourth blob colour.", default: "#db2777",
      swatches: [
        { label: "Rose", value: "#db2777" }, { label: "Fuchsia", value: "#e879f9" },
        { label: "Ocean", value: "#2563eb" }, { label: "Mint", value: "#34d399" },
      ],
    },
    {
      key: "color4", goField: "Color4", kind: "color", optional: true, label: "Colour 4",
      description: "Fifth blob colour. Empty draws only the first four.", default: "",
    },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "Animation speed. Changing it never makes the gradient jump.",
      default: 2.9, range: [0, 10], slider: { min: 0, max: 6, step: 0.05 },
    },
    {
      key: "amplitude", goField: "Amplitude", goType: "float64", kind: "number", label: "Amplitude",
      description: "How far the blobs wander from their circle.",
      default: 0.1, range: [0, 1], slider: { min: 0, max: 0.5, step: 0.01 },
    },
    {
      key: "grainIntensity", goField: "GrainIntensity", goType: "float64", kind: "number", label: "Grain intensity",
      description: "Strength of the grain.",
      default: 0.112, range: [0, 1], slider: { min: 0, max: 0.5, step: 0.005 },
    },
    {
      key: "grainSize", goField: "GrainSize", goType: "float64", kind: "number", label: "Grain size",
      description: "Spacing of the grain in DIPs: larger is coarser.",
      default: 1.9, range: [0.1, 16], slider: { min: 0.5, max: 8, step: 0.1 },
    },
    {
      key: "grainEnabled", goField: "GrainEnabled", kind: "boolean", label: "Grain",
      description: "Draws the grain.", default: true,
    },
    {
      key: "brightness", goField: "Brightness", goType: "float64", kind: "number", label: "Brightness",
      description: "Added to every colour channel.",
      default: 0, range: [-1, 1], slider: { min: -0.5, max: 0.5, step: 0.01 },
    },
    {
      key: "paused", goField: "Paused", kind: "boolean", label: "Paused",
      description: "Freezes the animation.", default: false,
    },
  ],
  usage: [
    {
      title: "A fixed gradient",
      code: `p := grainy.DefaultProps()
p.Width = 480
p.Height = 300
p.Color4 = "#22d3ee" // a fifth blob
grainy.GrainyGradient(p)`,
    },
    {
      title: "Props that change at runtime",
      description:
        "Give GrainyGradientFunc a function. It runs for every frame the gradient draws, so read signals with Peek and the gradient follows them.",
      code: `speed := ui.NewSignal(2.9)
paused := ui.NewSignal(false)

grainy.GrainyGradientFunc(func() grainy.Props {
	p := grainy.DefaultProps()
	p.Width = 480 // read once, as the gradient is built
	p.Height = 300
	p.Speed = speed.Peek()
	p.Paused = paused.Peek()
	return p
})

ui.Slider(speed, 0, 6).Label("Speed")`,
    },
  ],
  notes: [
    { title: "GPU", body: "The gradient is a fragment shader: up to five colour blobs with gaussian falloff, their positions wobbled by 3D value noise, plus the grain. It costs the GPU about twenty noise lookups a pixel and the CPU nothing." },
    { title: "CPU renderers", body: "Where MyGo draws on the CPU (a virtual machine without a GPU, ui.Tester), shaders run interpreted and slowly, so the gradient draws the still blobs once instead, with no grain and no animation." },
    { title: "Size", body: "reacticx fills the window by default. Here Width and Height default to 320 by 200 DIPs; set them yourself, and the shader fills the component exactly." },
    { title: "Same look, new noise", body: "The blobs and grain use the original's layout and gaussian weights, but the noise is smooth value noise instead of simplex noise, because the GPU and the CPU renderer agree on its hash. The texture is a little softer; it is not pixel-identical to reacticx." },
    { title: "Colours", body: "reacticx takes a colours array of up to five entries. Here they are Color0 to Color4, and an empty slot is skipped, so Color4 empty draws four blobs." },
    { title: "Paused", body: "reacticx's animated switch is inverted: Paused stops the phase. A paused gradient keeps its frame loop running, so resuming shows at once and it still costs a little GPU time." },
    { title: "No time jumps", body: "The animation clock counts a stalled frame, such as a hidden window, for at most 100 ms." },
  ],
};
