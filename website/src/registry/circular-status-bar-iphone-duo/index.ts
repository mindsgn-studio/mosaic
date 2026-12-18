import type { ComponentDef } from "../types";
import { StatusDuoPreview } from "./Preview";

// Keep this in step with statusduo/statusduoconf/statusduoconf.go: tests in
// registry.test.ts compare the fields, types, defaults and ranges with the
// Go source.
export const circularStatusBarIphoneDuo: ComponentDef = {
  slug: "circular-status-bar-iphone-duo",
  title: "Circular Status Bar iPhone Duo",
  summary: "Cellular bars collapse and fly into a ring around Wi-Fi while the battery squeezes into an orbiting arc.",
  goPackage: "statusduo",
  goDir: "statusduo",
  goFunc: "StatusDuo",
  origin: { name: "reacticx CircularStatusBarIphoneDuo", url: "https://www.reacticx.com/components/circular-status-bar-iphone-duo" },
  playgroundValues: { size: 360 },
  thumbnailValues: { size: 200 },
  Preview: StatusDuoPreview,
  props: [
    {
      key: "size", goField: "Size", goType: "float32", kind: "number", label: "Size",
      description: "Width in DIPs. Height is 380/600 of it.", note: "Read once, when the component is built, because it sets the layout.",
      default: 320, range: [80, 1200], slider: { min: 120, max: 480, step: 4 },
    },
    {
      key: "color", goField: "Color", kind: "color", label: "Color",
      description: "Glyph colour.", default: "#FFFFFF",
      swatches: [
        { label: "White", value: "#FFFFFF" }, { label: "Paper", value: "#f6f3ec" },
        { label: "Sky", value: "#2e8bff" }, { label: "Butter", value: "#ffc21a" },
      ],
    },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "Timeline speed multiplier.", default: 1, range: [0, 10], slider: { min: 0, max: 4, step: 0.05 },
    },
    { key: "loop", goField: "Loop", kind: "boolean", label: "Loop", description: "Repeats the timeline after a hold.", default: true },
    {
      key: "loopDelay", goField: "LoopDelay", goType: "float64", kind: "number", label: "Loop delay",
      description: "Hold at the end of the timeline in milliseconds.", default: 533, range: [0, 10000],
      slider: { min: 0, max: 2000, step: 10 },
    },
    { key: "autoPlay", goField: "AutoPlay", kind: "boolean", label: "Auto play", description: "Runs the timeline. False holds the start pose.", default: true },
    { key: "reverse", goField: "Reverse", kind: "boolean", label: "Reverse", description: "With Loop, plays forward then back.", default: false },
    {
      key: "accessibilityLabel", goField: "AccessibilityLabel", kind: "text", label: "Accessibility label",
      description: "Spoken description of the glyph.", default: "Cellular signal and battery morph into a ring around Wi-Fi",
    },
    { key: "paused", goField: "Paused", kind: "boolean", label: "Paused", description: "Freezes the timeline.", default: false },
  ],
  usage: [
    {
      title: "One loop",
      description: "The timeline is 3.2 seconds long. It holds at the end for LoopDelay and repeats when Loop is on.",
      code: `p := statusduo.DefaultProps()
p.Size = 320
p.Color = "#f6f3ec"
statusduo.StatusDuo(p)`,
    },
    {
      title: "Playing once, then back",
      description: "With Loop and Reverse on, the glyphs play forward and then backwards, holding at both ends.",
      code: `p := statusduo.DefaultProps()
p.Size = 320
p.Loop = true
p.Reverse = true
p.LoopDelay = 800
statusduo.StatusDuo(p)`,
    },
  ],
  notes: [
    {
      title: "Ported timeline",
      body: "The signal collapse and flight, Wi-Fi settle, battery squeeze and orbiting arc use the same phases, springs and geometry as reacticx's helper.ts. The whole glyph is drawn in a 600 by 380 box and scaled to Size.",
    },
    {
      title: "Auto play off",
      body: "With AutoPlay false the glyph holds its start pose: four bars, the Wi-Fi mark and the full battery. Set Loop false to run the 3.2 s timeline once; Options.OnAnimationEnd runs when it finishes.",
    },
    {
      title: "Paused and Speed",
      body: "Speed scales the timeline clock and LoopDelay hold; Paused freezes both. A stalled frame counts for at most 100 ms, so the morph never jumps.",
    },
  ],
};
