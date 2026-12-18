import type { ComponentDef } from "../types";
import { ElasticSliderPreview } from "./Preview";

// Keep this in step with elasticslider/elasticsliderconf/elasticsliderconf.go:
// tests in registry.test.ts compare the fields, types, defaults and ranges
// with the Go source.
export const elasticSlider: ComponentDef = {
  slug: "elastic-slider",
  summary: "A slider that stretches past either end with a decayed offset and springs back on release.",
  title: "Elastic Slider",
  goPackage: "elasticslider",
  goDir: "elasticslider",
  goFunc: "ElasticSlider",
  origin: { name: "reacticx ElasticSlider", url: "https://www.reacticx.com/components/elastic-slider" },
  playgroundValues: { width: 300, value: 40 },
  thumbnailValues: { width: 220, value: 65 },
  Preview: ElasticSliderPreview,
  props: [
    {
      key: "width", goField: "Width", goType: "float32", kind: "number", label: "Width",
      description: "Component width in DIPs.", note: "Read once, when the component is built, because it sets the layout.",
      default: 240, range: [120, 800], slider: { min: 180, max: 360, step: 1 },
    },
    {
      key: "value", goField: "Value", goType: "float64", kind: "number", label: "Value",
      description: "Current value, clamped to Min..Max.", default: 50, range: [-1000, 1000],
      slider: { min: 0, max: 100, step: 1 },
    },
    {
      key: "min", goField: "Min", goType: "float64", kind: "number", label: "Min",
      description: "Smallest value.", default: 0, range: [-1000, 1000],
      slider: { min: -50, max: 50, step: 1 },
    },
    {
      key: "max", goField: "Max", goType: "float64", kind: "number", label: "Max",
      description: "Largest value. If it is not above Min, it moves to Min + 1.", default: 100, range: [-1000, 1000],
      slider: { min: 50, max: 150, step: 1 },
    },
    {
      key: "step", goField: "Step", goType: "float64", kind: "number", label: "Step",
      description: "Step size when IsStepped is on.", default: 1, range: [0.01, 100],
      slider: { min: 1, max: 20, step: 1 },
    },
    { key: "isStepped", goField: "IsStepped", kind: "boolean", label: "Is stepped", description: "Snaps values to whole steps.", default: false },
    {
      key: "trackColor", goField: "TrackColor", kind: "color", label: "Track color",
      description: "Resting track colour.", default: "#9CA3AF",
      swatches: [
        { label: "Gray", value: "#9CA3AF" }, { label: "Slate", value: "#64748B" },
        { label: "Rose", value: "#F43F5E" }, { label: "Mint", value: "#34D399" },
      ],
    },
    {
      key: "fillColor", goField: "FillColor", kind: "color", label: "Fill color",
      description: "Filled portion colour.", default: "#6B7280",
      swatches: [
        { label: "Gray", value: "#6B7280" }, { label: "Ink", value: "#374151" },
        { label: "Rose", value: "#F43F5E" }, { label: "Mint", value: "#34D399" },
      ],
    },
    {
      key: "iconColor", goField: "IconColor", kind: "color", label: "Icon color",
      description: "Minus and plus colour.", default: "#6B7280",
      swatches: [
        { label: "Gray", value: "#6B7280" }, { label: "Paper", value: "#F6F3EC" },
        { label: "Butter", value: "#FFC21A" }, { label: "Sky", value: "#2E8BFF" },
      ],
    },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "Spring speed multiplier.", default: 1, range: [0, 10], slider: { min: 0, max: 4, step: 0.05 },
    },
    { key: "paused", goField: "Paused", kind: "boolean", label: "Paused", description: "Freezes the spring animation.", default: false },
  ],
  usage: [
    {
      title: "A stepped slider",
      description: "Drag the track; past either end the track stretches by decay(distance) and springs back on release.",
      code: `p := elasticslider.DefaultProps()
p.Width = 280
p.Min, p.Max = 0, 100
p.Value = 50
elasticslider.ElasticSlider(p)`,
    },
    {
      title: "Keeping the value in a signal",
      description: "Options.OnValueChange receives the rounded value as the slider moves, and OnDragEnd receives it when the drag ends.",
      code: `value := ui.NewSignal(50.0)

elasticslider.ElasticSliderFunc(func() elasticslider.Props {
	p := elasticslider.DefaultProps()
	p.Width = 280
	p.Value = value.Peek()
	p.Min, p.Max = 0, 100
	return p
}, elasticslider.Options{
	OnValueChange: func(v float64) { value.Set(v) },
	OnDragEnd:     func(v float64) { value.Set(v) },
})`,
    },
  ],
  notes: [
    {
      title: "One component, not compound parts",
      body: "reacticx exposes Root, Leading, Track, Fill, Trailing and Value parts so you can replace any of them. This port draws the default minus, track, fill, plus and value readout in one component with the same 4 DIP gutters, 24 DIP icons and 16 DIP gaps.",
    },
    {
      title: "Elastic ends",
      body: "Dragging past the left or right end adds decay(distance) = 80 * ln(1 + distance / 80) of overflow. The track widens and shifts, the end icon grows to 1.4x and moves outward, and everything springs back when released. The drag also scales the control to 1.2x and fades it from 0.7 to 1 opacity.",
    },
    {
      title: "Stepped values",
      body: "With IsStepped on, values snap to Min + round((value - Min) / Step) * Step, as in reacticx. OnValueChange and OnDragEnd round to whole numbers, matching the original's Math.round.",
    },
    {
      title: "Paused",
      body: "Paused freezes the spring easing; dragging still updates the fill and value. Speed scales the spring easing, not the pointer tracking.",
    },
  ],
};
