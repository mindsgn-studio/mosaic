import type { ComponentDef } from "../types";
import { HamburgerPreview } from "./Preview";

// Keep this in step with hamburger/hamburgerconf/hamburgerconf.go:
// tests in registry.test.ts compare the fields, types, defaults and ranges
// with the Go source.
export const hamburger: ComponentDef = {
  slug: "hamburger",
  title: "Hamburger",
  summary: "Three bars that fold into a cross as progress goes from 0 to 1, with a soft glow behind each bar.",
  goPackage: "hamburger",
  goDir: "hamburger",
  goFunc: "Hamburger",
  origin: { name: "reacticx HamburgerIcon", url: "https://www.reacticx.com/components/hamburger" },
  playgroundValues: { progress: 0, size: 120, color: "#f6f3ec" },
  thumbnailValues: { size: 84, color: "#f6f3ec" },
  Preview: HamburgerPreview,
  props: [
    {
      key: "progress", goField: "Progress", goType: "float64", kind: "number", label: "Progress",
      description: "0 is the three bars, 1 is the cross. Clicking the box animates between the two ends.",
      default: 0, range: [0, 1], slider: { min: 0, max: 1, step: 0.01 },
    },
    {
      key: "size", goField: "Size", goType: "float32", kind: "number", label: "Size",
      description: "Button box in DIPs.", note: "Read once, when the component is built, because it sets the layout.",
      default: 54, range: [24, 200], slider: { min: 36, max: 160, step: 1 },
    },
    {
      key: "color", goField: "Color", kind: "color", label: "Color",
      description: "Bar colour. The default is black as in reacticx; on a dark background set a light colour, as the playground does.",
      default: "#000000",
      swatches: [
        { label: "Ink", value: "#000000" }, { label: "Paper", value: "#f6f3ec" },
        { label: "Butter", value: "#FFC21A" }, { label: "Sky", value: "#2E8BFF" },
      ],
    },
    {
      key: "strokeWidth", goField: "StrokeWidth", goType: "float32", kind: "number", label: "Stroke width",
      description: "Bar thickness. 0 derives Size * 0.04.", default: 0, range: [0, 40],
      slider: { min: 0, max: 12, step: 0.5 },
    },
    {
      key: "lineWidth", goField: "LineWidth", goType: "float32", kind: "number", label: "Line width",
      description: "Bar length. 0 derives Size * 0.75.", default: 0, range: [0, 400],
      slider: { min: 0, max: 200, step: 1 },
    },
    {
      key: "lineGap", goField: "LineGap", goType: "float32", kind: "number", label: "Line gap",
      description: "Distance from the centre to the outer bars. 0 derives Size * 0.25.", default: 0, range: [0, 200],
      slider: { min: 0, max: 80, step: 1 },
    },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "Animation speed multiplier.", default: 1, range: [0, 10], slider: { min: 0, max: 4, step: 0.05 },
    },
    { key: "paused", goField: "Paused", kind: "boolean", label: "Paused", description: "Freezes the animation.", default: false },
  ],
  usage: [
    {
      title: "A light hamburger on a dark bar",
      description: "Click the box to open and close it. Progress can also be set directly.",
      code: `p := hamburger.DefaultProps()
p.Size = 120
p.Color = "#f6f3ec"
p.Progress = 0
hamburger.Hamburger(p)`,
    },
    {
      title: "Following a click",
      description: "Options.OnPress receives true when the cross opens and false when it folds back into bars.",
      code: `open := ui.NewSignal(false)

hamburger.HamburgerFunc(func() hamburger.Props {
	p := hamburger.DefaultProps()
	p.Color = "#f6f3ec"
	p.Progress = 0
	if open.Peek() {
		p.Progress = 1
	}
	return p
}, hamburger.Options{OnPress: func(v bool) { open.Set(v) }})`,
    },
  ],
  notes: [
    {
      title: "No blur filter",
      body: "On iOS reacticx puts a BlurView over the button and blurs each bar through the middle of the transition (0 -> 2.5 -> 9.5 -> 0). MyGo has no blur filter, so the Go component draws crisp bars with a soft glow shadow; the browser preview uses a CSS blur filter to show the original's mid-transition softness.",
    },
    {
      title: "Controlled progress",
      body: "reacticx takes progress as a prop and onPress as a callback, so the parent animates it. This port animates toward the Progress prop with an ease, and clicking toggles between 0 and 1, so it works without a parent. A change to Progress sets the new target.",
    },
    {
      title: "Zero means automatic",
      body: "As in reacticx, a zero StrokeWidth, LineWidth or LineGap derives from Size (0.04, 0.75 and 0.25 of it). Set a positive value to override. The geometry keeps using the original formulas at every size.",
    },
    {
      title: "Middle bar",
      body: "The middle bar fades linearly from 1 to 0 over the first 90% of progress and is hidden for the last 10%, while the top and bottom bars slide from their gap to the centre and rotate 45 degrees in opposite directions.",
    },
  ],
};
