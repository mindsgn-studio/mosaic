import type { ComponentDef } from "../types";
import { ShockwavePreview } from "./Preview";

// Keep this in step with shockwave/shockwaveconf/shockwaveconf.go: tests in
// registry.test.ts compare the field names, types, defaults and ranges with
// the Go source.
export const shockwave: ComponentDef = {
  slug: "shockwave",
  title: "Shockwave",
  summary: "A transition between two images that sweeps through an expanding ring of lensing and colour separation.",
  goPackage: "shockwave",
  goDir: "shockwave",
  goFunc: "Shockwave",
  origin: { name: "reacticx Shockwave", url: "https://www.reacticx.com/components/shockwave" },
  playgroundValues: { width: 300, height: 320 },
  thumbnailValues: { width: 160, height: 180 },
  Preview: ShockwavePreview,
  props: [
    {
      key: "width", goField: "Width", goType: "float32", kind: "number", label: "Width",
      description: "Width in DIPs.", note: "Read once, when the component is built, because it sets the layout.",
      default: 300, range: [1, 4096], slider: { min: 160, max: 480, step: 10 },
    },
    {
      key: "height", goField: "Height", goType: "float32", kind: "number", label: "Height",
      description: "Height in DIPs.", note: "Read once, when the component is built.",
      default: 300, range: [1, 4096], slider: { min: 160, max: 480, step: 10 },
    },
    {
      key: "duration", goField: "Duration", goType: "float64", kind: "number", label: "Duration",
      description: "Length of the transition in milliseconds.", default: 900, range: [50, 20000],
      slider: { min: 100, max: 4000, step: 50 },
    },
    {
      key: "originX", goField: "OriginX", goType: "float64", kind: "number", label: "Origin X",
      description: "Horizontal origin of the shockwave in DIPs. -1 is the centre.",
      default: -1, range: [-1, 4096], slider: { min: -1, max: 400, step: 1 },
    },
    {
      key: "originY", goField: "OriginY", goType: "float64", kind: "number", label: "Origin Y",
      description: "Vertical origin of the shockwave in DIPs. -1 is the centre.",
      default: -1, range: [-1, 4096], slider: { min: -1, max: 400, step: 1 },
    },
    {
      key: "shockStrength", goField: "ShockStrength", goType: "float64", kind: "number", label: "Shock strength",
      description: "Strength of the lensing ring.", default: 0.12, range: [0, 2],
      slider: { min: 0, max: 1.5, step: 0.01 },
    },
    {
      key: "lensingSpread", goField: "LensingSpread", goType: "float64", kind: "number", label: "Lensing spread",
      description: "How far the red, green and blue samples separate.", default: 0.2, range: [0, 3],
      slider: { min: 0, max: 1.5, step: 0.01 },
    },
    {
      key: "to", goField: "To", kind: "boolean", label: "To",
      description: "Shows the From image when off; turning it on (or off) runs the shockwave to the other image.", default: false,
    },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "Playback speed multiplier for the transition.", default: 1, range: [0, 10],
      slider: { min: 0, max: 4, step: 0.05 },
    },
    {
      key: "paused", goField: "Paused", kind: "boolean", label: "Paused",
      description: "Freezes a running transition.", default: false,
    },
  ],
  usage: [
    {
      title: "A shockwave between two images",
      description: "Change To to play the transition. Without Options, the built-in sunset and night scenes are used.",
      code: `p := shockwave.DefaultProps()
p.Width, p.Height = 300, 320
p.To = true
shockwave.Shockwave(p)`,
    },
    {
      title: "Your own images",
      code: `p := shockwave.DefaultProps()
shockwave.Shockwave(p, shockwave.Options{From: fromBitmap, To: toBitmap})`,
    },
    {
      title: "Props that change at runtime",
      description:
        "Give ShockwaveFunc a function and read signals with Peek; it runs for every frame the component draws.",
      code: `to := ui.NewSignal(false)

shockwave.ShockwaveFunc(func() shockwave.Props {
	p := shockwave.DefaultProps()
	p.To = to.Peek()
	return p
})

ui.Button("Play transition").OnClick(func() {
	to.Update(func(v bool) bool { return !v })
})`,
    },
  ],
  notes: [
    { title: "GPU", body: "The transition is a fragment shader: an expanding ring of lensing distorts three colour-separated samples of each image, then mixes between them as the ring sweeps out." },
    { title: "CPU renderers", body: "Where MyGo draws on the CPU (a virtual machine without a GPU, ui.Tester), the shader is slow, so the target image is drawn still with no animation." },
    { title: "Images", body: "reacticx snapshots two child views. MyGo has no child snapshot here, so the images come in Options.From and Options.To; nil uses the built-in sunset and night scenes." },
    { title: "To", body: "reacticx's value prop (\"from\" or \"to\") is To here: changing it runs the transition from the image on screen to the new one." },
    { title: "Paused", body: "Paused freezes a running transition but keeps asking for frames, so resuming or changing To shows at once." },
    { title: "No time jumps", body: "The animation clock counts a stalled frame, such as a hidden window, for at most 100 ms." },
  ],
};
