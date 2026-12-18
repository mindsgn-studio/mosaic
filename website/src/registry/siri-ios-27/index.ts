import type { ComponentDef } from "../types";
import { SiriIOS27Preview } from "./Preview";

// Keep this in step with sirios27/siriios27conf/siriios27conf.go: tests in
// registry.test.ts compare the field names, types, defaults and ranges with
// the Go source.
export const siriIos27: ComponentDef = {
  slug: "siri-ios-27",
  title: "Siri iOS 27",
  summary: "Glowing strands of rainbow or custom colour waving in a dark scene.",
  goPackage: "sirios27",
  goDir: "sirios27",
  goFunc: "SiriIOS27",
  origin: { name: "reacticx SiriIOS27", url: "https://www.reacticx.com/components/siri-ios-27" },
  playgroundValues: { width: 440, height: 210 },
  thumbnailValues: { width: 240, height: 120 },
  Preview: SiriIOS27Preview,
  props: [
    {
      key: "width", goField: "Width", goType: "float32", kind: "number", label: "Width",
      description: "Width in DIPs.", note: "Read once, when the wave is built, because it sets the layout.",
      default: 320, range: [1, 4096], slider: { min: 160, max: 640, step: 10 },
    },
    {
      key: "height", goField: "Height", goType: "float32", kind: "number", label: "Height",
      description: "Height in DIPs.", note: "Read once, when the wave is built.",
      default: 160, range: [1, 4096], slider: { min: 80, max: 360, step: 10 },
    },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "Animation speed. Changing it never makes the wave jump.", default: 1, range: [0, 10],
      slider: { min: 0, max: 4, step: 0.05 },
    },
    {
      key: "level", goField: "Level", goType: "float64", kind: "number", label: "Level",
      description: "Energy level: higher lifts the strands and brightens them.", default: 0.5, range: [0, 1],
      slider: { min: 0, max: 1, step: 0.01 },
    },
    {
      key: "amplitude", goField: "Amplitude", goType: "float64", kind: "number", label: "Amplitude",
      description: "Vertical amplitude of the waves.", default: 1, range: [0, 3],
      slider: { min: 0, max: 2, step: 0.01 },
    },
    {
      key: "thickness", goField: "Thickness", goType: "float64", kind: "number", label: "Thickness",
      description: "Thickness of each strand.", default: 1, range: [0.1, 4],
      slider: { min: 0.1, max: 3, step: 0.01 },
    },
    {
      key: "strandCount", goField: "StrandCount", goType: "float64", kind: "number", label: "Strand count",
      description: "How many strands to draw. Fractions fade the next strand in.", default: 4, range: [1, 8],
      slider: { min: 1, max: 8, step: 0.1 },
    },
    {
      key: "hueShift", goField: "HueShift", goType: "float64", kind: "number", label: "Hue shift",
      description: "Shifts the colour along each strand.", default: 0, range: [-1, 1],
      slider: { min: -1, max: 1, step: 0.01 },
    },
    {
      key: "exposure", goField: "Exposure", goType: "float64", kind: "number", label: "Exposure",
      description: "Exposure of the glow.", default: 1.45, range: [0.1, 5],
      slider: { min: 0.1, max: 4, step: 0.01 },
    },
    {
      key: "color0", goField: "Color0", kind: "color", optional: true, label: "Colour 0",
      description: "First custom colour. Empty (with the others) uses the rainbow spectrum.", default: "",
      swatches: [
        { label: "Ocean", value: "#00c6ff" }, { label: "Sunset", value: "#ff6a00" },
        { label: "Mint", value: "#2af598" }, { label: "Violet", value: "#fa71cd" },
      ],
    },
    {
      key: "color1", goField: "Color1", kind: "color", optional: true, label: "Colour 1",
      description: "Second custom colour. Empty fills the default ocean palette when another colour is set.", default: "",
      swatches: [
        { label: "Ocean", value: "#0072ff" }, { label: "Sunset", value: "#ee0979" },
        { label: "Mint", value: "#08aeea" }, { label: "Violet", value: "#c471f5" },
      ],
    },
    {
      key: "color2", goField: "Color2", kind: "color", optional: true, label: "Colour 2",
      description: "Third custom colour. Empty fills the default ocean palette when another colour is set.", default: "",
      swatches: [
        { label: "Ocean", value: "#00ffa3" }, { label: "Sunset", value: "#ffd200" },
        { label: "Mint", value: "#2af598" }, { label: "Violet", value: "#7873f5" },
      ],
    },
    {
      key: "paused", goField: "Paused", kind: "boolean", label: "Paused",
      description: "Freezes the animation.", default: false,
    },
  ],
  usage: [
    {
      title: "A Siri-style wave",
      code: `p := sirios27.DefaultProps()
p.Width, p.Height = 420, 200
p.Level = 0.7
sirios27.SiriIOS27(p)`,
    },
    {
      title: "Custom colours",
      description: "Set Color0 to Color2 to leave the rainbow spectrum; empty colours fill in the default ocean palette.",
      code: `p := sirios27.DefaultProps()
p.Color0, p.Color1, p.Color2 = "#ff6a00", "#ee0979", "#ffd200"
sirios27.SiriIOS27(p)`,
    },
    {
      title: "Props that change at runtime",
      description:
        "Give SiriIOS27Func a function. It runs for every frame the wave draws, so read signals with Peek and the wave follows them.",
      code: `speed := ui.NewSignal(1.0)
paused := ui.NewSignal(false)

sirios27.SiriIOS27Func(func() sirios27.Props {
	p := sirios27.DefaultProps()
	p.Width, p.Height = 420, 200 // read once, as the wave is built
	p.Speed = speed.Peek()
	p.Paused = paused.Peek()
	return p
})

ui.Slider(speed, 0, 4).Label("Speed")`,
    },
  ],
  notes: [
    { title: "GPU", body: "The wave is a fragment shader: up to eight strands, each two sines, with an exponential glow and a spectrum or custom palette. It costs the GPU a handful of trig operations a pixel and the CPU nothing." },
    { title: "CPU renderers", body: "Where MyGo draws on the CPU (a virtual machine without a GPU, ui.Tester), shaders run interpreted and slowly, so the wave draws two still strands once, with no animation." },
    { title: "Three colours", body: "reacticx takes a colors array of up to eight colours. Here they are Color0, Color1 and Color2; all empty uses the rainbow spectrum, and a partial palette fills empty slots with the ocean defaults (#00c6ff, #0072ff, #00ffa3)." },
    { title: "Strand count", body: "The shader loops to the maximum of eight strands and fades each beyond StrandCount in smoothly, so a fractional count does not pop." },
    { title: "Premultiplied", body: "The original returns premultiplied colour from its SkSL shader. MyGo shaders return premultiplied colour too, so the port multiplies the colour by the alpha." },
    { title: "Paused", body: "A paused wave stands still but keeps its frame loop running, so resuming shows at once and it still costs a little GPU time." },
    { title: "No time jumps", body: "The animation clock counts a stalled frame, such as a hidden window, for at most 100 ms." },
  ],
};
