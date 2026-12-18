import type { ComponentDef } from "../types";
import { AppleIntelligencePreview } from "./Preview";

// Keep this in step with appleintelligence/appleintelligenceconf/appleintelligenceconf.go:
// tests in registry.test.ts compare the field names, types, defaults and ranges
// with the Go source.
export const appleIntelligence: ComponentDef = {
  slug: "apple-intelligence",
  title: "Apple Intelligence",
  summary: "A glowing glass panel with a wavy distortion, noise-roughened colour border and orbiting shimmer.",
  goPackage: "appleintelligence",
  goDir: "appleintelligence",
  goFunc: "AppleIntelligence",
  origin: { name: "reacticx Apple Intelligence", url: "https://www.reacticx.com/components/apple-intelligence" },
  playgroundValues: { width: 420, height: 250 },
  thumbnailValues: { width: 240, height: 150 },
  Preview: AppleIntelligencePreview,
  props: [
    {
      key: "width", goField: "Width", goType: "float32", kind: "number", label: "Width",
      description: "Width in DIPs.", note: "Read once, when the overlay is built, because it sets the layout.",
      default: 320, range: [1, 4096], slider: { min: 160, max: 640, step: 10 },
    },
    {
      key: "height", goField: "Height", goType: "float32", kind: "number", label: "Height",
      description: "Height in DIPs.", note: "Read once, when the overlay is built.",
      default: 200, range: [1, 4096], slider: { min: 100, max: 400, step: 10 },
    },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "Animation speed. Changing it never makes the overlay jump.", default: 1, range: [0, 10],
      slider: { min: 0, max: 4, step: 0.05 },
    },
    {
      key: "intensity", goField: "Intensity", goType: "float64", kind: "number", label: "Intensity",
      description: "Strength of the overlay glow.", default: 1, range: [0, 1],
      slider: { min: 0, max: 1, step: 0.01 },
    },
    {
      key: "waveSpeed", goField: "WaveSpeed", goType: "float64", kind: "number", label: "Wave speed",
      description: "How fast the wave sweeps across the panel.", default: 10, range: [0, 50],
      slider: { min: 0, max: 30, step: 0.5 },
    },
    {
      key: "waveStrength", goField: "WaveStrength", goType: "float64", kind: "number", label: "Wave strength",
      description: "How strongly the wave bends the content.", default: 0.3, range: [0, 2],
      slider: { min: 0, max: 2, step: 0.01 },
    },
    {
      key: "waveOriginX", goField: "WaveOriginX", goType: "float64", kind: "number", label: "Wave origin X",
      description: "Wave origin across the width, as a fraction.", default: 0.5, range: [0, 1],
      slider: { min: 0, max: 1, step: 0.01 },
    },
    {
      key: "waveOriginY", goField: "WaveOriginY", goType: "float64", kind: "number", label: "Wave origin Y",
      description: "Wave origin down the height, as a fraction.", default: 1, range: [0, 1],
      slider: { min: 0, max: 1, step: 0.01 },
    },
    {
      key: "noiseScale", goField: "NoiseScale", goType: "float64", kind: "number", label: "Noise scale",
      description: "Frequency of the border noise.", default: 2, range: [0.1, 10],
      slider: { min: 0.1, max: 6, step: 0.1 },
    },
    {
      key: "noiseSpeed", goField: "NoiseSpeed", goType: "float64", kind: "number", label: "Noise speed",
      description: "How fast the border noise drifts.", default: 4, range: [0.1, 20],
      slider: { min: 0.1, max: 12, step: 0.1 },
    },
    {
      key: "noiseStrength", goField: "NoiseStrength", goType: "float64", kind: "number", label: "Noise strength",
      description: "How much the noise roughens the border.", default: 0.6, range: [0, 2],
      slider: { min: 0, max: 2, step: 0.01 },
    },
    {
      key: "glowSpeed", goField: "GlowSpeed", goType: "float64", kind: "number", label: "Glow speed",
      description: "How fast the border glow rotates.", default: 0.15, range: [0, 5],
      slider: { min: 0, max: 1, step: 0.01 },
    },
    {
      key: "glowSaturation", goField: "GlowSaturation", goType: "float64", kind: "number", label: "Glow saturation",
      description: "HSL saturation of the rainbow glow when no colours are set.", default: 0.85, range: [0, 1],
      slider: { min: 0, max: 1, step: 0.01 },
    },
    {
      key: "glowLightness", goField: "GlowLightness", goType: "float64", kind: "number", label: "Glow lightness",
      description: "HSL lightness of the rainbow glow when no colours are set.", default: 0.6, range: [0, 1],
      slider: { min: 0, max: 1, step: 0.01 },
    },
    {
      key: "shimmerAmount", goField: "ShimmerAmount", goType: "float64", kind: "number", label: "Shimmer amount",
      description: "How much the wave shimmer brightens the glow.", default: 0.3, range: [0, 2],
      slider: { min: 0, max: 1.5, step: 0.01 },
    },
    {
      key: "shimmerSpeed", goField: "ShimmerSpeed", goType: "float64", kind: "number", label: "Shimmer speed",
      description: "Speed of the shimmer oscillation.", default: 2.5, range: [0, 20],
      slider: { min: 0, max: 12, step: 0.1 },
    },
    {
      key: "borderMargin", goField: "BorderMargin", goType: "float64", kind: "number", label: "Border margin",
      description: "Inset of the glow border in DIPs.", default: 8, range: [0, 200],
      slider: { min: 0, max: 60, step: 1 },
    },
    {
      key: "borderSpread", goField: "BorderSpread", goType: "float64", kind: "number", label: "Border spread",
      description: "Softness of the glow border in DIPs.", default: 16, range: [0, 200],
      slider: { min: 0, max: 80, step: 1 },
    },
    {
      key: "borderRadius", goField: "BorderRadius", goType: "float64", kind: "number", label: "Border radius",
      description: "Corner radius in DIPs.", default: 44, range: [8, 512],
      slider: { min: 8, max: 160, step: 1 },
    },
    {
      key: "color0", goField: "Color0", kind: "color", optional: true, label: "Colour 0",
      description: "First custom glow colour. Empty (with the others) uses the HSL rainbow.", default: "",
      swatches: [
        { label: "Sunset", value: "#ff9500" }, { label: "Ocean", value: "#00c6ff" },
        { label: "Mint", value: "#30d158" },
      ],
    },
    {
      key: "color1", goField: "Color1", kind: "color", optional: true, label: "Colour 1",
      description: "Second custom glow colour. Empty fills the default palette when another colour is set.", default: "",
      swatches: [
        { label: "Sunset", value: "#ff2d55" }, { label: "Ocean", value: "#0a84ff" },
        { label: "Mint", value: "#00c6ff" },
      ],
    },
    {
      key: "color2", goField: "Color2", kind: "color", optional: true, label: "Colour 2",
      description: "Third custom glow colour. Empty fills the default palette when another colour is set.", default: "",
      swatches: [
        { label: "Sunset", value: "#af52de" }, { label: "Ocean", value: "#5e5ce6" },
        { label: "Mint", value: "#0a84ff" },
      ],
    },
    {
      key: "paused", goField: "Paused", kind: "boolean", label: "Paused",
      description: "Freezes the animation.", default: false,
    },
  ],
  usage: [
    {
      title: "A glowing panel",
      code: `p := appleintelligence.DefaultProps()
p.Width, p.Height = 420, 240
appleintelligence.AppleIntelligence(p)`,
    },
    {
      title: "Over an image",
      description: "Pass the content in Options.Image. Without one, the shader draws its built-in dark glass panel.",
      code: `img, _ := ui.DecodeBitmap(png)
p := appleintelligence.DefaultProps()
appleintelligence.AppleIntelligence(p, appleintelligence.Options{Image: img})`,
    },
    {
      title: "Props that change at runtime",
      description:
        "Give AppleIntelligenceFunc a function. It runs for every frame the overlay draws, so read signals with Peek and the overlay follows them.",
      code: `speed := ui.NewSignal(1.0)
paused := ui.NewSignal(false)

appleintelligence.AppleIntelligenceFunc(func() appleintelligence.Props {
	p := appleintelligence.DefaultProps()
	p.Width, p.Height = 420, 240 // read once, as the overlay is built
	p.Speed = speed.Peek()
	p.Paused = paused.Peek()
	return p
})

ui.Slider(speed, 0, 4).Label("Speed")`,
    },
  ],
  notes: [
    { title: "GPU", body: "The overlay is a fragment shader: a wave warp of the foreground, a 3D simplex noise border mask, an HSL or custom palette glow, a shimmer and a rounded-box clip. It costs the GPU one simplex noise lookup and a few trig operations a pixel." },
    { title: "CPU renderers", body: "Where MyGo draws on the CPU (a virtual machine without a GPU, ui.Tester), shaders run interpreted and slowly, so the overlay draws a still dark rounded panel with a soft glowing rim once, with no animation." },
    { title: "Content vs panel", body: "reacticx snapshots its children and applies the shader over them. MyGo has no child snapshot here, so the shader draws a built-in dark glass panel by default, or applies to an opaque image passed in Options.Image." },
    { title: "Flattened config", body: "reacticx takes nested wave, noise, glow, shimmer and border configs. Here they are flat props with the same names and defaults: WaveSpeed, WaveStrength, WaveOriginX/Y, NoiseScale, NoiseSpeed, NoiseStrength, GlowSpeed, GlowSaturation, GlowLightness, ShimmerAmount, ShimmerSpeed, BorderMargin, BorderSpread and BorderRadius." },
    { title: "Three colours", body: "reacticx takes a colors array of up to eight colours. Here they are Color0 to Color2; all empty uses the HSL rainbow, and a partial palette fills empty slots with #ff2d55, #af52de and #0a84ff." },
    { title: "Paused", body: "A paused overlay stands still but keeps its frame loop running, so resuming shows at once and it still costs a little GPU time." },
    { title: "No time jumps", body: "The animation clock counts a stalled frame, such as a hidden window, for at most 100 ms." },
  ],
};
