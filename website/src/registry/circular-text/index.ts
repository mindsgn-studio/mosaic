import type { ComponentDef } from "../types";
import { CircularTextPreview } from "./Preview";

// Keep this in step with circulartext/circulartextconf/circulartextconf.go:
// tests in registry.test.ts compare the field names, types, defaults and
// ranges with the Go source.
export const circularText: ComponentDef = {
  slug: "circular-text",
  title: "Circular Text",
  summary: "Text set around a circle that turns continuously, and speeds up, slows down, pauses or goes bonkers while pressed.",
  goPackage: "circulartext",
  goDir: "circulartext",
  goFunc: "CircularText",
  origin: { name: "reacticx CircularText", url: "https://www.reacticx.com/components/circular-text" },
  playgroundValues: { radius: 90, fontSize: 28 },
  thumbnailValues: { radius: 70, fontSize: 20 },
  Preview: CircularTextPreview,
  props: [
    {
      key: "text", goField: "Text", kind: "text", label: "Text",
      description: "The text to set around the circle.", default: " ✦ ⋆ REACTICX IS ✦ ⋆ AWESOME",
    },
    {
      key: "spinDuration", goField: "SpinDuration", goType: "float64", kind: "number", label: "Spin duration",
      description: "Seconds for one full turn.", default: 20, range: [1, 120],
      slider: { min: 2, max: 40, step: 1 },
    },
    {
      key: "pressEffect", goField: "PressEffect", kind: "text", label: "Press effect",
      description: "What happens while the ring is pressed. \"accelerate\" is accepted as an alias of \"speedUp\".",
      default: "speedUp", options: ["speedUp", "slowDown", "pause", "goBonkers", "none"],
    },
    {
      key: "radius", goField: "Radius", goType: "float64", kind: "number", label: "Radius",
      description: "Circle radius in DIPs.", note: "Read once, when the component is built, because it sets the size.",
      default: 85, range: [10, 1000], slider: { min: 40, max: 160, step: 1 },
    },
    {
      key: "fontSize", goField: "FontSize", goType: "float64", kind: "number", label: "Font size",
      description: "Font size in DIPs.", note: "Read once, when the component is built, because it sets the size.",
      default: 24, range: [6, 200], slider: { min: 10, max: 64, step: 1 },
    },
    {
      key: "color", goField: "Color", kind: "color", label: "Color",
      description: "Text colour: #rgb or #rrggbb.", default: "#ffffff",
      swatches: [
        { label: "White", value: "#ffffff" }, { label: "Butter", value: "#ffc21a" },
        { label: "Sky", value: "#2e8bff" }, { label: "Sage", value: "#2fb48c" },
        { label: "Lilac", value: "#b57bff" },
      ],
    },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "Animation speed. Changing it never makes the ring jump.", default: 1, range: [0, 10],
      slider: { min: 0, max: 4, step: 0.05 },
    },
    {
      key: "paused", goField: "Paused", kind: "boolean", label: "Paused",
      description: "Freezes the rotation and scale.", default: false,
    },
  ],
  usage: [
    {
      title: "A ring of text",
      code: `p := circulartext.DefaultProps()
p.Text = " ✦ ⋆ REACTICX IS ✦ ⋆ AWESOME"
p.Radius = 90
p.FontSize = 28
circulartext.CircularText(p)`,
    },
    {
      title: "Press effects",
      description: "Press and hold the ring. speedUp turns four times faster, slowDown halves the speed, pause stops it, and goBonkers turns twenty times faster and springs to 80% scale.",
      code: `p := circulartext.DefaultProps()
p.PressEffect = "goBonkers"
circulartext.CircularText(p)`,
    },
    {
      title: "Props that change at runtime",
      description:
        "Give CircularTextFunc a function. It runs for every frame the ring draws, so read signals with Peek and the ring follows them.",
      code: `speed := ui.NewSignal(1.0)
paused := ui.NewSignal(false)

circulartext.CircularTextFunc(func() circulartext.Props {
	p := circulartext.DefaultProps()
	p.Speed = speed.Peek()
	p.Paused = paused.Peek()
	return p
})`,
    },
  ],
  notes: [
    {
      title: "Press effects",
      body: "The original's pressEffect values are speedUp, slowDown, pause and goBonkers. The docs also call speedUp \"accelerate\"; both names work here. \"none\" leaves the ring unchanged.",
    },
    {
      title: "Go bonkers",
      body: "goBonkers spins twenty times faster and springs the ring to 80% scale while pressed, then springs back to full size on release, as reacticx does.",
    },
    {
      title: "Paused",
      body: "Paused freezes the rotation and scale but keeps the frame loop going, so unpausing shows at once.",
    },
    {
      title: "Reduce Motion",
      body: "The website preview shows a still ring when the visitor prefers reduced motion. In an app, read ui.Painter.ReduceMotion or pass Paused.",
    },
    {
      title: "No time jumps",
      body: "The animation clock counts a stalled frame, such as a hidden window, for at most 100 ms.",
    },
  ],
};
