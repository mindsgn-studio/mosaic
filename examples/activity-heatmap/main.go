// Command activity-heatmap shows the Activity Heatmap with a control for its
// props: weeks, cell size, accent, the summary and the legend, and the level
// rule.
//
//	go run ./examples/activity-heatmap
package main

import (
	"log"
	"math"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/activityheatmap"
)

// sample makes about half a year of practice minutes: a slow start, a week
// off, a long run and a streak still going today, as SwiftPieces' sample does.
func sample(today time.Time) []activityheatmap.Day {
	var seed uint64 = 0x9e3779b97f4a7c15
	random := func() float64 {
		seed = seed*6364136223846793005 + 1442695040888963407
		return float64(seed>>33) / float64(uint64(1)<<31)
	}
	var out []activityheatmap.Day
	for back := 0; back < 140; back++ {
		day := today.AddDate(0, 0, -back)
		r := random()
		weekend := day.Weekday() == time.Saturday || day.Weekday() == time.Sunday
		var active bool
		switch {
		case back == 0:
			active = true
		case back <= 11 || (back >= 48 && back <= 78):
			active = true
		case back == 12 || (back >= 41 && back <= 47) || back == 79:
			active = false
		case back <= 40:
			active = r > map[bool]float64{true: 0.45, false: 0.18}[weekend]
		default:
			active = r > map[bool]float64{true: 0.7, false: 0.45}[weekend]
		}
		if !active {
			continue
		}
		base := 25.0
		if back > 80 {
			base = 15
		}
		value := math.Round(base + r*70)
		if back == 0 {
			value = 35
		}
		out = append(out, activityheatmap.Day{Date: day, Value: value})
	}
	return out
}

func demo() {
	weeks := ui.NewSignal(20.0)
	cell := ui.NewSignal(18.0)
	accent := ui.NewSignal("#ff3b30")
	summary := ui.NewSignal(true)
	legend := ui.NewSignal(true)
	fixed := ui.NewSignal(false)

	// Read the signals here, with Get, so this view is rebuilt when one
	// changes: the heatmap reads its props and data once, as it is built.
	p := activityheatmap.DefaultProps()
	p.Weeks = weeks.Get()
	p.MaxCellSize = cell.Get()
	p.MinCellSize = math.Min(10, cell.Get())
	p.Accent = accent.Get()
	p.ShowsSummary = summary.Get()
	p.ShowsLegend = legend.Get()

	d := activityheatmap.Data{
		Days:         sample(time.Now()),
		FirstWeekday: time.Monday,
	}
	if fixed.Get() {
		d.Thresholds = []float64{15, 30, 45, 60}
	}

	preset := func(label, hex string) {
		ui.Button(label).OnClick(func() { accent.Set(hex) })
	}
	toggle := func(label string, sig *ui.Signal[bool]) {
		ui.Button(label).OnClick(func() { sig.Update(func(v bool) bool { return !v }) })
	}

	ui.Row().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Padding(20),
		s.Align(s.Center), s.Justify(s.Center), s.Gap(28),
	).Children(func() {
		activityheatmap.ActivityHeatmap(p, d)

		ui.Column().Style(s.Width(280), s.Gap(10), s.Align(s.Stretch)).Children(func() {
			ui.Text("Activity Heatmap").Style(s.FontSize(22), s.FontWeight(s.Bold))
			ui.Text("Practice minutes, as a streak calendar.").Style(s.FontSize(13), s.Opacity(0.7))

			ui.Row().Style(s.Gap(6)).Children(func() {
				preset("Red", "#ff3b30")
				preset("Amber", "#f59e0b")
				preset("Green", "#10b981")
				preset("Blue", "#3b82f6")
			})

			ui.Textf("Weeks %.0f", weeks)
			ui.Slider(weeks, 4, 52).Label("Weeks")

			ui.Textf("Cell size %.0f", cell)
			ui.Slider(cell, 8, 28).Label("Cell size")

			toggle("Summary on / off", summary)
			toggle("Legend on / off", legend)
			toggle("Automatic / threshold levels", fixed)
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Activity Heatmap",
			Width:   960,
			Height:  560,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
