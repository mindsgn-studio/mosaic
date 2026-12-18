import type { ComponentDef } from "../types";
import { CurvedMarqueePreview } from "./Preview";

// Keep this in step with curvedmarquee/curvedmarqueeconf/curvedmarqueeconf.go:
// tests in registry.test.ts compare the field names, types, defaults and
// ranges with the Go source.
export const curvedMarquee: ComponentDef = {
  slug: "curved-marquee",
  title: "Curved Marquee",
  summary: "Text that scrolls smoothly along a curved quadratic Bezier path.",
  goPackage: "curvedmarquee",
  goDir: "curvedmarquee",
  goFunc: "CurvedMarquee",
  origin: { name: "reacticx CurvedMarquee", url: "https://www.reacticx.com/components/curved-marquee" },
  playgroundValues: { fontSize: 100 },
  thumbnailValues: { fontSize: 80 },
  Preview: CurvedMarqueePreview,
  props: [
    {
      key: "text", goField: "Text", kind: "text", label: "Text",
      description: "The text that scrolls along the curve. A non-breaking space is added between copies.", default: "⟣ REACTICX ⟢ 🤍",
    },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "Scroll speed in path units a second.", default: 500, range: [0, 5000],
      slider: { min: 0, max: 1500, step: 10 },
    },
    {
      key: "curve", goField: "Curve", goType: "float64", kind: "number", label: "Curve",
      description: "Control point offset in path units. Negative arches upward, positive downward.", default: -500, range: [-2000, 2000],
      slider: { min: -1000, max: 1000, step: 10 },
    },
    {
      key: "direction", goField: "Direction", kind: "text", label: "Direction",
      description: "Which way the text scrolls.", default: "left", options: ["left", "right"],
    },
    {
      key: "textColor", goField: "TextColor", kind: "color", label: "Text color",
      description: "Text colour: #rgb or #rrggbb.", default: "#ffffff",
      swatches: [
        { label: "White", value: "#ffffff" }, { label: "Butter", value: "#ffc21a" },
        { label: "Sky", value: "#2e8bff" }, { label: "Sage", value: "#2fb48c" },
        { label: "Lilac", value: "#b57bff" },
      ],
    },
    {
      key: "fontSize", goField: "FontSize", goType: "float64", kind: "number", label: "Font size",
      description: "Font size in path units.", default: 100, range: [8, 400],
      slider: { min: 20, max: 160, step: 1 },
    },
    {
      key: "copies", goField: "Copies", goType: "float64", kind: "number", label: "Copies",
      description: "How many copies of the text to lay along the path. The component adds more if the path needs them.", default: 50, range: [1, 200],
      slider: { min: 1, max: 100, step: 1 },
    },
    {
      key: "paused", goField: "Paused", kind: "boolean", label: "Paused",
      description: "Freezes the scroll.", default: false,
    },
  ],
  usage: [
    {
      title: "A curved marquee",
      description: "The component fills the width its parent gives it and is 390 DIPs high. Wrap it in a box with a size.",
      code: `p := curvedmarquee.DefaultProps()
p.Text = "⟣ REACTICX ⟢ 🤍"
p.Speed = 500
p.Curve = -500
curvedmarquee.CurvedMarquee(p)`,
    },
    {
      title: "Props that change at runtime",
      description:
        "Give CurvedMarqueeFunc a function. It runs for every frame the marquee draws, so read signals with Peek and the marquee follows them.",
      code: `speed := ui.NewSignal(500.0)
direction := ui.NewSignal("left")

curvedmarquee.CurvedMarqueeFunc(func() curvedmarquee.Props {
	p := curvedmarquee.DefaultProps()
	p.Speed = speed.Peek()
	p.Direction = direction.Peek()
	return p
})`,
    },
  ],
  notes: [
    {
      title: "Text on a path",
      body: "reacticx uses react-native-svg's TextPath. MyGo has no text-on-path API, so the port samples the quadratic Bezier and places each glyph on its tangent. The path, viewBox and spacing constants match the original.",
    },
    {
      title: "Spacing and copies",
      body: "The wrap distance is text.length * 2 * (fontSize * 2), using JavaScript's UTF-16 length, so an emoji counts as two. Copies is raised to at least ceil(1800 / spacing) + 2, as the original does.",
    },
    {
      title: "Direction",
      body: "Left scrolls the text left, right scrolls it right. The offset wraps in (-spacing, 0] so the loop has no visible jump.",
    },
    {
      title: "Paused",
      body: "Paused freezes the scroll but keeps the frame loop going, so unpausing shows at once.",
    },
    {
      title: "Reduce Motion",
      body: "The website preview shows a still marquee when the visitor prefers reduced motion. In an app, read ui.Painter.ReduceMotion or pass Paused.",
    },
    {
      title: "No time jumps",
      body: "The animation clock counts a stalled frame, such as a hidden window, for at most 100 ms.",
    },
  ],
};
