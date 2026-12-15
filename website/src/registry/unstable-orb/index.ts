import type { ComponentDef } from "../types";
import { UnstableOrbPreview } from "./Preview";

// Keep this in step with unstable/unstableconf/unstableconf.go: tests in
// registry.test.ts compare the field names, types, defaults and ranges with
// the Go source.
export const unstableOrb: ComponentDef = {
  slug: "unstable-orb",
  title: "Unstable Orb",
  summary: "A soft, drifting orb of three hue-shiftable colours, its surface distorted by noise.",
  goPackage: "unstable",
  goDir: "unstable",
  goFunc: "Orb",
  origin: { name: "reacticx Unstable Orb", url: "https://www.reacticx.com/components/unstable_orb" },
  playgroundValues: { width: 360, height: 260, intensity: 0.6, colorShift: 10 },
  thumbnailValues: { width: 300, height: 200 },
  Preview: UnstableOrbPreview,
  props: [
    {
      key: "width", goField: "Width", goType: "float32", kind: "number", label: "Width",
      description: "Width of the orb in DIPs.", note: "Read once, when the orb is built, because it sets the layout.",
      default: 200, range: [1, 4096], slider: { min: 120, max: 480, step: 10 },
    },
    {
      key: "height", goField: "Height", goType: "float32", kind: "number", label: "Height",
      description: "Height of the orb in DIPs.", note: "Read once, when the orb is built.",
      default: 200, range: [1, 4096], slider: { min: 80, max: 360, step: 10 },
    },
    {
      key: "colorShift", goField: "ColorShift", goType: "float64", kind: "number", label: "Color shift",
      description: "Rotates the hue of the three colours, in degrees.",
      default: 0, range: [-360, 360], slider: { min: -180, max: 180, step: 1 },
    },
    {
      key: "intensity", goField: "Intensity", goType: "float64", kind: "number", label: "Intensity",
      description: "Distortion of the orb's surface. reacticx calls it intensity and tweens it; here it applies at once.",
      default: 0.2, range: [0, 3], slider: { min: 0, max: 3, step: 0.05 },
    },
    {
      key: "background", goField: "Background", kind: "color", label: "Background",
      description: "Background colour behind the orb: #rgb or #rrggbb. Black leaves the corners transparent.",
      default: "#000000",
      swatches: [
        { label: "Black", value: "#000000" }, { label: "White", value: "#ffffff" },
        { label: "Midnight", value: "#0b1026" }, { label: "Cream", value: "#f5efe6" },
      ],
    },
    {
      key: "color1", goField: "Color1", kind: "color", label: "Colour 1",
      description: "First orb colour (reacticx's colors[0]).", default: "#9C43FE",
      swatches: [
        { label: "Violet", value: "#9C43FE" }, { label: "Ember", value: "#ed5d1f" },
        { label: "Ocean", value: "#00f5d4" }, { label: "Neon", value: "#f72585" },
      ],
    },
    {
      key: "color2", goField: "Color2", kind: "color", label: "Colour 2",
      description: "Second orb colour (colors[1]).", default: "#4CC2E9",
      swatches: [
        { label: "Cyan", value: "#4CC2E9" }, { label: "Gold", value: "#FFD84D" },
        { label: "Sky", value: "#00bbf9" }, { label: "Magenta", value: "#b5179e" },
      ],
    },
    {
      key: "color3", goField: "Color3", kind: "color", label: "Colour 3",
      description: "Third orb colour (colors[2]).", default: "#101499",
      swatches: [
        { label: "Indigo", value: "#101499" }, { label: "Rust", value: "#9c4f03" },
        { label: "Deep blue", value: "#023e8a" }, { label: "Blue", value: "#4cc9f0" },
      ],
    },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "Animation speed. Changing it never makes the orb jump.",
      default: 1, range: [0, 10], slider: { min: 0, max: 4, step: 0.05 },
    },
    {
      key: "paused", goField: "Paused", kind: "boolean", label: "Paused",
      description: "Freezes the animation.", default: false,
    },
  ],
  usage: [
    {
      title: "An orb",
      code: `p := unstable.DefaultProps()
p.Width = 360
p.Height = 240
p.Intensity = 0.6
p.ColorShift = 10
unstable.Orb(p)`,
    },
    {
      title: "Custom colours and runtime props",
      description:
        "Give OrbFunc a function: it runs for every frame the orb draws, so read signals with Peek and the orb follows them. Width and Height are read once, as the orb is built.",
      code: `intensity := ui.NewSignal(0.6)
paused := ui.NewSignal(false)

unstable.OrbFunc(func() unstable.Props {
	p := unstable.DefaultProps()
	p.Width = 360 // read once, as the orb is built
	p.Height = 240
	p.Intensity = intensity.Peek()
	p.Paused = paused.Peek()
	p.Color1 = "#ed5d1f"
	p.Color2 = "#FFD84D"
	p.Color3 = "#9c4f03"
	return p
})

ui.Slider(intensity, 0, 3).Label("Intensity")`,
    },
  ],
  notes: [
    { title: "GPU", body: "The orb is a fragment shader: 3D simplex noise shapes the sphere, two moving lights give it depth, and a YIQ hue rotation tints the three colours. The CPU does nothing." },
    { title: "CPU renderers", body: "Where MyGo draws on the CPU (a virtual machine without a GPU, ui.Tester), shaders run interpreted and slowly, so the orb draws a still, cheap sphere once instead, with no animation." },
    { title: "Colours", body: "reacticx takes one colors array of three hex strings; Go has no tuple prop, so they are Color1, Color2 and Color3. The background is its own colour, as in the original." },
    { title: "Intensity", body: "reacticx eases intensity over 400 ms with reanimated. This port reads it every frame and applies it at once, so a slider follows your finger exactly." },
    { title: "Paused", body: "A paused orb stands still but keeps its frame loop running, so resuming shows at once and it still costs a little GPU time." },
    { title: "No time jumps", body: "The animation clock counts a stalled frame, such as a hidden window, for at most 100 ms." },
  ],
};
