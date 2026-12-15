import type { ComponentDef } from "../types";
import { EnergyOrbPreview } from "./Preview";

// Keep this in step with energy/energyconf/energyconf.go: tests in
// registry.test.ts compare the field names, types, defaults and ranges with
// the Go source.
export const energyOrb: ComponentDef = {
  slug: "energy-orb",
  title: "Energy Orb",
  summary: "A glowing core whose ripples pulse outward, blended between three colours.",
  goPackage: "energy",
  goDir: "energy",
  goFunc: "Orb",
  origin: { name: "reacticx Energy Orb", url: "https://www.reacticx.com/components/energy-orb" },
  playgroundValues: { width: 360, height: 360 },
  thumbnailValues: { width: 200, height: 200 },
  Preview: EnergyOrbPreview,
  props: [
    {
      key: "width", goField: "Width", goType: "float32", kind: "number", label: "Width",
      description: "Width in DIPs.", note: "Read once, when the orb is built, because it sets the layout.",
      default: 400, range: [1, 4096], slider: { min: 120, max: 480, step: 10 },
    },
    {
      key: "height", goField: "Height", goType: "float32", kind: "number", label: "Height",
      description: "Height in DIPs.", note: "Read once, when the orb is built.",
      default: 400, range: [1, 4096], slider: { min: 120, max: 480, step: 10 },
    },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "Animation speed. Changing it never makes the orb jump.",
      default: 1, range: [0, 10], slider: { min: 0, max: 4, step: 0.05 },
    },
    {
      key: "intensity", goField: "Intensity", goType: "float64", kind: "number", label: "Intensity",
      description: "Brightness of the glow.",
      default: 2, range: [0, 5], slider: { min: 0, max: 4, step: 0.05 },
    },
    {
      key: "glowRadius", goField: "GlowRadius", goType: "float64", kind: "number", label: "Glow radius",
      description: "Radius the glow fades out at, as a fraction of the height.",
      default: 0.45, range: [0, 1], slider: { min: 0, max: 1, step: 0.01 },
    },
    {
      key: "color0", goField: "Color0", kind: "color", label: "Colour 0",
      description: "First colour: #rgb or #rrggbb.", default: "#4D80FF",
      swatches: [
        { label: "Default", value: "#4D80FF" }, { label: "Amber", value: "#FFF3B0" },
        { label: "Ocean", value: "#BDE0FE" }, { label: "Rose", value: "#FFE5EC" },
      ],
    },
    {
      key: "color1", goField: "Color1", kind: "color", optional: true, label: "Colour 1",
      description: "Second colour. Unset falls back to Colour 0.", default: "#FF4D80",
      swatches: [
        { label: "Default", value: "#FF4D80" }, { label: "Amber", value: "#FFD166" },
        { label: "Ocean", value: "#48CAE4" }, { label: "Rose", value: "#FF8FAB" },
      ],
    },
    {
      key: "color2", goField: "Color2", kind: "color", optional: true, label: "Colour 2",
      description: "Third colour. Unset falls back to Colour 0.", default: "#80FF4D",
      swatches: [
        { label: "Default", value: "#80FF4D" }, { label: "Amber", value: "#FFB703" },
        { label: "Ocean", value: "#023E8A" }, { label: "Rose", value: "#9D0208" },
      ],
    },
    {
      key: "paused", goField: "Paused", kind: "boolean", label: "Paused",
      description: "Freezes the animation.", default: false,
    },
  ],
  usage: [
    {
      title: "A 300 DIP amber orb",
      code: `p := energy.DefaultProps()
p.Width, p.Height = 300, 300
p.Intensity = 0.8
p.Color0, p.Color1, p.Color2 = "#FFF3B0", "#FFD166", "#FFB703"
energy.Orb(p)`,
    },
    {
      title: "Props that change at runtime",
      description:
        "Give OrbFunc a function. It runs for every frame the orb draws, so read signals with Peek and the orb follows them.",
      code: `speed := ui.NewSignal(1.0)
paused := ui.NewSignal(false)

energy.OrbFunc(func() energy.Props {
	p := energy.DefaultProps()
	p.Width = 360 // read once, as the orb is built
	p.Height = 360
	p.Speed = speed.Peek()
	p.Paused = paused.Peek()
	return p
})

ui.Slider(speed, 0, 4).Label("Speed")`,
    },
  ],
  notes: [
    { title: "GPU", body: "The orb is a fragment shader: a ripple ring, two slow colour mixes and a soft rim. It costs the GPU a handful of trig operations a pixel and the CPU nothing." },
    { title: "CPU renderers", body: "Where MyGo draws on the CPU (a virtual machine without a GPU, ui.Tester), shaders run interpreted, so the orb is drawn once as a still frame instead, with no animation." },
    { title: "Round at any size", body: "As in the original, the distance is measured from the centre and scaled by the height, so the orb stays round in a wide or tall box and is centred in it." },
    { title: "Three colours", body: "reacticx takes a colours array. Here they are Color0, Color1 and Color2; an unset or invalid Color1 or Color2 falls back to Color0, as the original's colours[1] || colours[0] does." },
    { title: "Glow radius", body: "The glow fades from the centre out to GlowRadius, a fraction of the height. Values above 0.2 reverse the smoothstep's edges, which GPUs and the CPU renderer both read as a fade outward." },
    { title: "Premultiplied", body: "The original returns straight colour; MyGo shaders return premultiplied colour, so the port multiplies the colour by the alpha. The result over a background is the same." },
    { title: "Paused", body: "A paused orb stands still but keeps its frame loop running, so resuming shows at once and it still costs a little GPU time." },
    { title: "No time jumps", body: "The animation clock counts a stalled frame, such as a hidden window, for at most 100 ms." },
  ],
};
