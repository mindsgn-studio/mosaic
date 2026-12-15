import type { ComponentDef } from "../types";
import { MeshGradientPreview } from "./Preview";

// Keep this in step with mesh/meshgradientconf/meshgradientconf.go: tests in
// registry.test.ts compare the field names, types, defaults and ranges with
// the Go source.
export const meshGradient: ComponentDef = {
  slug: "mesh-gradient",
  title: "Mesh Gradient",
  summary: "Four colours blending as drifting blobs through warped noise.",
  goPackage: "mesh",
  goDir: "mesh",
  goFunc: "MeshGradient",
  origin: { name: "reacticx Mesh Gradient", url: "https://www.reacticx.com/components/mesh-gradient" },
  playgroundValues: { width: 480, height: 300 },
  thumbnailValues: { width: 280, height: 175 },
  Preview: MeshGradientPreview,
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
      description: "First blob colour: #rgb or #rrggbb.", default: "#008c8c",
      swatches: [
        { label: "Teal", value: "#008c8c" }, { label: "Indigo", value: "#6366f1" },
        { label: "Ember", value: "#fb923c" }, { label: "Rose", value: "#db2777" },
      ],
    },
    {
      key: "color1", goField: "Color1", kind: "color", label: "Colour 1",
      description: "Second blob colour.", default: "#f2d94d",
      swatches: [
        { label: "Gold", value: "#f2d94d" }, { label: "Sky", value: "#38bdf8" },
        { label: "Lime", value: "#a3e635" }, { label: "Coral", value: "#f87171" },
      ],
    },
    {
      key: "color2", goField: "Color2", kind: "color", label: "Colour 2",
      description: "Third blob colour.", default: "#d9f2d9",
      swatches: [
        { label: "Mist", value: "#d9f2d9" }, { label: "Sand", value: "#fde68a" },
        { label: "Ice", value: "#bae6fd" }, { label: "Lilac", value: "#e9d5ff" },
      ],
    },
    {
      key: "color3", goField: "Color3", kind: "color", label: "Colour 3",
      description: "Fourth blob colour.", default: "#1a5973",
      swatches: [
        { label: "Deep", value: "#1a5973" }, { label: "Night", value: "#0f172a" },
        { label: "Forest", value: "#064e3b" }, { label: "Plum", value: "#4c1d95" },
      ],
    },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "Animation speed. Changing it never makes the gradient jump.",
      default: 1, range: [0, 10], slider: { min: 0, max: 4, step: 0.05 },
    },
    {
      key: "noise", goField: "Noise", goType: "float64", kind: "number", label: "Noise",
      description: "Texture and wobble of the blobs.",
      default: 0.15, range: [0, 1], slider: { min: 0, max: 1, step: 0.01 },
    },
    {
      key: "blur", goField: "Blur", goType: "float64", kind: "number", label: "Blur",
      description: "Softness of the blend between the blobs.",
      default: 0.4, range: [0, 1], slider: { min: 0, max: 1, step: 0.01 },
    },
    {
      key: "contrast", goField: "Contrast", goType: "float64", kind: "number", label: "Contrast",
      description: "Contrast of the final colours.",
      default: 1, range: [0, 2], slider: { min: 0, max: 2, step: 0.05 },
    },
    {
      key: "paused", goField: "Paused", kind: "boolean", label: "Paused",
      description: "Freezes the animation.", default: false,
    },
  ],
  usage: [
    {
      title: "A fixed gradient",
      code: `p := mesh.DefaultProps()
p.Width = 480
p.Height = 300
p.Color0 = "#6366f1"
p.Color3 = "#0f172a"
mesh.MeshGradient(p)`,
    },
    {
      title: "Props that change at runtime",
      description:
        "Give MeshGradientFunc a function. It runs for every frame the gradient draws, so read signals with Peek and the gradient follows them.",
      code: `speed := ui.NewSignal(1.0)
paused := ui.NewSignal(false)

mesh.MeshGradientFunc(func() mesh.Props {
	p := mesh.DefaultProps()
	p.Width = 480 // read once, as the gradient is built
	p.Height = 300
	p.Speed = speed.Peek()
	p.Paused = paused.Peek()
	return p
})

ui.Slider(speed, 0, 4).Label("Speed")`,
    },
  ],
  notes: [
    { title: "GPU", body: "The gradient is a fragment shader: four metaball weights orbiting on sine paths, modulated by domain-warped fractal noise, then tone-mapped with contrast, grain and a vignette. It costs the GPU a few dozen noise lookups a pixel and the CPU nothing." },
    { title: "CPU renderers", body: "Where MyGo draws on the CPU (a virtual machine without a GPU, ui.Tester), shaders run interpreted and slowly, so the gradient draws the four blobs at rest once instead, without noise or animation." },
    { title: "Size", body: "reacticx fills the window by default. Here Width and Height default to 320 by 200 DIPs; set them yourself, and the shader fills the component exactly." },
    { title: "Same look, new noise", body: "The blob layout, weights and tone mapping follow the original, but the noise is smooth value noise instead of simplex noise, because the GPU and the CPU renderer agree on its hash. The texture is a little softer; it is not pixel-identical to reacticx." },
    { title: "Four colours", body: "reacticx takes an array of RGB objects and pads or truncates it to four. Here they are Color0 to Color3 as hex strings, one per slot." },
    { title: "Paused", body: "reacticx's animated switch is inverted: Paused stops the phase. A paused gradient keeps its frame loop running, so resuming shows at once and it still costs a little GPU time." },
    { title: "No time jumps", body: "The animation clock counts a stalled frame, such as a hidden window, for at most 100 ms." },
  ],
};
