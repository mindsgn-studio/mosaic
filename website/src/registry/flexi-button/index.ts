import type { ComponentDef } from "../types";
import { FlexiButtonPreview } from "./Preview";

// Keep this in step with flexibutton/flexibuttonconf/flexibuttonconf.go:
// tests in registry.test.ts compare the fields, types, defaults and ranges
// with the Go source.
export const flexiButton: ComponentDef = {
  slug: "flexi-button",
  title: "Flexi Button",
  summary: "A compact pill that expands from a bell icon into a labelled button and back when clicked.",
  goPackage: "flexibutton",
  goDir: "flexibutton",
  goFunc: "FlexiButton",
  origin: { name: "reacticx FlexiButton", url: "https://www.reacticx.com/components/flexi-button" },
  playgroundValues: { expandedWidth: 150 },
  thumbnailValues: { expandedWidth: 140 },
  Preview: FlexiButtonPreview,
  props: [
    {
      key: "collapsedWidth", goField: "CollapsedWidth", goType: "float32", kind: "number", label: "Collapsed width",
      description: "Width with only the icon.", note: "Read once, when the component is built.",
      default: 40, range: [24, 120], slider: { min: 24, max: 100, step: 1 },
    },
    {
      key: "expandedWidth", goField: "ExpandedWidth", goType: "float32", kind: "number", label: "Expanded width",
      description: "Width with the label.", note: "Read once, when the component is built, because the element reserves this width.",
      default: 120, range: [48, 400], slider: { min: 80, max: 300, step: 1 },
    },
    { key: "text", goField: "Text", kind: "text", label: "Text", description: "Label shown while expanded.", default: "Clear All" },
    {
      key: "backgroundColor", goField: "BackgroundColor", kind: "color", label: "Background color",
      description: "Pill background colour.", default: "#3a3f4b",
      swatches: [
        { label: "Slate", value: "#3a3f4b" }, { label: "Indigo", value: "#4f46e5" },
        { label: "Rose", value: "#9f1239" }, { label: "Forest", value: "#166534" },
      ],
    },
    { key: "expanded", goField: "Expanded", kind: "boolean", label: "Expanded", description: "Starts expanded.", default: false },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "Animation speed multiplier.", default: 1, range: [0, 10], slider: { min: 0, max: 4, step: 0.05 },
    },
    { key: "paused", goField: "Paused", kind: "boolean", label: "Paused", description: "Freezes the expand animation.", default: false },
  ],
  usage: [
    {
      title: "A labelled pill",
      description: "Click the pill to expand it. It reserves ExpandedWidth in the layout and draws the pill at its animated width, centred.",
      code: `p := flexibutton.DefaultProps()
p.CollapsedWidth, p.ExpandedWidth = 40, 150
p.Text = "Clear All"
flexibutton.FlexiButton(p)`,
    },
    {
      title: "Following a click",
      description: "Options.OnPress receives the new expanded state after each click.",
      code: `open := ui.NewSignal(false)

flexibutton.FlexiButtonFunc(func() flexibutton.Props {
	p := flexibutton.DefaultProps()
	p.Text = "Clear All"
	p.Expanded = open.Peek()
	return p
}, flexibutton.Options{OnPress: func(v bool) { open.Set(v) }})`,
    },
  ],
  notes: [
    {
      title: "Bell instead of Ionicons",
      body: "The original takes an Ionicons name or render function. This port draws a small bell with MyGo paths, and the pill expands to show the text. On Apple platforms the original also adds an expo-blur layer; MyGo has no backdrop blur call, so the port uses a solid pill colour.",
    },
    {
      title: "Background colour",
      body: "reacticx's default background is rgba(255, 255, 255, 0.1). Colours here are opaque hex, so the default #3a3f4b approximates that tint on a dark surface.",
    },
    {
      title: "Layout width",
      body: "A Go element's width is a layout property, so the element reserves ExpandedWidth and centres the animated pill inside it. In the browser preview the button itself changes width.",
    },
    {
      title: "Paused and Speed",
      body: "Speed scales the expand ease. Paused freezes the pill at its current progress; clicking still changes the target, which runs when unpaused.",
    },
  ],
};
