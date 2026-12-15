import type { ComponentDef } from "../types";
import { ActivityHeatmapPreview } from "./Preview";

// Keep this in step with activityheatmap/activityheatmapconf/activityheatmapconf.go: tests in registry.test.ts
// compare the field names, types, defaults and ranges with the Go source.
export const activityHeatmap: ComponentDef = {
  slug: "activity-heatmap",
  title: "Activity Heatmap",
  summary: "A streak calendar: weeks of shaded day cells under the current streak, with a day callout.",
  goPackage: "activityheatmap",
  goDir: "activityheatmap",
  goFunc: "ActivityHeatmap",
  origin: { name: "SwiftPieces ActivityHeatmap", url: "https://swiftpieces.com/docs/components/data/activity-heatmap" },
  playgroundValues: { weeks: 26 },
  thumbnailValues: { weeks: 14, maxCellSize: 16 },
  Preview: ActivityHeatmapPreview,
  props: [
    {
      key: "weeks", goField: "Weeks", goType: "float64", kind: "number", label: "Weeks",
      description: "Week columns shown, oldest leading. It is rounded.",
      default: 20, range: [1, 530], slider: { min: 4, max: 52, step: 1 },
    },
    {
      key: "width", goField: "Width", goType: "float64", kind: "number", label: "Width",
      description: "Overall width in DIPs. 0 fits the grid at its largest cell size.",
      note: "The cells shrink to fit, down to Min cell size, and the grid is clipped past that.",
      default: 0, range: [0, 4096], slider: { min: 0, max: 800, step: 10 },
    },
    {
      key: "minCellSize", goField: "MinCellSize", goType: "float64", kind: "number", label: "Min cell size",
      description: "Smallest cell, in DIPs, before the grid is clipped.",
      default: 10, range: [6, 64], slider: { min: 6, max: 24, step: 1 },
    },
    {
      key: "maxCellSize", goField: "MaxCellSize", goType: "float64", kind: "number", label: "Max cell size",
      description: "Largest cell, in DIPs.",
      default: 20, range: [6, 64], slider: { min: 8, max: 32, step: 1 },
    },
    {
      key: "cellSpacing", goField: "CellSpacing", goType: "float64", kind: "number", label: "Cell spacing",
      description: "Gap between cells, in DIPs.",
      default: 3, range: [0, 16], slider: { min: 0, max: 10, step: 1 },
    },
    {
      key: "cellRadius", goField: "CellRadius", goType: "float64", kind: "number", label: "Cell radius",
      description: "Cell corner radius, in DIPs.",
      default: 4, range: [0, 32], slider: { min: 0, max: 12, step: 1 },
    },
    {
      key: "accent", goField: "Accent", kind: "color", label: "Accent",
      description: "The top shade, which the lower ones mix from. #rgb or #rrggbb.", default: "#ff3b30",
      swatches: [
        { label: "Red", value: "#ff3b30" }, { label: "Amber", value: "#f59e0b" },
        { label: "Green", value: "#10b981" }, { label: "Blue", value: "#3b82f6" },
      ],
    },
    {
      key: "ground", goField: "Ground", kind: "color", optional: true, label: "Ground",
      description: "What the shades mix into: set it to the surface the heatmap sits on. Empty follows the theme.",
      default: "",
    },
    {
      key: "showsSummary", goField: "ShowsSummary", kind: "boolean", label: "Shows summary",
      description: "The current streak, the longest streak and the active days above the grid.", default: true,
    },
    {
      key: "showsLegend", goField: "ShowsLegend", kind: "boolean", label: "Shows legend",
      description: "The less-to-more shades under the grid.", default: true,
    },
  ],
  usage: [
    {
      title: "A heatmap",
      code: `p := activityheatmap.DefaultProps()
p.Weeks = 26

activityheatmap.ActivityHeatmap(p, activityheatmap.Data{
	Days: []activityheatmap.Day{
		{Date: time.Now(), Value: 45},
		{Date: time.Now().AddDate(0, 0, -1), Value: 20},
	},
	FirstWeekday: time.Monday,
})`,
    },
    {
      title: "Following signals",
      description:
        "Props and data are read once, as the heatmap is built. Read signals with Get where you build it, and the view around it rebuilds when they change.",
      code: `weeks := ui.NewSignal(20.0)

activityheatmap.ActivityHeatmapFunc(func() activityheatmap.Props {
	p := activityheatmap.DefaultProps()
	p.Weeks = weeks.Get()
	return p
}, func() activityheatmap.Data {
	return activityheatmap.Data{Days: days()}
})

ui.Slider(weeks, 4, 52).Label("Weeks")`,
    },
    {
      title: "Levels and figures",
      description:
        "Thresholds map values to shades, and the first one decides what counts as an active day. SummaryOf reads the same figures without drawing.",
      code: `d := activityheatmap.Data{
	Days:       days(),
	Thresholds: []float64{1, 3, 6, 10},
}
s := activityheatmap.SummaryOf(d, 20)
ui.Textf("%d day streak", s.CurrentStreak)
activityheatmap.ActivityHeatmap(activityheatmap.DefaultProps(), d)`,
    },
  ],
  notes: [
    { title: "The grid", body: "Columns are weeks, oldest leading, and rows are weekdays in the first weekday's order, so Monday-first regions get Monday on top. Days step at noon, so daylight saving changes and leap days never skip or double a cell." },
    { title: "Levels", body: "Level 0 is the empty field; 1 to 4 are solid steps of the accent mixed into the ground, up to the pure accent. Automatic splits the non-zero days in view into quartiles, so one huge day does not wash out the rest. Thresholds set the minimum of each level." },
    { title: "Streaks", body: "The current streak counts back from the last day and stays alive until midnight while today has nothing yet; it looks back through all the data, so a streak that began before the first visible week counts in full. The longest streak and the active days cover the visible weeks." },
    { title: "Selecting a day", body: "Drag across the grid or press the arrow keys to read a day: it lifts out of the grid and a callout shows its date and value. A tap keeps a day and a second tap clears it. Vertical swipes still scroll the page." },
    { title: "Reimplemented, not copied", body: "This is an original Go implementation of the idea and behaviour of SwiftPieces' ActivityHeatmap, drawn with MyGo's Painter. SwiftPieces is MIT with the Commons Clause, which limits redistributing its pieces or ports of them: check the licence before publishing a port." },
    { title: "Not ported yet", body: "Liquid glass, the entrance wave and lifted-day springs, horizontal scrolling, right-to-left mirroring, the VoiceOver audio graph and the haptic ticks. The grid also moves on when the view rebuilds, not at midnight by itself. The WebAssembly tab runs the real Go component." },
  ],
};
