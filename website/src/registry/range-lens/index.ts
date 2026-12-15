import type { ComponentDef } from "../types";
import { RangeLensPreview } from "./Preview";

// Keep this in step with rangelens/rangelensconf/rangelensconf.go: tests in
// registry.test.ts compare the field names, types, defaults and ranges with
// the Go source.
export const rangeLens: ComponentDef = {
  slug: "range-lens",
  title: "Range Lens",
  summary: "An overview and detail chart for long series: drag and resize a lens over the whole range to read the window's summary.",
  goPackage: "rangelens",
  goDir: "rangelens",
  goFunc: "RangeLens",
  origin: {
    name: "SwiftPieces Range Lens",
    url: "https://swiftpieces.com/docs/components/data/range-lens",
  },
  playgroundValues: { chartHeight: 140 },
  thumbnailValues: {},
  Preview: RangeLensPreview,
  props: [
    {
      key: "chartHeight", goField: "ChartHeight", goType: "float64", kind: "number", label: "Chart height",
      description: "The detail chart's plot height, in DIPs.", default: 160, range: [80, 600],
      slider: { min: 80, max: 300, step: 5 },
    },
    {
      key: "numeralSize", goField: "NumeralSize", goType: "float64", kind: "number", label: "Numeral size",
      description: "The readout numeral's size, in DIPs.", default: 32, range: [17, 96],
      slider: { min: 17, max: 64, step: 1 },
    },
    {
      key: "accent", goField: "Accent", kind: "color", label: "Accent",
      description: "The average rule, its chip and a held handle.", default: "#ff0000",
      swatches: [
        { label: "House red", value: "#ff0000" }, { label: "Sky", value: "#2e8bff" },
        { label: "Sage", value: "#2fb48c" }, { label: "Butter", value: "#ffc21a" },
      ],
    },
    {
      key: "accentInk", goField: "AccentInk", kind: "color", label: "Accent ink",
      description: "Text and the grip on the accent.", default: "#141414",
      swatches: [{ label: "Ink", value: "#141414" }, { label: "Paper", value: "#f4f3ef" }],
    },
    {
      key: "textColor", goField: "TextColor", kind: "color", optional: true, label: "Text color",
      description: "The numeral, the detail bars and the lit strip bars. Empty follows the theme.", default: "",
    },
    {
      key: "secondaryColor", goField: "SecondaryColor", kind: "color", optional: true, label: "Secondary color",
      description: "The caption, unit, dates and handle grips. Empty follows the theme.", default: "",
    },
    {
      key: "tertiaryColor", goField: "TertiaryColor", kind: "color", optional: true, label: "Tertiary color",
      description: "The axis labels. Empty follows the theme.", default: "",
    },
    {
      key: "dimColor", goField: "DimColor", kind: "color", optional: true, label: "Dim color",
      description: "The strip's bars outside the window. Empty mixes the text colour into the ground.", default: "",
    },
    {
      key: "gridColor", goField: "GridColor", kind: "color", optional: true, label: "Grid color",
      description: "The detail chart's gridlines. Empty follows the theme's border.", default: "",
    },
    {
      key: "trackColor", goField: "TrackColor", kind: "color", optional: true, label: "Track color",
      description: "The track under the strip. Empty follows the theme's background.", default: "",
    },
    {
      key: "minimumSpan", goField: "MinimumSpan", goType: "float64", kind: "number", label: "Minimum span",
      description: "The fewest samples the window may cover. Resizing stops there and never inverts.",
      default: 7, range: [1, 1000], slider: { min: 1, max: 30, step: 1 },
    },
    {
      key: "showsAverage", goField: "ShowsAverage", kind: "boolean", label: "Average rule",
      description: "Draws the window's average as a dashed rule with an avg chip on the value axis.", default: true,
    },
  ],
  usage: [
    {
      title: "A year of daily samples",
      description:
        "Pass the series and keep the window in your own state. window(last: 42, of: samples) opens on the last six weeks.",
      code: `samples := []rangelens.Sample{{Date: day, Value: 8412}, /* ... */}
selection := ui.NewSignal(rangelens.LastWindow(42, samples))

rangelens.RangeLens(rangelens.DefaultProps(), rangelens.Options{
	Samples:   samples,
	Selection: func() rangelens.Range { return selection.Peek() },
	OnSelect:  func(r rangelens.Range) { selection.Set(r) },
	Summary:   rangelens.Average,
	Unit:      "steps a day",
})`,
    },
    {
      title: "Props that change at runtime",
      description: "Give RangeLensFunc a function that reads signals with Peek; the height is read once, as it is built.",
      code: `rangelens.RangeLensFunc(func() rangelens.Props {
	p := rangelens.DefaultProps()
	p.ChartHeight = height.Peek()
	p.MinimumSpan = minimum.Peek()
	p.ShowsAverage = average.Peek()
	return p
}, opts)`,
    },
  ],
  notes: [
    {
      title: "An independent implementation",
      body: "The interaction is inspired by SwiftPieces' Range Lens, but none of its source is copied: the model, drawing and API are mosaic's own. SwiftPieces is licensed with a Commons Clause, which does not allow redistributing its pieces as ports.",
    },
    {
      title: "The window is yours",
      body: "Selection reads your state and OnSelect writes it, live while the lens moves and once more when it lands. Set a new window from outside and the lens glides there; a window wider than the series shows all of it.",
    },
    {
      title: "Summary and unit",
      body: "Summary picks the readout's figure (Average, Total, Maximum or Minimum) and Unit is what the numbers count. Both are options, not props, because the playground has no enum control.",
    },
    {
      title: "Gestures",
      body: "Drag the slab to move the window, drag a handle or within about 22 DIPs of an edge to resize it, tap the strip beside the lens to centre it there, and double-tap to show everything and again to go back. The keyboard moves with the arrows, widens with up and narrows with down, and toggles all with Space.",
    },
    {
      title: "What differs from SwiftPieces",
      body: "There are no haptics, no liquid-glass material (the lens is a translucent fill with handles), and a vertical swipe that starts on the strip is taken by the lens rather than scrolling the page. The readout, chart, strip, lens, marks, gestures, minimum span and show-all are all here.",
    },
  ],
};
