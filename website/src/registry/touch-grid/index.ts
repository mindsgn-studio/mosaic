import type { ComponentDef } from "../types";
import { TouchGridPreview } from "./Preview";

// Keep this in step with touchgrid/touchgridconf/touchgridconf.go: tests in
// registry.test.ts compare the field names, types, defaults and ranges with
// the Go source.
export const touchGrid: ComponentDef = {
  slug: "touch-grid",
  title: "Touch Grid",
  summary: "An interactive dot grid that swells and warms under the pointer, springs back, and ripples on a tap.",
  goPackage: "touchgrid",
  goDir: "touchgrid",
  goFunc: "TouchGrid",
  origin: {
    name: "SwiftPieces Touch Grid",
    url: "https://swiftpieces.com/docs/components/backgrounds/touch-grid",
  },
  playgroundValues: { spacing: 26, dotSize: 4, radius: 130 },
  thumbnailValues: { highlightColor: "#ff0000" },
  Preview: TouchGridPreview,
  props: [
    {
      key: "spacing", goField: "Spacing", goType: "float64", kind: "number", label: "Spacing",
      description: "Distance between dots, in DIPs.", default: 24, range: [4, 200],
      slider: { min: 10, max: 60, step: 1 },
    },
    {
      key: "dotSize", goField: "DotSize", goType: "float64", kind: "number", label: "Dot size",
      description: "Resting dot diameter, in DIPs.", default: 3, range: [0.5, 24],
      slider: { min: 1, max: 12, step: 0.5 },
    },
    {
      key: "radius", goField: "Radius", goType: "float64", kind: "number", label: "Radius",
      description: "Influence radius of the touch, in DIPs.", default: 120, range: [8, 2000],
      slider: { min: 30, max: 300, step: 5 },
    },
    {
      key: "baseOpacity", goField: "BaseOpacity", goType: "float64", kind: "number", label: "Base opacity",
      description: "Opacity of the resting dots.", default: 0.18, range: [0, 1],
      slider: { min: 0, max: 0.6, step: 0.01 },
    },
    {
      key: "ripples", goField: "Ripples", kind: "boolean", label: "Ripples",
      description: "Whether a tap sends a ripple out. Under Reduce Motion a tap blooms in place instead.",
      default: true,
    },
    {
      key: "dotColor", goField: "DotColor", kind: "color", optional: true, label: "Dot color",
      description: "Resting dot colour. Empty uses the theme's text colour.", default: "",
      swatches: [
        { label: "Ink", value: "#1a1a1a" }, { label: "Muted", value: "#8a8a8a" },
        { label: "Paper", value: "#f3f2ee" },
      ],
    },
    {
      key: "highlightColor", goField: "HighlightColor", kind: "color", optional: true, label: "Highlight color",
      description: "Colour the dots warm into under the pointer. Empty is the house red.",
      default: "",
      swatches: [
        { label: "House red", value: "#ff0000" }, { label: "Sky", value: "#2e8bff" },
        { label: "Lilac", value: "#b57bff" }, { label: "Sage", value: "#2fb48c" },
        { label: "Butter", value: "#ffc21a" }, { label: "Mono", value: "#888888" },
      ],
    },
    {
      key: "probe", goField: "Probe", kind: "boolean", label: "Probe",
      description: "Holds a programmatic touch at Probe x and Probe y, for previews and hints. Turning it on needs the grid to draw once; TouchGridFunc inside ui.Dynamic does that as a signal changes.",
      default: false,
    },
    {
      key: "probeX", goField: "ProbeX", goType: "float64", kind: "number", label: "Probe x",
      description: "Probe x, in the grid's DIPs.", default: 0, range: [-4096, 4096],
      slider: { min: 0, max: 600, step: 5 },
    },
    {
      key: "probeY", goField: "ProbeY", goType: "float64", kind: "number", label: "Probe y",
      description: "Probe y, in the grid's DIPs.", default: 0, range: [-4096, 4096],
      slider: { min: 0, max: 500, step: 5 },
    },
    {
      key: "paused", goField: "Paused", kind: "boolean", label: "Paused",
      description: "Freezes the springs and ripples.", default: false,
    },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "Animation speed. Changing it never makes the grid jump.", default: 1, range: [0, 10],
      slider: { min: 0, max: 4, step: 0.05 },
    },
  ],
  usage: [
    {
      title: "A panel of dots",
      description: "The grid fills the space its parent gives it, so put it in a box with a size.",
      code: `p := touchgrid.DefaultProps()
p.Spacing = 26
p.Radius = 140
touchgrid.TouchGrid(p)`,
    },
    {
      title: "Props that change at runtime",
      description:
        "Give TouchGridFunc a function. It runs for every frame the grid draws, so read signals with Peek and the grid follows them.",
      code: `paused := ui.NewSignal(false)
accent := ui.NewSignal("#ff0000")

touchgrid.TouchGridFunc(func() touchgrid.Props {
	p := touchgrid.DefaultProps()
	p.Paused = paused.Peek()
	p.HighlightColor = accent.Peek()
	return p
})`,
    },
    {
      title: "A programmatic probe",
      description: "Holds a touch without a pointer, for previews, hints or onboarding.",
      code: `p := touchgrid.DefaultProps()
p.Probe = true
p.ProbeX, p.ProbeY = 160, 120
touchgrid.TouchGrid(p)`,
    },
  ],
  notes: [
    {
      title: "An independent implementation",
      body: "The interaction is inspired by SwiftPieces' Touch Grid, but none of its source is copied: the spring solver, drawing and API are mosaic's own. SwiftPieces is licensed with a Commons Clause, which does not allow redistributing its pieces as ports.",
    },
    {
      title: "Pointer, not just touch",
      body: "It listens to MyGo's pointer events, so a mouse, trackpad, pen and touchscreen all work. A press captures the pointer until it lifts.",
    },
    {
      title: "Idle costs nothing",
      body: "The grid asks for a frame only while a touch is held, a field or ripple is playing out, a probe is set, or it is paused. A resting grid draws nothing.",
    },
    {
      title: "Reduce Motion",
      body: "The swell, colour and press stay; the release settles without dipping or coasting, and a tap blooms in place instead of sending a ring out.",
    },
    {
      title: "Paused",
      body: "Paused freezes the springs and ripples but keeps the frame loop going, so unpausing shows at once.",
    },
  ],
};
