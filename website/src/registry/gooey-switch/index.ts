import type { ComponentDef } from "../types";
import { GooeySwitchPreview } from "./Preview";

// Keep this in step with gooeyswitch/gooeyswitchconf/gooeyswitchconf.go:
// tests in registry.test.ts compare the fields, types, defaults and ranges
// with the Go source.
export const gooeySwitch: ComponentDef = {
  slug: "gooey-switch",
  title: "Gooey Switch",
  summary: "A switch whose blob stretches and squishes between two side blobs, joined by a bridge, with a check or cross inside.",
  goPackage: "gooeyswitch",
  goDir: "gooeyswitch",
  goFunc: "GooeySwitch",
  origin: { name: "reacticx GooeySwitch", url: "https://www.reacticx.com/components/gooey-switch" },
  playgroundValues: { size: 200 },
  thumbnailValues: { size: 160 },
  Preview: GooeySwitchPreview,
  props: [
    { key: "active", goField: "Active", kind: "boolean", label: "Active", description: "Starts on.", default: false },
    {
      key: "size", goField: "Size", goType: "float32", kind: "number", label: "Size",
      description: "Switch width in DIPs; height is 0.6 of it.", note: "Read once, when the component is built, because it sets the layout.",
      default: 200, range: [80, 400], slider: { min: 120, max: 280, step: 1 },
    },
    {
      key: "inactiveColor", goField: "InactiveColor", kind: "color", label: "Inactive color",
      description: "Blob colour when off.", default: "#9CA3AF",
      swatches: [
        { label: "Gray", value: "#9CA3AF" }, { label: "Sand", value: "#D6C7A1" },
        { label: "Rose", value: "#FB7185" }, { label: "Sky", value: "#38BDF8" },
      ],
    },
    {
      key: "activeColor", goField: "ActiveColor", kind: "color", label: "Active color",
      description: "Blob colour when on.", default: "#34D399",
      swatches: [
        { label: "Mint", value: "#34D399" }, { label: "Sky", value: "#38BDF8" },
        { label: "Rose", value: "#FB7185" }, { label: "Amber", value: "#FBBF24" },
      ],
    },
    {
      key: "trackColor", goField: "TrackColor", kind: "color", label: "Track color",
      description: "Side blobs, bridge and outer blob colour.", default: "#1F2937",
      swatches: [
        { label: "Ink", value: "#1F2937" }, { label: "Plum", value: "#3B1D4A" },
        { label: "Forest", value: "#14532D" }, { label: "Slate", value: "#334155" },
      ],
    },
    {
      key: "iconTint", goField: "IconTint", kind: "color", label: "Icon tint",
      description: "Check and cross colour.", default: "#FFFFFF",
      swatches: [
        { label: "White", value: "#FFFFFF" }, { label: "Ink", value: "#111827" },
        { label: "Butter", value: "#FFC21A" }, { label: "Sky", value: "#2E8BFF" },
      ],
    },
    {
      key: "toggleThreshold", goField: "ToggleThreshold", goType: "float64", kind: "number", label: "Toggle threshold",
      description: "Progress above which a drag turns the switch on.", default: 0.5, range: [0, 1],
      slider: { min: 0, max: 1, step: 0.05 },
    },
    { key: "isDisabled", goField: "IsDisabled", kind: "boolean", label: "Is disabled", description: "Ignores clicks and drags and draws at half opacity.", default: false },
    { key: "showIcons", goField: "ShowIcons", kind: "boolean", label: "Show icons", description: "Draws the check and cross.", default: true },
    {
      key: "gooey", goField: "Gooey", goType: "float64", kind: "number", label: "Gooey",
      description: "Blur threshold strength, kept for parity.", note: "MyGo has no blur filter, so the Go component draws crisp shapes; the browser preview uses the value in its SVG filter.",
      default: 35, range: [0, 100], slider: { min: 0, max: 100, step: 1 },
    },
    {
      key: "stretchX", goField: "StretchX", goType: "float64", kind: "number", label: "Stretch X",
      description: "Blob width stretch at mid travel.", default: 1.18, range: [1, 2],
      slider: { min: 1, max: 1.6, step: 0.01 },
    },
    {
      key: "squishY", goField: "SquishY", goType: "float64", kind: "number", label: "Squish Y",
      description: "Blob height squish at mid travel.", default: 0.88, range: [0.4, 1],
      slider: { min: 0.6, max: 1, step: 0.01 },
    },
    {
      key: "sideBlobScale", goField: "SideBlobScale", goType: "float64", kind: "number", label: "Side blob scale",
      description: "Side blob radius as a fraction of the main blob.", default: 0.82, range: [0.4, 1.2],
      slider: { min: 0.4, max: 1.2, step: 0.01 },
    },
    { key: "connectorShow", goField: "ConnectorShow", kind: "boolean", label: "Connector show", description: "Draws the bridge between the side blobs.", default: true },
    {
      key: "connectorHeight", goField: "ConnectorHeight", goType: "float64", kind: "number", label: "Connector height",
      description: "Bridge height as a fraction of switch height.", default: 0.35, range: [0.1, 0.8],
      slider: { min: 0.1, max: 0.8, step: 0.01 },
    },
    {
      key: "connectorOffset", goField: "ConnectorOffset", goType: "float64", kind: "number", label: "Connector offset",
      description: "Bridge vertical offset in DIPs.", default: 0, range: [-40, 40],
      slider: { min: -40, max: 40, step: 1 },
    },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "Spring speed multiplier.", default: 1, range: [0, 10], slider: { min: 0, max: 4, step: 0.05 },
    },
    { key: "paused", goField: "Paused", kind: "boolean", label: "Paused", description: "Freezes the spring animation.", default: false },
  ],
  usage: [
    {
      title: "A switch",
      description: "Click to toggle, or drag the blob past the threshold.",
      code: `p := gooeyswitch.DefaultProps()
p.Size = 220
gooeyswitch.GooeySwitch(p)`,
    },
    {
      title: "Keeping the state in a signal",
      description: "Options.OnToggle receives the new state after a click or drag.",
      code: `on := ui.NewSignal(false)

gooeyswitch.GooeySwitchFunc(func() gooeyswitch.Props {
	p := gooeyswitch.DefaultProps()
	p.Active = on.Peek()
	return p
}, gooeyswitch.Options{OnToggle: func(v bool) { on.Set(v) }})`,
    },
  ],
  notes: [
    {
      title: "Crisp shapes instead of blur",
      body: "reacticx blurs the track layer and applies a colour matrix with Gooey as the alpha multiplier to melt the blobs together. MyGo has no blur filter, so the Go component draws the side blobs, bridge and outer blob as crisp shapes. The browser preview uses an SVG blur and colour matrix, so it shows the full gooey look.",
    },
    {
      title: "Flat props",
      body: "The original groups deformation (stretchX, squishY, sideBlobScale), connector (show, height, offset) and animation (damping, stiffness, mass) in objects. This port flattens them into props and uses the original's default spring: damping 15, stiffness 120, mass 0.8.",
    },
    {
      title: "Drag and tap",
      body: "A press with less than 3 DIPs of movement is a tap and flips the switch. A drag moves the blob between the two side blobs; on release, a velocity over 500 DIPs/s decides the direction, otherwise ToggleThreshold does. IsDisabled ignores both.",
    },
    {
      title: "Icons",
      body: "The original accepts renderActiveIcon and renderInactiveIcon callbacks. This port draws a check and a cross with MyGo paths, tinted with IconTint, and scales and fades them with the same progress ranges as the original.",
    },
  ],
};
