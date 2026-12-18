import type { ComponentDef } from "../types";
import { WaveScrawlerPreview } from "./Preview";

// Keep this in step with wavescrawler/wavescrawlerconf/wavescrawlerconf.go:
// tests in registry.test.ts compare the field names, types, defaults and
// ranges with the Go source.
export const waveScrawler: ComponentDef = {
  slug: "wave-scrawler",
  title: "Wave Scrawler",
  summary: "An image carousel whose change of index sweeps through a curling wave displacement with colour separation.",
  goPackage: "wavescrawler",
  goDir: "wavescrawler",
  goFunc: "WaveScrawler",
  origin: { name: "reacticx WaveScrawler", url: "https://www.reacticx.com/components/wave-scrawler" },
  playgroundValues: { width: 260, height: 320 },
  thumbnailValues: { width: 150, height: 190 },
  Preview: WaveScrawlerPreview,
  props: [
    {
      key: "width", goField: "Width", goType: "float32", kind: "number", label: "Width",
      description: "Width in DIPs.", note: "Read once, when the component is built, because it sets the layout.",
      default: 320, range: [1, 4096], slider: { min: 160, max: 480, step: 10 },
    },
    {
      key: "height", goField: "Height", goType: "float32", kind: "number", label: "Height",
      description: "Height in DIPs.", note: "Read once, when the component is built.",
      default: 420, range: [1, 4096], slider: { min: 200, max: 560, step: 10 },
    },
    {
      key: "duration", goField: "Duration", goType: "float64", kind: "number", label: "Duration",
      description: "Length of the sweep in milliseconds.", default: 800, range: [50, 20000],
      slider: { min: 100, max: 4000, step: 50 },
    },
    {
      key: "amplitude", goField: "Amplitude", goType: "float64", kind: "number", label: "Amplitude",
      description: "Strength of the wave displacement.", default: 1, range: [0, 4],
      slider: { min: 0, max: 4, step: 0.01 },
    },
    {
      key: "waves", goField: "Waves", goType: "float64", kind: "number", label: "Waves",
      description: "Number of waves in the displacement pattern.", default: 30, range: [1, 100],
      slider: { min: 1, max: 80, step: 1 },
    },
    {
      key: "colorSeparation", goField: "ColorSeparation", goType: "float64", kind: "number", label: "Colour separation",
      description: "How far the red, green and blue samples separate.", default: 0.3, range: [0, 20],
      slider: { min: 0, max: 2, step: 0.01 },
    },
    {
      key: "index", goField: "Index", goType: "float64", kind: "number", label: "Index",
      description: "Which image to show. Changing it runs the wave sweep to that image.", default: 0, range: [0, 15],
      slider: { min: 0, max: 2, step: 1 },
    },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "Playback speed multiplier for the sweep.", default: 1, range: [0, 10],
      slider: { min: 0, max: 4, step: 0.05 },
    },
    {
      key: "paused", goField: "Paused", kind: "boolean", label: "Paused",
      description: "Freezes a running sweep.", default: false,
    },
  ],
  usage: [
    {
      title: "A wave sweep between built-in scenes",
      code: `p := wavescrawler.DefaultProps()
p.Width, p.Height = 320, 420
p.Index = 1
wavescrawler.WaveScrawler(p)`,
    },
    {
      title: "Your own images",
      description: "Pass at least two bitmaps in Options.Images; the sweep moves from one to the next.",
      code: `p := wavescrawler.DefaultProps()
wavescrawler.WaveScrawler(p, wavescrawler.Options{Images: []*ui.Bitmap{a, b, c}})`,
    },
    {
      title: "Props that change at runtime",
      description:
        "Give WaveScrawlerFunc a function and read signals with Peek; it runs for every frame the component draws.",
      code: `index := ui.NewSignal(0.0)

wavescrawler.WaveScrawlerFunc(func() wavescrawler.Props {
	p := wavescrawler.DefaultProps()
	p.Index = index.Peek()
	return p
})

ui.Button("Next image").OnClick(func() {
	index.Update(func(v float64) float64 { return float64((int(v) + 1) % 3) })
})`,
    },
  ],
  notes: [
    { title: "GPU", body: "The sweep is a fragment shader: a curling wave displacement is applied in opposite directions to the outgoing and incoming images, with the outgoing image's red, green and blue channels sampled at different offsets." },
    { title: "CPU renderers", body: "Where MyGo draws on the CPU (a virtual machine without a GPU, ui.Tester), the texture shader is slow, so the selected image is drawn still with no animation." },
    { title: "Images", body: "reacticx loads images from URIs. Here they come in Options.Images; fewer than two uses the built-in coral sunset, emerald valley and moonlit night scenes." },
    { title: "Index", body: "reacticx's index prop is Index here, as a number (clamped to 0 to 15 and rounded to the nearest image). Changing it runs the sweep with reacticx's cubic-bezier(0.4, 0, 0.2, 1) easing." },
    { title: "Paused", body: "Paused freezes a running sweep but keeps asking for frames, so resuming or changing Index shows at once." },
    { title: "No time jumps", body: "The animation clock counts a stalled frame, such as a hidden window, for at most 100 ms." },
  ],
};
