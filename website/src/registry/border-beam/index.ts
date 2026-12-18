import type { ComponentDef } from "../types";
import { BorderBeamPreview } from "./Preview";

// Keep this in step with borderbeam/borderbeamconf/borderbeamconf.go: tests
// in registry.test.ts compare the fields, types, defaults and ranges with
// the Go source.
export const borderBeam: ComponentDef = {
  slug: "border-beam",
  title: "Border Beam",
  summary: "A beam of colour travels around a rounded card's border, leaving a soft glow and a dim resting edge.",
  goPackage: "borderbeam",
  goDir: "borderbeam",
  goFunc: "BorderBeam",
  origin: { name: "reacticx BorderBeam", url: "https://www.reacticx.com/components/border-beam" },
  playgroundValues: { width: 360, height: 190 },
  thumbnailValues: { width: 240, height: 140 },
  Preview: BorderBeamPreview,
  props: [
    {
      key: "width", goField: "Width", goType: "float32", kind: "number", label: "Width",
      description: "Card width in DIPs.", note: "Read once, when the component is built, because it sets the layout.",
      default: 320, range: [80, 1200], slider: { min: 200, max: 460, step: 1 },
    },
    {
      key: "height", goField: "Height", goType: "float32", kind: "number", label: "Height",
      description: "Card height in DIPs.", note: "Read once, when the component is built, because it sets the layout.",
      default: 180, range: [48, 800], slider: { min: 100, max: 240, step: 1 },
    },
    {
      key: "radius", goField: "Radius", goType: "float32", kind: "number", label: "Radius",
      description: "Corner radius in DIPs.", note: "Read once, when the component is built.",
      default: 16, range: [0, 200], slider: { min: 0, max: 60, step: 1 },
    },
    {
      key: "borderWidth", goField: "BorderWidth", goType: "float64", kind: "number", label: "Border width",
      description: "Core border width in DIPs.", default: 1.5, range: [0.25, 20],
      slider: { min: 0.5, max: 8, step: 0.1 },
    },
    {
      key: "glow", goField: "Glow", goType: "float64", kind: "number", label: "Glow",
      description: "Halo reach in DIPs.", default: 18, range: [0, 80],
      slider: { min: 0, max: 48, step: 1 },
    },
    {
      key: "duration", goField: "Duration", goType: "float64", kind: "number", label: "Duration",
      description: "One trip around the border in seconds.", default: 5, range: [0.1, 60],
      slider: { min: 0.5, max: 12, step: 0.1 },
    },
    {
      key: "beamLength", goField: "BeamLength", goType: "float64", kind: "number", label: "Beam length",
      description: "Beam arc as a fraction of the perimeter.", default: 0.36, range: [0.02, 1],
      slider: { min: 0.05, max: 1, step: 0.01 },
    },
    {
      key: "color0", goField: "Color0", kind: "color", label: "Colour 0", description: "First palette colour.", default: "#ff3c78",
      swatches: [{ label: "Default", value: "#ff3c78" }, { label: "Sunset", value: "#ff7a18" }, { label: "Ocean", value: "#00c2ff" }, { label: "Mono", value: "#ffffff" }],
    },
    {
      key: "color1", goField: "Color1", kind: "color", label: "Colour 1", description: "Second palette colour.", default: "#ff9a3c",
      swatches: [{ label: "Default", value: "#ff9a3c" }, { label: "Sunset", value: "#ff3d77" }, { label: "Ocean", value: "#0358f7" }, { label: "Mono", value: "#bdbdbd" }],
    },
    {
      key: "color2", goField: "Color2", kind: "color", label: "Colour 2", description: "Third palette colour.", default: "#7cf25a",
      swatches: [{ label: "Default", value: "#7cf25a" }, { label: "Sunset", value: "#ffb005" }, { label: "Ocean", value: "#7b61ff" }, { label: "Mono", value: "#8a8a8a" }],
    },
    {
      key: "color3", goField: "Color3", kind: "color", label: "Colour 3", description: "Fourth palette colour.", default: "#28c8ff",
      swatches: [{ label: "Default", value: "#28c8ff" }, { label: "Sunset", value: "#ffe29a" }, { label: "Ocean", value: "#b8f2ff" }, { label: "Mono", value: "#e8e8e8" }],
    },
    {
      key: "color4", goField: "Color4", kind: "color", label: "Colour 4", description: "Fifth palette colour.", default: "#7a5cff",
      swatches: [{ label: "Default", value: "#7a5cff" }, { label: "Sunset", value: "#7a2cff" }, { label: "Ocean", value: "#0a7f6b" }, { label: "Mono", value: "#5c5c5c" }],
    },
    {
      key: "color5", goField: "Color5", kind: "color", label: "Colour 5", description: "Sixth palette colour.", default: "#ff3c78",
      swatches: [{ label: "Default", value: "#ff3c78" }, { label: "Sunset", value: "#ff7a18" }, { label: "Ocean", value: "#00c2ff" }, { label: "Mono", value: "#ffffff" }],
    },
    {
      key: "intensity", goField: "Intensity", goType: "float64", kind: "number", label: "Intensity",
      description: "Beam brightness.", default: 1, range: [0, 3], slider: { min: 0, max: 3, step: 0.05 },
    },
    {
      key: "ambient", goField: "Ambient", goType: "float64", kind: "number", label: "Ambient",
      description: "Resting border brightness.", default: 0.12, range: [0, 1], slider: { min: 0, max: 1, step: 0.01 },
    },
    { key: "label", goField: "Label", kind: "text", label: "Label", description: "Text in the card.", default: "Border Beam" },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "Animation speed multiplier.", default: 1, range: [0, 10], slider: { min: 0, max: 4, step: 0.05 },
    },
    { key: "paused", goField: "Paused", kind: "boolean", label: "Paused", description: "Freezes the beam.", default: false },
  ],
  usage: [
    {
      title: "A card with a beam",
      description: "The component draws its own dark glass card with a Label and the beam around its border. Put it in a parent layout to position it.",
      code: `p := borderbeam.DefaultProps()
p.Width, p.Height = 320, 180
p.Label = "Border Beam"
borderbeam.BorderBeam(p)`,
    },
    {
      title: "Two-colour palette and a slower beam",
      description: "Give the six stops the same two colours to make the beam read as one sweep.",
      code: `p := borderbeam.DefaultProps()
p.Duration = 8
p.BeamLength = 0.24
p.Color0, p.Color1, p.Color2 = "#28c8ff", "#7a5cff", "#28c8ff"
p.Color3, p.Color4, p.Color5 = "#7a5cff", "#28c8ff", "#7a5cff"
borderbeam.BorderBeam(p)`,
    },
  ],
  notes: [
    {
      title: "Drawn in segments",
      body: "reacticx runs a Skia shader over the wrapped view's border. This port draws its own card and strokes the rounded perimeter in 96 segments, mixing the six-stop palette across the box and windowing the beam by angle, like the shader. The core and halo are separate strokes.",
    },
    {
      title: "Own card, not a wrapper",
      body: "The original wraps arbitrary children; here the card has a Label and a dark glass fill. The corner radius, border width and glow follow the original's shader uniforms.",
    },
    {
      title: "Duration is seconds",
      body: "As in reacticx, Duration is the time for one trip around the border in seconds, not milliseconds. Speed scales the clock; Paused freezes the beam but keeps the resting border.",
    },
    {
      title: "CPU-friendly",
      body: "The border is vector strokes, not a GPU shader, so it draws the same on CPU and GPU renderers. A stalled frame counts for at most 100 ms, so the beam never jumps.",
    },
  ],
};
