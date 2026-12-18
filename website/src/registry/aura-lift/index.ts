import type { ComponentDef } from "../types";
import { AuraLiftPreview } from "./Preview";

// Keep this in step with auralift/auraliftconf/auraliftconf.go: tests in
// registry.test.ts compare the fields, types, defaults and ranges with the
// Go source.
export const auraLift: ComponentDef = {
  slug: "aura-lift",
  title: "Aura Lift",
  summary: "A glass card that lifts with a soft coloured aura and a rising ring when clicked.",
  goPackage: "auralift",
  goDir: "auralift",
  goFunc: "AuraLift",
  origin: { name: "reacticx AuraLift", url: "https://www.reacticx.com/components/aura-lift" },
  playgroundValues: { width: 300, height: 168, duration: 1800 },
  thumbnailValues: { width: 220, height: 124 },
  Preview: AuraLiftPreview,
  props: [
    {
      key: "width", goField: "Width", goType: "float32", kind: "number", label: "Width",
      description: "Card width in DIPs.", note: "Read once, when the component is built, because it sets the layout.",
      default: 300, range: [80, 1200], slider: { min: 160, max: 360, step: 1 },
    },
    {
      key: "height", goField: "Height", goType: "float32", kind: "number", label: "Height",
      description: "Card height in DIPs.", note: "Read once, when the component is built, because it sets the layout.",
      default: 168, range: [48, 800], slider: { min: 96, max: 200, step: 1 },
    },
    {
      key: "radius", goField: "Radius", goType: "float32", kind: "number", label: "Radius",
      description: "Corner radius in DIPs.", note: "Read once, when the component is built.",
      default: 24, range: [0, 200], slider: { min: 0, max: 80, step: 1 },
    },
    {
      key: "duration", goField: "Duration", goType: "float64", kind: "number", label: "Duration",
      description: "Aura lift length in milliseconds, then a 400 ms fade.", default: 2000, range: [200, 10000],
      slider: { min: 400, max: 5000, step: 50 },
    },
    { key: "label", goField: "Label", kind: "text", label: "Label", description: "Text on the card.", default: "Aura Lift" },
    {
      key: "tintColor", goField: "TintColor", kind: "color", label: "Tint color",
      description: "Aura glow colour.", default: "#8fd6ff",
      swatches: [
        { label: "Cool", value: "#8fd6ff" }, { label: "Rose", value: "#ff9fb8" },
        { label: "Lemon", value: "#ffe9a8" }, { label: "Mint", value: "#9df5c8" },
      ],
    },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "Animation speed multiplier.", default: 1, range: [0, 10],
      slider: { min: 0, max: 4, step: 0.05 },
    },
    { key: "paused", goField: "Paused", kind: "boolean", label: "Paused", description: "Freezes the aura animation.", default: false },
  ],
  usage: [
    {
      title: "A glass card",
      description: "Click the card to run one lift. It runs for Duration, then fades for 400 ms.",
      code: `p := auralift.DefaultProps()
p.Width, p.Height = 300, 168
p.Label = "Aura Lift"
auralift.AuraLift(p)`,
    },
    {
      title: "Reacting to a lift",
      description: "Options.OnLift runs when a lift starts. Props can come from signals through AuraLiftFunc.",
      code: `lifted := ui.NewSignal(0.0)

auralift.AuraLiftFunc(func() auralift.Props {
	p := auralift.DefaultProps()
	p.TintColor = "#8fd6ff"
	p.Paused = false
	return p
}, auralift.Options{OnLift: func() {
	lifted.Update(func(v float64) float64 { return v + 1 })
}})`,
    },
  ],
  notes: [
    {
      title: "Own card, not a wrapper",
      body: "reacticx's AuraLift wraps any children, captures the view and distorts the capture with a Skia shader, so the aura lifts whatever is inside. MyGo cannot capture a view, so this port draws its own glass card with a Label and paints the aura, rising ring, sheen and fade directly.",
    },
    {
      title: "Click to lift",
      body: "Clicking starts one lift. A second click during a lift is ignored, as in reacticx. The lift takes Duration milliseconds and then fades over 400 ms.",
    },
    {
      title: "Colours",
      body: "reacticx's shader blends three fixed warm and cool tints. Here a single TintColor drives the glow, ring and sheen; the card base stays dark glass.",
    },
    {
      title: "Paused",
      body: "Paused freezes both the lift and the fade. Size props are read once when the card is built.",
    },
  ],
};
