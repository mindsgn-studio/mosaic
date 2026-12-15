import type { ComponentDef } from "../types";
import { ChromeBackdropPreview } from "./Preview";

// Keep this in step with chrome/chromeconf/chromeconf.go: tests in
// registry.test.ts compare the field names, types, defaults and ranges with
// the Go source.
export const chromeBackdrop: ComponentDef = {
  slug: "chrome-backdrop",
  title: "Chrome Backdrop",
  summary: "Liquid metallic reflections drifting over a dark base.",
  goPackage: "chrome",
  goDir: "chrome",
  goFunc: "ChromeBackdrop",
  origin: { name: "reacticx Chrome Backdrop", url: "https://www.reacticx.com/components/chrome-backdrop" },
  playgroundValues: { width: 360, height: 240, borderRadius: 16 },
  thumbnailValues: { width: 220, height: 140 },
  Preview: ChromeBackdropPreview,
  props: [
    {
      key: "width", goField: "Width", goType: "float32", kind: "number", label: "Width",
      description: "Width in DIPs.", note: "Read once, when the backdrop is built, because it sets the layout.",
      default: 320, range: [1, 4096], slider: { min: 120, max: 480, step: 10 },
    },
    {
      key: "height", goField: "Height", goType: "float32", kind: "number", label: "Height",
      description: "Height in DIPs.", note: "Read once, when the backdrop is built.",
      default: 260, range: [1, 4096], slider: { min: 80, max: 360, step: 10 },
    },
    {
      key: "borderRadius", goField: "BorderRadius", goType: "float64", kind: "number", label: "Border radius",
      description: "Corner radius in DIPs.",
      default: 0, range: [0, 2048], slider: { min: 0, max: 80, step: 1 },
    },
    {
      key: "variant", goField: "Variant", goType: "float64", kind: "number", label: "Variant",
      description: "Pattern: 0 solid, 1 studio, 2 pool, 3 grid.",
      default: 1, range: [0, 3], slider: { min: 0, max: 3, step: 1 },
    },
    {
      key: "accentColor", goField: "AccentColor", kind: "color", label: "Accent",
      description: "Colour of the reflections: #rgb or #rrggbb.", default: "#1A5766",
      swatches: [
        { label: "Teal", value: "#1A5766" }, { label: "Violet", value: "#5b2a86" },
        { label: "Ember", value: "#8a3b12" }, { label: "Rose", value: "#7a1f3d" },
      ],
    },
    {
      key: "baseColor", goField: "BaseColor", kind: "color", label: "Base",
      description: "Colour under the reflections.", default: "#080F14",
      swatches: [
        { label: "Ink", value: "#080F14" }, { label: "Violet", value: "#0b0614" },
        { label: "Ember", value: "#140804" }, { label: "Rose", value: "#14040a" },
      ],
    },
    {
      key: "baseOpacity", goField: "BaseOpacity", goType: "float64", kind: "number", label: "Base opacity",
      description: "Opacity of the backdrop.",
      default: 1, range: [0, 1], slider: { min: 0, max: 1, step: 0.05 },
    },
    {
      key: "intensity", goField: "Intensity", goType: "float64", kind: "number", label: "Intensity",
      description: "Brightness of the pattern.",
      default: 1, range: [0, 4], slider: { min: 0, max: 3, step: 0.05 },
    },
    {
      key: "grain", goField: "Grain", goType: "float64", kind: "number", label: "Grain",
      description: "Film grain over the pattern.",
      default: 0.012, range: [0, 1], slider: { min: 0, max: 0.2, step: 0.001 },
    },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "Animation speed. Changing it never makes the backdrop jump.",
      default: 1, range: [0, 10], slider: { min: 0, max: 4, step: 0.05 },
    },
    {
      key: "paused", goField: "Paused", kind: "boolean", label: "Paused",
      description: "Freezes the animation.", default: false,
    },
  ],
  usage: [
    {
      title: "A backdrop behind content",
      description: "The children functions draw centred over the backdrop; pass none for the backdrop alone.",
      code: `p := chrome.DefaultProps()
p.Width = 360
p.Variant = chrome.VariantPool
chrome.ChromeBackdrop(p, func() {
	ui.Text("Chrome")
})`,
    },
    {
      title: "Props that change at runtime",
      description:
        "Give ChromeBackdropFunc a function. It runs for every frame the backdrop draws, so read signals with Peek and it follows them.",
      code: `speed := ui.NewSignal(1.0)
paused := ui.NewSignal(false)

chrome.ChromeBackdropFunc(func() chrome.Props {
	p := chrome.DefaultProps()
	p.Width = 360 // read once, as the backdrop is built
	p.Speed = speed.Peek()
	p.Paused = paused.Peek()
	return p
})

ui.Slider(speed, 0, 4).Label("Speed")`,
    },
  ],
  notes: [
    { title: "GPU", body: "The backdrop is a fragment shader: a spotlight, three octaves of value noise for the pool, or a perspective grid, plus film grain and a dither. It costs the GPU a few noise lookups a pixel and the CPU nothing." },
    { title: "CPU renderers", body: "Where MyGo draws on the CPU (a virtual machine without a GPU, ui.Tester), shaders run interpreted and slowly, so the backdrop is drawn once as the still studio spotlight instead, with no animation." },
    { title: "Variants", body: "Variant is a number because the props table has no enum: 0 solid, 1 studio, 2 pool, 3 grid. Values in between switch at the same thresholds as reacticx's shader; the Go constants VariantSolid and the rest name them." },
    { title: "Same look, new hash", body: "The noise is the original's value noise, but the hash is reimplemented without sin, because the GPU and the CPU renderer disagree on sin-based hashes. The pattern flows the same way; it is not pixel-identical to reacticx." },
    { title: "Alpha", body: "As in the original, the backdrop is more opaque where it is brighter: BaseOpacity plus eight times its brightest channel. At the default BaseOpacity of 1 it is fully opaque." },
    { title: "asChild", body: "reacticx's asChild only chooses whether children render; here, pass children to draw them and leave them out for the backdrop alone." },
    { title: "Paused", body: "A paused backdrop stands still but keeps its frame loop running, so resuming shows at once and it still costs a little GPU time." },
    { title: "No time jumps", body: "The animation clock counts a stalled frame, such as a hidden window, for at most 100 ms." },
  ],
};
