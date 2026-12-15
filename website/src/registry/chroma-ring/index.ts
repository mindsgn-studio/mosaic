import type { ComponentDef } from "../types";
import { ChromaRingPreview } from "./Preview";

// Keep this in step with chromaring/chromaringconf/chromaringconf.go: tests in
// registry.test.ts compare the field names, types, defaults and ranges with
// the Go source.
export const chromaRing: ComponentDef = {
  slug: "chroma-ring",
  title: "Chroma Ring",
  summary: "A rounded ring of travelling lights around any content.",
  goPackage: "chromaring",
  goDir: "chromaring",
  goFunc: "ChromaRing",
  origin: { name: "reacticx Chroma Ring", url: "https://www.reacticx.com/components/chroma-ring" },
  playgroundValues: { width: 340, height: 80, borderRadius: 40 },
  thumbnailValues: { width: 220, height: 56 },
  Preview: ChromaRingPreview,
  props: [
    {
      key: "width", goField: "Width", goType: "float32", kind: "number", label: "Width",
      description: "Outer width in DIPs.", note: "Read once, when the ring is built, because it sets the layout.",
      default: 300, range: [1, 4096], slider: { min: 120, max: 480, step: 10 },
    },
    {
      key: "height", goField: "Height", goType: "float32", kind: "number", label: "Height",
      description: "Outer height in DIPs.", note: "Read once, when the ring is built.",
      default: 56, range: [1, 4096], slider: { min: 40, max: 160, step: 10 },
    },
    {
      key: "borderRadius", goField: "BorderRadius", goType: "float64", kind: "number", label: "Border radius",
      description: "Corner radius in DIPs.", note: "-1 follows half the height, as reacticx does when it is unset; 0 is square.",
      default: -1, range: [-1, 2048], slider: { min: -1, max: 80, step: 1 },
    },
    {
      key: "borderWidth", goField: "BorderWidth", goType: "float64", kind: "number", label: "Border width",
      description: "Thickness of the ring in DIPs.",
      default: 2, range: [0, 100], slider: { min: 0, max: 16, step: 1 },
    },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "Animation speed. Changing it never makes the ring jump.",
      default: 1, range: [0, 10], slider: { min: 0, max: 4, step: 0.05 },
    },
    {
      key: "base", goField: "Base", kind: "color", label: "Base",
      description: "Base colour of the ring: #rgb or #rrggbb.", default: "#333340",
      swatches: [
        { label: "Steel", value: "#333340" }, { label: "Ember", value: "#4a1d0f" },
        { label: "Neon", value: "#231a45" }, { label: "Rose", value: "#47101f" },
      ],
    },
    {
      key: "glow", goField: "Glow", kind: "color", label: "Glow",
      description: "Colour of the travelling lights and the sparkle.", default: "#c0c8e0",
      swatches: [
        { label: "Steel", value: "#c0c8e0" }, { label: "Ember", value: "#ffb26b" },
        { label: "Neon", value: "#7cf7ff" }, { label: "Rose", value: "#ff9ec4" },
      ],
    },
    {
      key: "background", goField: "Background", kind: "color", label: "Background",
      description: "Colour inside the ring, behind the content.", default: "#0a0a0a",
      swatches: [
        { label: "Ink", value: "#0a0a0a" }, { label: "Ember", value: "#140603" },
        { label: "Neon", value: "#060512" }, { label: "Rose", value: "#14020a" },
      ],
    },
    {
      key: "paused", goField: "Paused", kind: "boolean", label: "Paused",
      description: "Freezes the animation.", default: false,
    },
  ],
  usage: [
    {
      title: "A ring around content",
      description: "The children functions draw inside the ring; pass none for the ring alone.",
      code: `p := chromaring.DefaultProps()
p.Width = 320
chromaring.ChromaRing(p, func() {
	ui.Text("Chroma Ring")
})`,
    },
    {
      title: "Props that change at runtime",
      description:
        "Give ChromaRingFunc a function. It runs for every frame the ring draws, so read signals with Peek and the ring follows them.",
      code: `speed := ui.NewSignal(1.0)
paused := ui.NewSignal(false)

chromaring.ChromaRingFunc(func() chromaring.Props {
	p := chromaring.DefaultProps()
	p.Width = 320 // read once, as the ring is built
	p.Speed = speed.Peek()
	p.Paused = paused.Peek()
	return p
})

ui.Slider(speed, 0, 4).Label("Speed")`,
    },
  ],
  notes: [
    { title: "GPU", body: "The ring is a fragment shader: a rounded-box distance field for the band, three travelling lights, two octaves of value noise and a rainbow tint. It costs the GPU a few noise lookups and one atan a pixel, and the CPU nothing." },
    { title: "CPU renderers", body: "Where MyGo draws on the CPU (a virtual machine without a GPU, ui.Tester), shaders run interpreted and slowly, so the ring is drawn once as a still band shaded from Base to Glow instead, with no animation." },
    { title: "Same look, new hash", body: "The noise is the original's value noise, but the hash is reimplemented without sin, because the GPU and the CPU renderer disagree on sin-based hashes. The lights travel the same way; it is not pixel-identical to reacticx." },
    { title: "Radius", body: "reacticx derives the radius from the height when BorderRadius is not given. Here that is -1, the default; 0 draws square corners." },
    { title: "Background", body: "Background fills the inside of the ring, inset by BorderWidth and rounded to match, as reacticx's inner view does." },
    { title: "Paused", body: "A paused ring stands still but keeps its frame loop running, so resuming shows at once and it still costs a little GPU time." },
    { title: "No time jumps", body: "The animation clock counts a stalled frame, such as a hidden window, for at most 100 ms." },
  ],
};
