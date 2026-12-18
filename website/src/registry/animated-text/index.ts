import type { ComponentDef } from "../types";
import { AnimatedTextPreview } from "./Preview";

// Keep this in step with animatedtext/animatedtextconf/animatedtextconf.go:
// tests in registry.test.ts compare the field names, types, defaults and
// ranges with the Go source.
export const animatedText: ComponentDef = {
  slug: "animated-text",
  title: "Animated Text",
  summary: "Text whose characters stagger in and out with a spring, a fade and a soft blur.",
  goPackage: "animatedtext",
  goDir: "animatedtext",
  goFunc: "AnimatedText",
  origin: { name: "reacticx AnimatedText", url: "https://www.reacticx.com/components/animated-text" },
  playgroundValues: { fontSize: 56 },
  thumbnailValues: { fontSize: 40 },
  Preview: AnimatedTextPreview,
  props: [
    {
      key: "text", goField: "Text", kind: "text", label: "Text",
      description: "The text to animate. Changing it runs the exit, then the enter.", default: "Animated Text",
    },
    {
      key: "fontSize", goField: "FontSize", goType: "float64", kind: "number", label: "Font size",
      description: "Font size in DIPs.", note: "Read once, when the component is built, because it sets the height.",
      default: 48, range: [8, 400], slider: { min: 16, max: 96, step: 1 },
    },
    {
      key: "color", goField: "Color", kind: "color", optional: true, label: "Color",
      description: "Text colour. Empty follows the theme's text colour.", default: "",
      swatches: [
        { label: "Paper", value: "#ffffff" }, { label: "Ink", value: "#141414" },
        { label: "Sky", value: "#2e8bff" }, { label: "Butter", value: "#ffc21a" },
      ],
    },
    {
      key: "characterDelay", goField: "CharacterDelay", goType: "float64", kind: "number", label: "Character delay",
      description: "Delay between characters in milliseconds.", default: 40, range: [0, 1000],
      slider: { min: 0, max: 200, step: 1 },
    },
    {
      key: "enterDuration", goField: "EnterDuration", goType: "float64", kind: "number", label: "Enter duration",
      description: "Length of each character's fade in, in milliseconds.", default: 350, range: [0, 5000],
      slider: { min: 50, max: 1200, step: 10 },
    },
    {
      key: "exitDuration", goField: "ExitDuration", goType: "float64", kind: "number", label: "Exit duration",
      description: "Length of each character's fade out, in milliseconds.", default: 250, range: [0, 5000],
      slider: { min: 50, max: 1200, step: 10 },
    },
    {
      key: "maxBlur", goField: "MaxBlur", goType: "float64", kind: "number", label: "Max blur",
      description: "Strongest blur on each character. MyGo has no text blur, so soft ghost copies stand in for it.",
      default: 12, range: [0, 64], slider: { min: 0, max: 32, step: 1 },
    },
    {
      key: "springDamping", goField: "SpringDamping", goType: "float64", kind: "number", label: "Spring damping",
      description: "Damping of the enter spring.", default: 14, range: [0.1, 100],
      slider: { min: 2, max: 40, step: 0.5 },
    },
    {
      key: "springStiffness", goField: "SpringStiffness", goType: "float64", kind: "number", label: "Spring stiffness",
      description: "Stiffness of the enter spring.", default: 120, range: [1, 2000],
      slider: { min: 20, max: 400, step: 5 },
    },
    {
      key: "springMass", goField: "SpringMass", goType: "float64", kind: "number", label: "Spring mass",
      description: "Mass of the enter spring.", default: 0.6, range: [0.01, 20],
      slider: { min: 0.1, max: 3, step: 0.05 },
    },
    {
      key: "enterTranslateY", goField: "EnterTranslateY", goType: "float64", kind: "number", label: "Enter Y",
      description: "Where each character starts on the way in, in DIPs.", default: 25, range: [-1000, 1000],
      slider: { min: -80, max: 80, step: 1 },
    },
    {
      key: "enterScale", goField: "EnterScale", goType: "float64", kind: "number", label: "Enter scale",
      description: "Scale each character starts at on the way in.", default: 0.5, range: [0, 10],
      slider: { min: 0, max: 1.5, step: 0.01 },
    },
    {
      key: "enterRotate", goField: "EnterRotate", goType: "float64", kind: "number", label: "Enter rotate",
      description: "Rotation each character starts at on the way in, in degrees.", default: 0, range: [-360, 360],
      slider: { min: -90, max: 90, step: 1 },
    },
    {
      key: "exitTranslateY", goField: "ExitTranslateY", goType: "float64", kind: "number", label: "Exit Y",
      description: "Where each character ends on the way out, in DIPs.", default: -20, range: [-1000, 1000],
      slider: { min: -80, max: 80, step: 1 },
    },
    {
      key: "exitScale", goField: "ExitScale", goType: "float64", kind: "number", label: "Exit scale",
      description: "Scale each character ends at on the way out.", default: 0.8, range: [0, 10],
      slider: { min: 0, max: 1.5, step: 0.01 },
    },
    {
      key: "exitRotate", goField: "ExitRotate", goType: "float64", kind: "number", label: "Exit rotate",
      description: "Rotation each character ends at on the way out, in degrees.", default: -15, range: [-360, 360],
      slider: { min: -90, max: 90, step: 1 },
    },
    {
      key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed",
      description: "Animation speed. Changing it never makes the text jump.", default: 1, range: [0, 10],
      slider: { min: 0, max: 4, step: 0.05 },
    },
    {
      key: "paused", goField: "Paused", kind: "boolean", label: "Paused",
      description: "Freezes the animation.", default: false,
    },
  ],
  usage: [
    {
      title: "Text that staggers in",
      description: "The component fills the width its parent gives it. Wrap it in a box with a size.",
      code: `p := animatedtext.DefaultProps()
p.Text = "Hello"
p.FontSize = 56
p.Color = "#ffffff"
animatedtext.AnimatedText(p)`,
    },
    {
      title: "Props that change at runtime",
      description:
        "Give AnimatedTextFunc a function. It runs for every frame the component draws, so read signals with Peek; changing Text runs the exit, then the enter.",
      code: `text := ui.NewSignal("Animated Text")
paused := ui.NewSignal(false)

animatedtext.AnimatedTextFunc(func() animatedtext.Props {
	p := animatedtext.DefaultProps()
	p.Text = text.Peek()
	p.Paused = paused.Peek()
	return p
})`,
    },
  ],
  notes: [
    {
      title: "No text blur",
      body: "MyGo's painter has no text blur. The port draws soft ghost copies of each character instead of expo-blur's BlurView. The look is close, not pixel-identical.",
    },
    {
      title: "Enter and exit",
      body: "Each character enters with a fade and a spring on translate, scale and rotation. When Text changes, the old text exits first, then the new text enters. reacticx overlaps the two; this port runs them in sequence.",
    },
    {
      title: "Spring",
      body: "The enter spring uses the same damping, stiffness and mass as reacticx, integrated in small fixed steps. The exit uses a cubic ease-in, as the original does.",
    },
    {
      title: "Paused",
      body: "Paused freezes the animation but keeps the frame loop going, so unpausing shows at once.",
    },
    {
      title: "Reduce Motion",
      body: "The website preview shows the final text with no animation when the visitor prefers reduced motion. In an app, read ui.Painter.ReduceMotion or pass Paused.",
    },
    {
      title: "No time jumps",
      body: "The animation clock counts a stalled frame, such as a hidden window, for at most 100 ms.",
    },
  ],
};
