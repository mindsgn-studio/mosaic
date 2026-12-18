import type { ComponentDef } from "../types";
import { AnimatedChipPreview } from "./Preview";

// Keep this in step with animatedchip/animatedchipconf/animatedchipconf.go:
// tests in registry.test.ts compare the fields, types, defaults and ranges
// with the Go source.
export const animatedChip: ComponentDef = {
  slug: "animated-chip",
  title: "Animated Chip",
  summary: "A row of pill chips whose selected chip expands to show its label and changes colour.",
  goPackage: "animatedchip",
  goDir: "animatedchip",
  goFunc: "AnimatedChip",
  origin: { name: "reacticx AnimatedChip", url: "https://www.reacticx.com/components/animated-chip" },
  playgroundValues: { activeColor: "#2563eb", labelColor: "#ffffff" },
  thumbnailValues: { activeColor: "#2563eb", labelColor: "#ffffff" },
  Preview: AnimatedChipPreview,
  props: [
    { key: "label0", goField: "Label0", kind: "text", label: "Label 1", description: "First chip's label.", default: "Home" },
    { key: "label1", goField: "Label1", kind: "text", label: "Label 2", description: "Second chip's label. Empty skips it.", default: "Search" },
    { key: "label2", goField: "Label2", kind: "text", label: "Label 3", description: "Third chip's label. Empty skips it.", default: "Profile" },
    { key: "label3", goField: "Label3", kind: "text", label: "Label 4", description: "Fourth chip's label. Empty skips it.", default: "" },
    {
      key: "selected", goField: "Selected", goType: "float64", kind: "number", label: "Selected",
      description: "Selected chip index.", default: 0, range: [0, 3], slider: { min: 0, max: 3, step: 1 },
    },
    {
      key: "activeColor", goField: "ActiveColor", kind: "color", label: "Active color",
      description: "Chip background when selected.", default: "#ffffff",
      swatches: [
        { label: "White", value: "#ffffff" }, { label: "Blue", value: "#2563eb" },
        { label: "Rose", value: "#e11d48" }, { label: "Emerald", value: "#10b981" },
      ],
    },
    {
      key: "inactiveColor", goField: "InactiveColor", kind: "color", label: "Inactive color",
      description: "Chip background when not selected.", default: "#1a1a1a",
      swatches: [
        { label: "Charcoal", value: "#1a1a1a" }, { label: "Slate", value: "#334155" },
        { label: "Forest", value: "#14532d" }, { label: "Wine", value: "#4c1d24" },
      ],
    },
    {
      key: "labelColor", goField: "LabelColor", kind: "color", label: "Label color",
      description: "Icon and label colour.", default: "#ffffff",
      swatches: [
        { label: "White", value: "#ffffff" }, { label: "Paper", value: "#f6f3ec" },
        { label: "Ink", value: "#111111" }, { label: "Butter", value: "#ffc21a" },
      ],
    },
    {
      key: "gap", goField: "Gap", goType: "float64", kind: "number", label: "Gap",
      description: "Space between chips in DIPs.", default: 8, range: [0, 40],
      slider: { min: 0, max: 40, step: 1 },
    },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "Animation speed multiplier.", default: 1, range: [0, 10],
      slider: { min: 0, max: 4, step: 0.05 },
    },
    { key: "paused", goField: "Paused", kind: "boolean", label: "Paused", description: "Freezes the expand animation.", default: false },
  ],
  usage: [
    {
      title: "Three chips",
      description: "The row fills the width its parent gives it and is 50 DIPs high.",
      code: `p := animatedchip.DefaultProps()
p.Label0, p.Label1, p.Label2 = "Home", "Search", "Profile"
p.ActiveColor = "#2563eb"
animatedchip.AnimatedChip(p)`,
    },
    {
      title: "Listening for a selection",
      description: "Pass Options.OnSelect to keep the chosen index in a signal. Read it back in the props function.",
      code: `selected := ui.NewSignal(0.0)

animatedchip.AnimatedChipFunc(func() animatedchip.Props {
	p := animatedchip.DefaultProps()
	p.Label0, p.Label1, p.Label2 = "Home", "Search", "Profile"
	p.Selected = selected.Peek()
	p.ActiveColor = "#2563eb"
	return p
}, animatedchip.Options{OnSelect: func(i int) { selected.Set(float64(i)) }})`,
    },
  ],
  notes: [
    {
      title: "Four chips",
      body: "reacticx is a compound component with any number of AnimatedChip.Item children, each with its own icon and label. This port takes up to four labels as Label0 to Label3 and draws a dot in place of the icon. Empty labels are skipped.",
    },
    {
      title: "Click to select",
      body: "Clicking a chip selects it and expands it with the same spring-like ease; the label fades in after the chip is about a third open. The website preview is a browser port of the same motion.",
    },
    {
      title: "Haptics",
      body: "reacticx can fire a light haptic on selection. MyGo has no haptic call, so this port does not. The default white ActiveColor with white LabelColor makes the selected label white on white; set a different ActiveColor, as the playground does.",
    },
    {
      title: "Paused",
      body: "Paused freezes the expand and colour animation. A chip selected while paused waits until it is unpaused.",
    },
  ],
};
