import type { ComponentDef } from "../types";
import { AuroraPreview } from "./Preview";

// Keep this in step with aurora/auroraconf/auroraconf.go: tests in
// registry.test.ts compare the field names, types, defaults and ranges with
// the Go source.
export const aurora: ComponentDef = {
  slug: "aurora",
  title: "Aurora",
  summary: "Flowing curtains of aurora light over a soft night sky.",
  goPackage: "aurora",
  goDir: "aurora",
  goFunc: "Aurora",
  origin: { name: "reacticx Aurora", url: "https://www.reacticx.com/components/aurora" },
  playgroundValues: { width: 480, height: 270 },
  thumbnailValues: { width: 280, height: 158 },
  Preview: AuroraPreview,
  props: [
    {
      key: "width", goField: "Width", goType: "float32", kind: "number", label: "Width",
      description: "Width in DIPs.", note: "Read once, when the aurora is built, because it sets the layout.",
      default: 320, range: [1, 4096], slider: { min: 120, max: 640, step: 10 },
    },
    {
      key: "height", goField: "Height", goType: "float32", kind: "number", label: "Height",
      description: "Height in DIPs.", note: "Read once, when the aurora is built.",
      default: 180, range: [1, 4096], slider: { min: 60, max: 360, step: 10 },
    },
    {
      key: "auroraColor0", goField: "AuroraColor0", kind: "color", label: "Aurora colour 0",
      description: "First curtain colour: #rgb or #rrggbb.", default: "#00ff87",
      swatches: [
        { label: "Classic", value: "#00ff87" }, { label: "Sunset", value: "#ff6b35" },
        { label: "Ocean", value: "#00f5d4" }, { label: "Neon", value: "#f72585" },
      ],
    },
    {
      key: "auroraColor1", goField: "AuroraColor1", kind: "color", label: "Aurora colour 1",
      description: "Second curtain colour.", default: "#60efff",
      swatches: [
        { label: "Classic", value: "#60efff" }, { label: "Sunset", value: "#f7c59f" },
        { label: "Ocean", value: "#00bbf9" }, { label: "Neon", value: "#b5179e" },
      ],
    },
    {
      key: "auroraColor2", goField: "AuroraColor2", kind: "color", label: "Aurora colour 2",
      description: "Third curtain colour.", default: "#b967ff",
      swatches: [
        { label: "Classic", value: "#b967ff" }, { label: "Sunset", value: "#3a0ca3" },
        { label: "Ocean", value: "#023e8a" }, { label: "Neon", value: "#4cc9f0" },
      ],
    },
    {
      key: "skyTop", goField: "SkyTop", kind: "color", label: "Sky top",
      description: "Sky colour at the top.", default: "#020308",
      swatches: [
        { label: "Night", value: "#020308" }, { label: "Dusk", value: "#1b1035" },
        { label: "Teal", value: "#04222a" },
      ],
    },
    {
      key: "skyBottom", goField: "SkyBottom", kind: "color", label: "Sky bottom",
      description: "Sky colour toward the bottom.", default: "#0d1b2a",
      swatches: [
        { label: "Night", value: "#0d1b2a" }, { label: "Ember", value: "#3a1c1c" },
        { label: "Ocean", value: "#06283d" },
      ],
    },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "Animation speed. Changing it never makes the aurora jump.",
      default: 0.5, range: [0, 10], slider: { min: 0, max: 4, step: 0.05 },
    },
    {
      key: "intensity", goField: "Intensity", goType: "float64", kind: "number", label: "Intensity",
      description: "Brightness of the curtains.",
      default: 1, range: [0, 3], slider: { min: 0, max: 2, step: 0.05 },
    },
    {
      key: "waveDirectionX", goField: "WaveDirectionX", goType: "float64", kind: "number", label: "Wave direction X",
      description: "Horizontal drift of the waves.",
      default: 9, range: [-20, 20], slider: { min: -20, max: 20, step: 1 },
    },
    {
      key: "waveDirectionY", goField: "WaveDirectionY", goType: "float64", kind: "number", label: "Wave direction Y",
      description: "Vertical drift of the waves.",
      default: -9, range: [-20, 20], slider: { min: -20, max: 20, step: 1 },
    },
    {
      key: "paused", goField: "Paused", kind: "boolean", label: "Paused",
      description: "Freezes the animation.", default: false,
    },
  ],
  usage: [
    {
      title: "An aurora banner",
      code: `p := aurora.DefaultProps()
p.Width = 480
p.Height = 240
aurora.Aurora(p)`,
    },
    {
      title: "Props that change at runtime",
      description:
        "Give AuroraFunc a function. It runs for every frame the aurora draws, so read signals with Peek and the aurora follows them.",
      code: `speed := ui.NewSignal(0.5)
paused := ui.NewSignal(false)

aurora.AuroraFunc(func() aurora.Props {
	p := aurora.DefaultProps()
	p.Width = 480 // read once, as the aurora is built
	p.Speed = speed.Peek()
	p.Paused = paused.Peek()
	return p
})

ui.Slider(speed, 0, 4).Label("Speed")`,
    },
  ],
  notes: [
    { title: "GPU", body: "The aurora is a fragment shader: four curtains of value noise warped by noise, plus the sky gradient. It costs the GPU a few dozen noise lookups a pixel and the CPU nothing." },
    { title: "CPU renderers", body: "Where MyGo draws on the CPU (a virtual machine without a GPU, ui.Tester), shaders run interpreted and slowly, so the aurora draws a still sky gradient with three soft bands once instead, with no animation." },
    { title: "Same look, new hash", body: "The noise is the original's value noise with smoothstep interpolation, but the hash is reimplemented without sin, because the GPU and the CPU renderer disagree on sin-based hashes. The pattern flows the same way; it is not pixel-identical to reacticx." },
    { title: "Size", body: "reacticx fills the screen width and a quarter of its height by default, and draws its canvas 100 DIPs taller than the shader's resolution. Here Width and Height default to 320 by 180 DIPs and the shader fills the component exactly." },
    { title: "Aspect ratio", body: "As in the original, horizontal coordinates are stretched by the aspect ratio, so the curtains spread wider on a wide banner." },
    { title: "Paused", body: "A paused aurora stands still but keeps its frame loop running, so resuming shows at once and it still costs a little GPU time." },
    { title: "No time jumps", body: "The animation clock counts a stalled frame, such as a hidden window, for at most 100 ms." },
  ],
};
