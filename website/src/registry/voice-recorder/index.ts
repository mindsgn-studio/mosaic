import type { ComponentDef } from "../types";
import { VoiceRecorderPreview } from "./Preview";

// Keep this in step with voicerecorder/voicerecorderconf/voicerecorderconf.go:
// tests in registry.test.ts compare the field names, types, defaults and
// ranges with the Go source.
export const voiceRecorder: ComponentDef = {
  slug: "voice-recorder",
  title: "Voice Recorder",
  summary: "Hold to record a voice message: the mic swells, a capsule shows the clock and live bars, slide to cancel, or slide up to lock hands-free.",
  goPackage: "voicerecorder",
  goDir: "voicerecorder",
  goFunc: "VoiceRecorder",
  origin: {
    name: "SwiftPieces Voice Recorder",
    url: "https://swiftpieces.com/docs/components/media/voice-recorder",
  },
  playgroundValues: { height: 60, barWidth: 4 },
  thumbnailValues: { accent: "#ff0000" },
  Preview: VoiceRecorderPreview,
  props: [
    {
      key: "height", goField: "Height", goType: "float64", kind: "number", label: "Height",
      description: "The control's height and the mic's diameter, in DIPs.",
      note: "Read once, when the control is built, because it sets the layout.",
      default: 52, range: [44, 200], slider: { min: 44, max: 120, step: 2 },
    },
    {
      key: "accent", goField: "Accent", kind: "color", label: "Accent",
      description: "The recording mic, the send button and the countdown.", default: "#ff0000",
      swatches: [
        { label: "House red", value: "#ff0000" }, { label: "Sky", value: "#2e8bff" },
        { label: "Sage", value: "#2fb48c" }, { label: "Butter", value: "#ffc21a" },
      ],
    },
    {
      key: "accentInk", goField: "AccentInk", kind: "color", label: "Accent ink",
      description: "Glyphs and digits drawn on the accent.", default: "#141414",
      swatches: [{ label: "Ink", value: "#141414" }, { label: "Paper", value: "#f4f3ef" }],
    },
    {
      key: "labelColor", goField: "LabelColor", kind: "color", optional: true, label: "Label color",
      description: "Mic glyph at rest, the clock and the hints. Empty follows the theme.", default: "",
    },
    {
      key: "secondaryColor", goField: "SecondaryColor", kind: "color", optional: true, label: "Secondary color",
      description: "The slide hint and the lock lane's glyphs. Empty follows the theme.", default: "",
    },
    {
      key: "barsColor", goField: "BarsColor", kind: "color", optional: true, label: "Bars color",
      description: "The live level bars. Empty follows the theme.", default: "",
    },
    {
      key: "barWidth", goField: "BarWidth", goType: "float64", kind: "number", label: "Bar width",
      description: "Width of one level bar, in DIPs.", default: 3, range: [1, 20],
      slider: { min: 1, max: 8, step: 0.5 },
    },
    {
      key: "barSpacing", goField: "BarSpacing", goType: "float64", kind: "number", label: "Bar spacing",
      description: "Gap between level bars, in DIPs.", default: 2, range: [0, 20],
      slider: { min: 0, max: 8, step: 0.5 },
    },
    {
      key: "minDuration", goField: "MinDuration", goType: "float64", kind: "number", label: "Minimum duration",
      description: "The shortest take sent, in seconds. Shorter takes and taps are discarded with a hint.", default: 0.6,
      range: [0, 60], slider: { min: 0, max: 3, step: 0.1 },
    },
    {
      key: "maxDuration", goField: "MaxDuration", goType: "float64", kind: "number", label: "Maximum duration",
      description: "The longest take, in seconds. The last ten count down on red, and at the maximum the take is sent.",
      default: 300, range: [1, 3600], slider: { min: 5, max: 600, step: 5 },
    },
  ],
  usage: [
    {
      title: "With the simulated source",
      description:
        "MyGo has no microphone capture, so the recorder takes a Source. Simulated records a speech-like tone for previews, demos and tests.",
      code: `voicerecorder.VoiceRecorder(voicerecorder.DefaultProps(), voicerecorder.Options{
	Source: voicerecorder.Simulated{},
	OnSend: func(r voicerecorder.Recording) {
		upload(r.Path) // a WAV in the temporary directory
	},
	OnCancel: func() { fmt.Println("discarded") },
})`,
    },
    {
      title: "A real microphone",
      description:
        "Implement Source with your platform's input, or a native module, and return a Capture of mono float32 samples. Read blocks until it has samples, Close must unblock it.",
      code: `type micSource struct{ /* ... */ }

func (m micSource) Start() (voicerecorder.Capture, error) {
	return m.open() // Rate(), Read([]float32), Close()
}`,
    },
    {
      title: "Props that change at runtime",
      description:
        "Give VoiceRecorderFunc a function. It runs for every frame the recorder draws, so read signals with Peek. Height is read once, because it sets the layout.",
      code: `paused := ui.NewSignal(false)
accent := ui.NewSignal("#ff0000")

voicerecorder.VoiceRecorderFunc(func() voicerecorder.Props {
	p := voicerecorder.DefaultProps()
	p.Paused = paused.Peek()
	p.Accent = accent.Peek()
	return p
}, opts)`,
    },
  ],
  notes: [
    {
      title: "An independent implementation",
      body: "The interaction is inspired by SwiftPieces' Voice Recorder, but none of its source is copied: the spring solver, drawing and API are mosaic's own. SwiftPieces is licensed with a Commons Clause, which does not allow redistributing its pieces as ports.",
    },
    {
      title: "Where the audio comes from",
      body: "MyGo has no microphone capture. The component owns the UI, gestures, clock, waveform and the WAV it writes; a Source supplies PCM. Simulated is built in, and an app plugs in a real microphone by implementing Source.",
    },
    {
      title: "WAV, not M4A",
      body: "A finished take is a mono WAV in the temporary directory, written by MyGo's audio package. Duration and up to 160 waveform samples come with it.",
    },
    {
      title: "The gestures",
      body: "Hold the mic for 180 ms to start. Slide toward the leading edge to discard, slide up 56 DIPs to lock hands-free, or let go to send. Locked, the mic is a send button and a trash bubble deletes the take.",
    },
    {
      title: "Reduce Motion",
      body: "The swell, colour and press stay; the release settles without dipping or coasting, and a tap blooms in place instead of sending a ring out.",
    },
  ],
};
