import type { ComponentDef } from "../types";
import { SpectralWavePreview } from "./Preview";

// Keep this in step with spectral/waveconf/waveconf.go: tests in
// registry.test.ts compare the field names, types, defaults and ranges with
// the Go source.
export const spectralWave: ComponentDef = {
  slug: "spectral-wave",
  title: "Spectral Wave",
  summary: "A rounded card of sinuous, ever-moving spectral colour.",
  goPackage: "spectral",
  goDir: "spectral",
  goFunc: "Wave",
  origin: { name: "reacticx Spectral Wave", url: "https://www.reacticx.com/components/spectral-wave" },
  playgroundValues: { width: 360, height: 90 },
  thumbnailValues: { width: 260, height: 56, borderWidth: 1, borderGlow: 0.6 },
  Preview: SpectralWavePreview,
  props: [
    {
      key: "width", goField: "Width", goType: "float32", kind: "number", label: "Width",
      description: "Width of the wave in DIPs.", note: "Read once, when the wave is built, because it sets the layout.",
      default: 300, range: [1, 4096], slider: { min: 120, max: 480, step: 10 },
    },
    {
      key: "height", goField: "Height", goType: "float32", kind: "number", label: "Height",
      description: "Height of the wave in DIPs.", note: "Read once, when the wave is built.",
      default: 60, range: [1, 4096], slider: { min: 24, max: 160, step: 4 },
    },
    {
      key: "borderRadius", goField: "BorderRadius", goType: "float64", kind: "number", label: "Border radius",
      description: "Corner radius in DIPs. It is clamped to half the shorter side.",
      default: 100, range: [0, 2048], slider: { min: 0, max: 100, step: 1 },
    },
    {
      key: "iterations", goField: "Iterations", goType: "float64", kind: "number", label: "Iterations",
      description: "Steps of the pattern. Fractions fade the next step in.",
      default: 6, range: [0, 16], slider: { min: 0, max: 12, step: 0.5 },
    },
    {
      key: "scale", goField: "Scale", goType: "float64", kind: "number", label: "Scale",
      description: "Zoom of the pattern.",
      default: 1.2, range: [0.1, 4], slider: { min: 0.5, max: 2.5, step: 0.05 },
    },
    {
      key: "wavelengthOffset", goField: "WavelengthOffset", goType: "float64", kind: "number", label: "Wavelength offset",
      description: "Base wavelength, in nanometres, of the spectral palette.",
      default: 500, range: [300, 800], slider: { min: 380, max: 700, step: 5 },
    },
    {
      key: "wavelengthRange", goField: "WavelengthRange", goType: "float64", kind: "number", label: "Wavelength range",
      description: "Spread of wavelengths across the pattern, in nanometres.",
      default: 80, range: [0, 400], slider: { min: 0, max: 200, step: 5 },
    },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "Animation speed. Changing it never makes the wave jump.",
      default: 1, range: [0, 10], slider: { min: 0, max: 4, step: 0.05 },
    },
    {
      key: "timeScale", goField: "TimeScale", goType: "float64", kind: "number", label: "Time scale",
      description: "reacticx's time multiplier inside the pattern; the clock runs at Speed.",
      default: 0.6, range: [0, 5], slider: { min: 0, max: 2, step: 0.05 },
    },
    {
      key: "borderWidth", goField: "BorderWidth", goType: "float64", kind: "number", label: "Border width",
      description: "Border thickness in DIPs. 0 draws no border.",
      default: 0, range: [0, 100], slider: { min: 0, max: 20, step: 0.5 },
    },
    {
      key: "borderColor", goField: "BorderColor", kind: "color", label: "Border colour",
      description: "Border colour: #rgb or #rrggbb.", default: "#c0c0c0",
      swatches: [
        { label: "Silver", value: "#c0c0c0" }, { label: "White", value: "#ffffff" },
        { label: "Ember", value: "#f97316" }, { label: "Violet", value: "#8b5cf6" },
      ],
    },
    {
      key: "borderGlow", goField: "BorderGlow", goType: "float64", kind: "number", label: "Border glow",
      description: "Strength of the glow just inside the border.",
      default: 0, range: [0, 4], slider: { min: 0, max: 2, step: 0.05 },
    },
    {
      key: "glowRadius", goField: "GlowRadius", goType: "float64", kind: "number", label: "Glow radius",
      description: "Width of the glow in DIPs.",
      default: 12, range: [0, 100], slider: { min: 0, max: 40, step: 1 },
    },
    {
      key: "brightness", goField: "Brightness", goType: "float64", kind: "number", label: "Brightness",
      description: "Brightness of the wave.",
      default: 1, range: [0, 3], slider: { min: 0, max: 2, step: 0.05 },
    },
    {
      key: "color0", goField: "Color0", kind: "color", optional: true, label: "Colour 0",
      description: "First custom colour. All three empty keeps the spectrum.", default: "",
      swatches: [
        { label: "Sunset", value: "#ff6b35" }, { label: "Ocean", value: "#00f5d4" },
        { label: "Neon", value: "#f72585" },
      ],
    },
    {
      key: "color1", goField: "Color1", kind: "color", optional: true, label: "Colour 1",
      description: "Middle custom colour.", default: "",
      swatches: [
        { label: "Sunset", value: "#f7c59f" }, { label: "Ocean", value: "#00bbf9" },
        { label: "Neon", value: "#b5179e" },
      ],
    },
    {
      key: "color2", goField: "Color2", kind: "color", optional: true, label: "Colour 2",
      description: "Last custom colour.", default: "",
      swatches: [
        { label: "Sunset", value: "#3a0ca3" }, { label: "Ocean", value: "#023e8a" },
        { label: "Neon", value: "#4cc9f0" },
      ],
    },
    {
      key: "paused", goField: "Paused", kind: "boolean", label: "Paused",
      description: "Freezes the animation.", default: false,
    },
  ],
  usage: [
    {
      title: "A wave",
      code: `p := spectral.DefaultProps()
p.Width = 320
p.Height = 72
p.BorderRadius = 24
p.BorderWidth = 2
p.BorderGlow = 1
spectral.Wave(p)`,
    },
    {
      title: "Custom colours and runtime props",
      description:
        "Give WaveFunc a function: it runs for every frame the wave draws, so read signals with Peek and the wave follows them. Color0, Color1 and Color2 replace the spectrum when all three are set.",
      code: `speed := ui.NewSignal(1.0)
paused := ui.NewSignal(false)

spectral.WaveFunc(func() spectral.Props {
	p := spectral.DefaultProps()
	p.Width = 320 // read once, as the wave is built
	p.Speed = speed.Peek()
	p.Paused = paused.Peek()
	p.Color0 = "#ff6b35"
	p.Color1 = "#f7c59f"
	p.Color2 = "#3a0ca3"
	return p
})

ui.Slider(speed, 0, 4).Label("Speed")`,
    },
  ],
  notes: [
    { title: "GPU", body: "The wave is a fragment shader: a Julia-set-like iteration (16 steps at most) coloured by wavelength, plus a rounded-rectangle mask, border and glow. The CPU does nothing." },
    { title: "CPU renderers", body: "Where MyGo draws on the CPU (a virtual machine without a GPU, ui.Tester), shaders run interpreted and slowly, so the wave draws a still, cheap pattern once instead, with no animation." },
    { title: "Iterations are fractional", body: "The shader loop has a constant bound; Iterations fades each step in, so 6.5 blends the seventh step halfway instead of popping as reacticx's int() cast did." },
    { title: "Border follows the corners", body: "reacticx measured the border from the square edges and clipped the corners separately. Here the border and glow follow the rounded rectangle, so they stay even around a pill." },
    { title: "Speed and TimeScale", body: "The clock runs at Speed and the shader multiplies that time by TimeScale, reacticx's own time multiplier. The product is how fast the pattern moves." },
    { title: "Paused", body: "A paused wave stands still but keeps its frame loop running, so resuming shows at once and it still costs a little GPU time." },
    { title: "No time jumps", body: "The animation clock counts a stalled frame, such as a hidden window, for at most 100 ms." },
  ],
};
