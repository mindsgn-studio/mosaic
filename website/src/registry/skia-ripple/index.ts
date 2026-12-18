import type { ComponentDef } from "../types";
import { SkiaRipplePreview } from "./Preview";

// Keep this in step with skiaripple/skiarippleconf/skiarippleconf.go: tests in
// registry.test.ts compare the field names, types, defaults and ranges with
// the Go source.
export const skiaRipple: ComponentDef = {
  slug: "skia-ripple",
  title: "Skia Ripple",
  summary: "A tap sends a damped ripple through an image, warping it and brightening the crests.",
  goPackage: "skiaripple",
  goDir: "skiaripple",
  goFunc: "SkiaRipple",
  origin: { name: "reacticx SkiaRippleEffect", url: "https://www.reacticx.com/components/skia-ripple" },
  playgroundValues: { width: 320, height: 340, borderRadius: 24 },
  thumbnailValues: { width: 160, height: 170, borderRadius: 16 },
  Preview: SkiaRipplePreview,
  props: [
    {
      key: "width", goField: "Width", goType: "float32", kind: "number", label: "Width",
      description: "Width in DIPs.", note: "Read once, when the component is built, because it sets the layout.",
      default: 320, range: [1, 4096], slider: { min: 160, max: 480, step: 10 },
    },
    {
      key: "height", goField: "Height", goType: "float32", kind: "number", label: "Height",
      description: "Height in DIPs.", note: "Read once, when the component is built.",
      default: 320, range: [1, 4096], slider: { min: 160, max: 480, step: 10 },
    },
    {
      key: "amplitude", goField: "Amplitude", goType: "float64", kind: "number", label: "Amplitude",
      description: "Peak displacement of the ripple in DIPs.", default: 12, range: [0, 100],
      slider: { min: 0, max: 40, step: 0.5 },
    },
    {
      key: "frequency", goField: "Frequency", goType: "float64", kind: "number", label: "Frequency",
      description: "Angular frequency of the ripple; higher makes tighter rings.", default: 15, range: [0, 100],
      slider: { min: 0, max: 40, step: 0.5 },
    },
    {
      key: "decay", goField: "Decay", goType: "float64", kind: "number", label: "Decay",
      description: "How fast the ripple fades with time.", default: 8, range: [0, 50],
      slider: { min: 0, max: 20, step: 0.1 },
    },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "How fast the ripple travels, in DIPs a second.", default: 1200, range: [1, 10000],
      slider: { min: 100, max: 4000, step: 50 },
    },
    {
      key: "duration", goField: "Duration", goType: "float64", kind: "number", label: "Duration",
      description: "How long a ripple lasts, in seconds.", default: 4, range: [0.1, 30],
      slider: { min: 0.5, max: 10, step: 0.5 },
    },
    {
      key: "borderRadius", goField: "BorderRadius", goType: "float64", kind: "number", label: "Border radius",
      description: "Corner radius in DIPs.", default: 0, range: [0, 4096],
      slider: { min: 0, max: 120, step: 1 },
    },
    {
      key: "paused", goField: "Paused", kind: "boolean", label: "Paused",
      description: "Freezes a running ripple.", default: false,
    },
  ],
  usage: [
    {
      title: "A card that ripples when tapped",
      code: `p := skiaripple.DefaultProps()
p.Width, p.Height = 320, 320
p.BorderRadius = 24
skiaripple.SkiaRipple(p)`,
    },
    {
      title: "Your own image",
      description: "Pass the content in Options.Image. Without one, the built-in violet-to-coral card is used.",
      code: `img, _ := ui.DecodeBitmap(png)
p := skiaripple.DefaultProps()
skiaripple.SkiaRipple(p, skiaripple.Options{Image: img})`,
    },
    {
      title: "Props that change at runtime",
      description:
        "Give SkiaRippleFunc a function. It runs for every frame the component draws, so read signals with Peek and the component follows them.",
      code: `amplitude := ui.NewSignal(12.0)
paused := ui.NewSignal(false)

skiaripple.SkiaRippleFunc(func() skiaripple.Props {
	p := skiaripple.DefaultProps()
	p.Amplitude = amplitude.Peek()
	p.Paused = paused.Peek()
	return p
})

ui.Slider(amplitude, 0, 40).Label("Amplitude")`,
    },
  ],
  notes: [
    { title: "GPU", body: "The ripple is a fragment shader: the distance to the tap sets a delay, then a damped sine wave displaces the image sample along the radial direction and brightens the crest." },
    { title: "CPU renderers", body: "Where MyGo draws on the CPU (a virtual machine without a GPU, ui.Tester), the texture shader is slow, so the image is drawn still with no animation." },
    { title: "Pointer", body: "A press anywhere on the card starts a ripple at that point. It follows MyGo's pointer events, so mouse, trackpad, pen and touch all work." },
    { title: "Images", body: "reacticx snapshots its children. MyGo has no child snapshot here, so the image comes in Options.Image; nil uses the built-in card." },
    { title: "Speed and Duration", body: "Speed is reacticx's propagation speed in DIPs a second, not an animation multiplier. Duration is how long a ripple lasts before the card settles." },
    { title: "Paused", body: "Paused freezes a running ripple but keeps asking for frames, so resuming shows at once." },
    { title: "No time jumps", body: "The ripple clock counts a stalled frame, such as a hidden window, for at most 100 ms." },
  ],
};
