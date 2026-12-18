import type { ComponentDef } from "../types";
import { AnimatedThemeTogglePreview } from "./Preview";

// Keep this in step with themedtoggle/themetoggleconf/themetoggleconf.go:
// tests in registry.test.ts compare the fields, types, defaults and ranges
// with the Go source.
export const animatedThemeToggle: ComponentDef = {
  slug: "animated-theme-toggle",
  title: "Animated Theme Toggle",
  summary: "A sun that shrinks away into a growing crescent moon and back when clicked.",
  goPackage: "themedtoggle",
  goDir: "themedtoggle",
  goFunc: "ThemeToggle",
  origin: { name: "reacticx AnimatedThemeToggle", url: "https://www.reacticx.com/components/animated-theme-toggle" },
  playgroundValues: { size: 96, color: "#f6f3ec", duration: 900 },
  thumbnailValues: { size: 64, color: "#f6f3ec" },
  Preview: AnimatedThemeTogglePreview,
  props: [
    { key: "isDark", goField: "IsDark", kind: "boolean", label: "Is dark", description: "Shows the moon when true, the sun when false.", default: false },
    {
      key: "size", goField: "Size", goType: "float32", kind: "number", label: "Size",
      description: "Width and height in DIPs.", note: "Read once, when the component is built, because it sets the layout.",
      default: 24, range: [8, 512], slider: { min: 24, max: 160, step: 1 },
    },
    {
      key: "duration", goField: "Duration", goType: "float64", kind: "number", label: "Duration",
      description: "Transition length in milliseconds.", default: 700, range: [50, 5000],
      slider: { min: 100, max: 3000, step: 50 },
    },
    {
      key: "color", goField: "Color", kind: "color", label: "Color",
      description: "Icon stroke colour.", default: "#000000",
      swatches: [
        { label: "Ink", value: "#000000" }, { label: "Paper", value: "#f6f3ec" },
        { label: "Butter", value: "#ffc21a" }, { label: "Sky", value: "#2e8bff" },
      ],
    },
    {
      key: "strokeWidth", goField: "StrokeWidth", goType: "float64", kind: "number", label: "Stroke width",
      description: "Stroke width in viewBox units.", default: 2, range: [0.5, 8],
      slider: { min: 0.5, max: 6, step: 0.1 },
    },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "Animation speed multiplier.", default: 1, range: [0, 10],
      slider: { min: 0, max: 4, step: 0.05 },
    },
    { key: "paused", goField: "Paused", kind: "boolean", label: "Paused", description: "Freezes the transition.", default: false },
  ],
  usage: [
    {
      title: "Dark and light",
      description: "The icon is 24 DIPs square by default. Wrap it in a button-sized box for a larger tap target.",
      code: `p := themedtoggle.DefaultProps()
p.Size = 48
p.Color = "#f6f3ec"
p.IsDark = true
themedtoggle.ThemeToggle(p)`,
    },
    {
      title: "Listening for a toggle",
      description: "Options.OnToggle runs when the icon is clicked. Keep the state in a signal and read it back.",
      code: `dark := ui.NewSignal(false)

themedtoggle.ThemeToggleFunc(func() themedtoggle.Props {
	p := themedtoggle.DefaultProps()
	p.Size = 48
	p.Color = "#f6f3ec"
	p.IsDark = dark.Peek()
	return p
}, themedtoggle.Options{OnToggle: func(v bool) { dark.Set(v) }})`,
    },
  ],
  notes: [
    {
      title: "Drawn paths",
      body: "The sun is a circle with eight rays; the moon is a crescent path. Both draw in as they scale, matching reacticx's stroke-dasharray reveal, using MyGo's path trimming.",
    },
    {
      title: "Default colour",
      body: "The default Color is black, as in reacticx. On a dark background set a light colour, as the playground does.",
    },
    {
      title: "Click to toggle",
      body: "Clicking the icon flips the internal sun/moon state. If you control IsDark from a signal, update it in OnToggle.",
    },
    {
      title: "Paused",
      body: "Paused freezes the morph mid-way; clicking while paused changes the target and the icon moves when unpaused.",
    },
    {
      title: "Speed",
      body: "Speed scales the transition clock. The clock counts a stalled frame for at most 100 ms, so it never jumps.",
    },
  ],
};
