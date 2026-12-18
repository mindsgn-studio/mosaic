import type { ComponentDef } from "../types";
import { DiaTextPreview } from "./Preview";

// Keep this in step with diatext/diatextconf/diatextconf.go: tests in
// registry.test.ts compare the field names, types, defaults and ranges with
// the Go source.
export const diaText: ComponentDef = {
  slug: "dia-text",
  title: "Dia Text",
  summary: "Text revealed by a coloured gradient band sweeping across it, with optional cycling between words.",
  goPackage: "diatext",
  goDir: "diatext",
  goFunc: "DiaText",
  origin: { name: "reacticx DiaText", url: "https://www.reacticx.com/components/dia-text" },
  playgroundValues: {
    text: "beautiful.", text2: "effortless.", text3: "memorable.",
    loop: true, loopDelay: 900, bandRatio: 0.7, baseColor: "#f6f3ec",
  },
  thumbnailValues: { text: "beautiful.", text2: "effortless.", text3: "memorable.", loop: true, baseColor: "#f6f3ec" },
  Preview: DiaTextPreview,
  props: [
    {
      key: "text", goField: "Text", kind: "text", label: "Text",
      description: "The first word, or the only word.", default: "Dia Text",
    },
    {
      key: "text2", goField: "Text2", kind: "text", label: "Text 2",
      description: "The second word. Empty skips it.", default: "",
    },
    {
      key: "text3", goField: "Text3", kind: "text", label: "Text 3",
      description: "The third word. Empty skips it.", default: "",
    },
    {
      key: "color0", goField: "Color0", kind: "color", label: "Colour 0",
      description: "First sweep colour.", default: "#c679c4",
      swatches: [
        { label: "Default", value: "#c679c4" }, { label: "Sunset", value: "#ff7a18" },
        { label: "Ocean", value: "#00c2ff" }, { label: "Mono", value: "#ffffff" },
      ],
    },
    {
      key: "color1", goField: "Color1", kind: "color", label: "Colour 1",
      description: "Second sweep colour.", default: "#fa3d1d",
      swatches: [
        { label: "Default", value: "#fa3d1d" }, { label: "Sunset", value: "#ff3d77" },
        { label: "Ocean", value: "#0358f7" }, { label: "Mono", value: "#bdbdbd" },
      ],
    },
    {
      key: "color2", goField: "Color2", kind: "color", label: "Colour 2",
      description: "Third sweep colour.", default: "#ffb005",
      swatches: [
        { label: "Default", value: "#ffb005" }, { label: "Sunset", value: "#ffb005" },
        { label: "Ocean", value: "#7b61ff" }, { label: "Mono", value: "#8a8a8a" },
      ],
    },
    {
      key: "color3", goField: "Color3", kind: "color", label: "Colour 3",
      description: "Fourth sweep colour.", default: "#e1e1fe",
      swatches: [
        { label: "Default", value: "#e1e1fe" }, { label: "Sunset", value: "#ffe29a" },
        { label: "Ocean", value: "#b8f2ff" }, { label: "Mono", value: "#e8e8e8" },
      ],
    },
    {
      key: "color4", goField: "Color4", kind: "color", label: "Colour 4",
      description: "Fifth sweep colour.", default: "#0358f7",
      swatches: [
        { label: "Default", value: "#0358f7" }, { label: "Sunset", value: "#7a2cff" },
        { label: "Ocean", value: "#0a7f6b" }, { label: "Mono", value: "#5c5c5c" },
      ],
    },
    {
      key: "baseColor", goField: "BaseColor", kind: "color", label: "Base color",
      description: "The resting text colour.", default: "#111111",
      swatches: [
        { label: "Ink", value: "#111111" }, { label: "Paper", value: "#f6f3ec" },
        { label: "Butter", value: "#ffc21a" }, { label: "Sky", value: "#2e8bff" },
      ],
    },
    {
      key: "duration", goField: "Duration", goType: "float64", kind: "number", label: "Duration",
      description: "Sweep length in milliseconds.", default: 1500, range: [50, 20000],
      slider: { min: 200, max: 5000, step: 50 },
    },
    {
      key: "delay", goField: "Delay", goType: "float64", kind: "number", label: "Delay",
      description: "Wait before the sweep in milliseconds.", default: 0, range: [0, 10000],
      slider: { min: 0, max: 2000, step: 50 },
    },
    {
      key: "loop", goField: "Loop", kind: "boolean", label: "Loop",
      description: "Repeats the sweep, and cycles the words when there are several.", default: false,
    },
    {
      key: "loopDelay", goField: "LoopDelay", goType: "float64", kind: "number", label: "Loop delay",
      description: "Wait after a sweep in milliseconds.", default: 500, range: [0, 10000],
      slider: { min: 0, max: 2000, step: 50 },
    },
    {
      key: "bandRatio", goField: "BandRatio", goType: "float64", kind: "number", label: "Band ratio",
      description: "Sweep band width as a fraction of the text width.", default: 0.34, range: [0.05, 1],
      slider: { min: 0.05, max: 1, step: 0.01 },
    },
    {
      key: "autoPlay", goField: "AutoPlay", kind: "boolean", label: "Auto play",
      description: "Runs the sweep. False shows the resting colour.", default: true,
    },
    {
      key: "fontSize", goField: "FontSize", goType: "float64", kind: "number", label: "Font size",
      description: "Font size in DIPs.", note: "Read once, when the component is built, because it sets the height.",
      default: 48, range: [8, 400], slider: { min: 16, max: 96, step: 1 },
    },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "Animation speed. Changing it never makes the sweep jump.", default: 1, range: [0, 10],
      slider: { min: 0, max: 4, step: 0.05 },
    },
    {
      key: "paused", goField: "Paused", kind: "boolean", label: "Paused",
      description: "Freezes the animation.", default: false,
    },
  ],
  usage: [
    {
      title: "A single word",
      description: "The component fills the width its parent gives it. Wrap it in a box with a size.",
      code: `p := diatext.DefaultProps()
p.Text = "beautiful."
p.BaseColor = "#f6f3ec"
diatext.DiaText(p)`,
    },
    {
      title: "Cycling words",
      description: "Put up to three words in Text, Text2 and Text3 and turn Loop on. After each sweep the current word exits, the next enters, and the sweep starts again.",
      code: `p := diatext.DefaultProps()
p.Text, p.Text2, p.Text3 = "beautiful.", "effortless.", "memorable."
p.Loop = true
p.LoopDelay = 900
p.BaseColor = "#f6f3ec"
p.BandRatio = 0.7
diatext.DiaText(p)`,
    },
    {
      title: "Props that change at runtime",
      description:
        "Give DiaTextFunc a function. It runs for every frame the component draws, so read signals with Peek and the component follows them.",
      code: `paused := ui.NewSignal(false)
base := ui.NewSignal("#f6f3ec")

diatext.DiaTextFunc(func() diatext.Props {
	p := diatext.DefaultProps()
	p.Text = "beautiful."
	p.BaseColor = base.Peek()
	p.Paused = paused.Peek()
	return p
})`,
    },
  ],
  notes: [
    {
      title: "Three words",
      body: "reacticx's text prop takes a string or an array of strings. Here the first three words are Text, Text2 and Text3; empty ones are skipped. A fourth word is not supported yet.",
    },
    {
      title: "Gradient per glyph",
      body: "The original masks a moving LinearGradient with the text. MyGo has no text mask, so the port samples the same gradient at each glyph's centre and paints the glyph in that colour. The sweep and colours match; the gradient is per glyph, not per pixel.",
    },
    {
      title: "Auto play off",
      body: "With AutoPlay false the original leaves the text transparent. This port shows the resting BaseColor instead, so the text stays readable.",
    },
    {
      title: "Loop and words",
      body: "Loop repeats a single word's sweep after LoopDelay. With several words it also exits the current word, enters the next, and sweeps it, using reacticx's 260 ms exit, 380 ms enter and cubic-bezier(0.22, 1, 0.36, 1) swap easing.",
    },
    {
      title: "Paused",
      body: "Paused freezes the sweep and word cycle but keeps the frame loop going, so unpausing shows at once.",
    },
    {
      title: "Reduce Motion",
      body: "The website preview shows the resting colour with no sweep when the visitor prefers reduced motion. In an app, read ui.Painter.ReduceMotion or pass Paused.",
    },
    {
      title: "No time jumps",
      body: "The animation clock counts a stalled frame, such as a hidden window, for at most 100 ms.",
    },
  ],
};
