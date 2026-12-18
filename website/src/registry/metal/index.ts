import type { ComponentDef } from "../types";
import { MetalPreview } from "./Preview";

// Keep this in step with metal/metalconf/metalconf.go: tests in
// registry.test.ts compare the field names, types, defaults and ranges with
// the Go source.
export const metal: ComponentDef = {
  slug: "metal",
  title: "Metal",
  summary: "A rounded metallic border with banded colour, bevel shading and an orbiting specular highlight.",
  goPackage: "metal",
  goDir: "metal",
  goFunc: "Metal",
  origin: { name: "reacticx Metal", url: "https://www.reacticx.com/components/metal" },
  playgroundValues: { width: 180, height: 180, borderRadius: 90, borderWidth: 6 },
  thumbnailValues: { width: 100, height: 100, borderRadius: 50, borderWidth: 5 },
  Preview: MetalPreview,
  props: [
    {
      key: "width", goField: "Width", goType: "float32", kind: "number", label: "Width",
      description: "Width in DIPs.", note: "Read once, when the border is built, because it sets the layout.",
      default: 120, range: [1, 4096], slider: { min: 60, max: 320, step: 10 },
    },
    {
      key: "height", goField: "Height", goType: "float32", kind: "number", label: "Height",
      description: "Height in DIPs.", note: "Read once, when the border is built.",
      default: 120, range: [1, 4096], slider: { min: 60, max: 320, step: 10 },
    },
    {
      key: "borderWidth", goField: "BorderWidth", goType: "float64", kind: "number", label: "Border width",
      description: "Thickness of the border in DIPs.", default: 2, range: [0.5, 100],
      slider: { min: 0.5, max: 24, step: 0.5 },
    },
    {
      key: "borderRadius", goField: "BorderRadius", goType: "float64", kind: "number", label: "Border radius",
      description: "Corner radius in DIPs. Values past half the shorter side become a circle or pill.",
      default: 60, range: [0, 4096], slider: { min: 0, max: 240, step: 1 },
    },
    {
      key: "softness", goField: "Softness", goType: "float64", kind: "number", label: "Softness",
      description: "Edge feathering of the border in DIPs.", default: 1, range: [0.01, 32],
      slider: { min: 0.01, max: 8, step: 0.01 },
    },
    {
      key: "opacity", goField: "Opacity", goType: "float64", kind: "number", label: "Opacity",
      description: "Overall border opacity.", default: 1, range: [0, 1],
      slider: { min: 0, max: 1, step: 0.01 },
    },
    {
      key: "glow", goField: "Glow", goType: "float64", kind: "number", label: "Glow",
      description: "Outward bloom around the border; 0 disables it.", note: "Changing whether Glow is zero changes the canvas padding, so it takes effect at build.",
      default: 0.35, range: [0, 4], slider: { min: 0, max: 2, step: 0.01 },
    },
    {
      key: "sheen", goField: "Sheen", goType: "float64", kind: "number", label: "Sheen",
      description: "Strength of the specular highlight that orbits the border.", default: 0.35, range: [0, 4],
      slider: { min: 0, max: 2, step: 0.01 },
    },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "Animation speed. Changing it never makes the border jump.", default: 1, range: [0, 10],
      slider: { min: 0, max: 4, step: 0.05 },
    },
    {
      key: "bands", goField: "Bands", goType: "float64", kind: "number", label: "Bands",
      description: "How many times the palette repeats around the border.", default: 3, range: [0.1, 16],
      slider: { min: 0.5, max: 8, step: 0.1 },
    },
    {
      key: "sharpness", goField: "Sharpness", goType: "float64", kind: "number", label: "Sharpness",
      description: "Transition hardness between stops; higher gives crisp chrome banding.", default: 2.2, range: [0.1, 20],
      slider: { min: 0.1, max: 10, step: 0.1 },
    },
    {
      key: "distortion", goField: "Distortion", goType: "float64", kind: "number", label: "Distortion",
      description: "Strength of the noise warp applied to the bands.", default: 0.35, range: [0, 2],
      slider: { min: 0, max: 1.5, step: 0.01 },
    },
    {
      key: "noiseScale", goField: "NoiseScale", goType: "float64", kind: "number", label: "Noise scale",
      description: "Frequency of the noise warp; smaller gives broader reflections.", default: 1, range: [0.05, 10],
      slider: { min: 0.1, max: 4, step: 0.01 },
    },
    {
      key: "bevel", goField: "Bevel", goType: "float64", kind: "number", label: "Bevel",
      description: "Cross section shading: 0 is a flat line, 1 a rounded wire.", default: 0.6, range: [0, 1],
      slider: { min: 0, max: 1, step: 0.01 },
    },
    {
      key: "contrast", goField: "Contrast", goType: "float64", kind: "number", label: "Contrast",
      description: "Gamma applied to the final colour; above 1 deepens the darks.", default: 1.2, range: [0.1, 5],
      slider: { min: 0.5, max: 3, step: 0.05 },
    },
    {
      key: "direction", goField: "Direction", goType: "float64", kind: "number", label: "Direction",
      description: "Rotates the pattern around the border in degrees.", default: 0, range: [-360, 360],
      slider: { min: -180, max: 180, step: 1 },
    },
    {
      key: "color0", goField: "Color0", kind: "color", label: "Colour 0",
      description: "First palette stop: #rgb or #rrggbb.", default: "#28304a",
      swatches: [
        { label: "Chromatic", value: "#28304a" }, { label: "Silver", value: "#c2cad2" },
        { label: "Gold", value: "#c79b45" }, { label: "Oil", value: "#00e5ff" },
      ],
    },
    {
      key: "color1", goField: "Color1", kind: "color", label: "Colour 1",
      description: "Second palette stop.", default: "#9fe8ff",
      swatches: [
        { label: "Chromatic", value: "#9fe8ff" }, { label: "Silver", value: "#ffffff" },
        { label: "Gold", value: "#fff6d0" }, { label: "Oil", value: "#f3e9ff" },
      ],
    },
    {
      key: "color2", goField: "Color2", kind: "color", label: "Colour 2",
      description: "Third palette stop.", default: "#ffffff",
      swatches: [
        { label: "Chromatic", value: "#ffffff" }, { label: "Silver", value: "#8d959e" },
        { label: "Gold", value: "#e0b25c" }, { label: "Oil", value: "#ff2fd0" },
      ],
    },
    {
      key: "color3", goField: "Color3", kind: "color", label: "Colour 3",
      description: "Fourth palette stop.", default: "#ffc2d8",
      swatches: [
        { label: "Chromatic", value: "#ffc2d8" }, { label: "Silver", value: "#eef2f6" },
        { label: "Gold", value: "#fffbe8" }, { label: "Oil", value: "#7b3bff" },
      ],
    },
    {
      key: "color4", goField: "Color4", kind: "color", label: "Colour 4",
      description: "Fifth palette stop.", default: "#8f7bd6",
      swatches: [
        { label: "Chromatic", value: "#8f7bd6" }, { label: "Silver", value: "#3c4148" },
        { label: "Gold", value: "#4a3410" }, { label: "Oil", value: "#1a1140" },
      ],
    },
    {
      key: "color5", goField: "Color5", kind: "color", label: "Colour 5",
      description: "Sixth palette stop.", default: "#2b2740",
      swatches: [
        { label: "Chromatic", value: "#2b2740" }, { label: "Silver", value: "#454b52" },
        { label: "Gold", value: "#553d16" }, { label: "Oil", value: "#1d1235" },
      ],
    },
    {
      key: "paused", goField: "Paused", kind: "boolean", label: "Paused",
      description: "Freezes the animation.", default: false,
    },
  ],
  usage: [
    {
      title: "A metallic border around content",
      description: "The children functions draw inside the border; pass none for the border alone.",
      code: `p := metal.DefaultProps()
p.Width, p.Height = 140, 140
p.BorderRadius = 70
p.BorderWidth = 5
metal.Metal(p, func() {
	ui.Text("♥")
})`,
    },
    {
      title: "Props that change at runtime",
      description:
        "Give MetalFunc a function. It runs for every frame the border draws, so read signals with Peek and the border follows them.",
      code: `speed := ui.NewSignal(1.0)
paused := ui.NewSignal(false)

metal.MetalFunc(func() metal.Props {
	p := metal.DefaultProps()
	p.Width, p.Height = 140, 140 // read once, as the border is built
	p.Speed = speed.Peek()
	p.Paused = paused.Peek()
	return p
})

ui.Slider(speed, 0, 4).Label("Speed")`,
    },
  ],
  notes: [
    { title: "GPU", body: "The border is a fragment shader: a rounded-box distance field for the ring, two simplex noise lookups for the reflections, a six-stop palette ramp, bevel shading and an orbiting sheen. The CPU does no work per frame." },
    { title: "CPU renderers", body: "Where MyGo draws on the CPU (a virtual machine without a GPU, ui.Tester), shaders run interpreted and slowly, so the border is drawn once as a still ring shaded from Color0 to Color1, with no animation." },
    { title: "Six colours", body: "reacticx takes a colors array of two to eight stops. Here the six default stops are Color0 to Color5, so a palette is set one colour at a time. A custom array length is not yet supported." },
    { title: "Glow bleed", body: "As in the original, the canvas grows by max(BorderWidth*4, 8) DIPs on every side when Glow is on, so the bloom has room. Whether Glow is zero is read once, at build." },
    { title: "Direction", body: "Direction is in degrees and is converted to radians for the shader, as reacticx's helper does." },
    { title: "Premultiplied", body: "The original returns premultiplied colour from its SkSL shader. MyGo shaders return premultiplied colour too, so the port multiplies the colour by the alpha." },
    { title: "Paused", body: "A paused border stands still but keeps its frame loop running, so resuming shows at once and it still costs a little GPU time." },
    { title: "No time jumps", body: "The animation clock counts a stalled frame, such as a hidden window, for at most 100 ms." },
  ],
};
