// Command range-lens shows the Range Lens over a year of daily samples.
//
//	go run ./examples/range-lens
package main

import (
	"log"
	"math"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/rangelens"
	"github.com/mindsgn-studio/mosaic/rangelens/rangelensconf"
)

// year is 365 daily samples: a slow season, a weekly rhythm and some noise.
func year() []rangelens.Sample {
	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	out := make([]rangelens.Sample, 365)
	for i := range out {
		f := float64(i)
		v := 6400 + 2200*math.Sin(f*0.035) + 900*math.Sin(f*0.9) + float64((i*137)%700)
		out[i] = rangelens.Sample{Date: start.AddDate(0, 0, i), Value: v}
	}
	return out
}

func demo() {
	samples := year()
	lastSixWeeks := func() rangelens.Range {
		n := len(samples)
		return rangelens.Range{Start: samples[n-42].Date, End: samples[n-1].Date}
	}
	selection := ui.NewSignal(lastSixWeeks())
	status := ui.NewSignal("Drag the lens, pull its handles, or tap the strip.")
	chart := ui.NewSignal(160.0)
	numeral := ui.NewSignal(32.0)
	minimum := ui.NewSignal(7.0)
	average := ui.NewSignal(true)
	accent := ui.NewSignal("#ff0000")

	preset := func(label, color string) {
		ui.Button(label).OnClick(func() { accent.Set(color) })
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(24), s.Gap(16),
	).Children(func() {
		ui.Text("Range Lens").Style(s.FontSize(26), s.FontWeight(s.Bold))
		ui.Text("A year of daily steps: drag the window, resize it by its handles, tap to centre, double-tap to show all.").
			Style(s.FontSize(13), s.Opacity(0.7))
		ui.Text(status).Style(s.FontSize(13), s.Opacity(0.7))

		ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
			preset("Red", "#ff0000")
			preset("Sky", "#2e8bff")
			preset("Sage", "#2fb48c")
			preset("Butter", "#ffc21a")
			ui.Checkbox(average, "Average rule")
			ui.Button("Last six weeks").OnClick(func() { selection.Set(lastSixWeeks()) })
		})

		ui.Box().Style(
			s.Width(s.Fill), s.Grow(1),
			s.Background(s.Palette.Surface),
			s.Radius(16), s.Padding(16),
		).Children(func() {
			rangelens.RangeLensFunc(func() rangelens.Props {
				p := rangelens.DefaultProps()
				p.ChartHeight = chart.Peek()
				p.NumeralSize = numeral.Peek()
				p.MinimumSpan = minimum.Peek()
				p.ShowsAverage = average.Peek()
				p.Accent = accent.Peek()
				return p
			}, rangelens.Options{
				Samples:   samples,
				Selection: func() rangelens.Range { return selection.Peek() },
				OnSelect: func(r rangelens.Range) {
					selection.Set(r)
					status.Set(rangelensconf.DateRange(r.Start, r.End, samples[len(samples)-1].Date.Year()))
				},
				Summary:  rangelens.Average,
				Unit:     "steps a day",
				Messages: rangelens.DefaultMessages(),
			})
		})

		ui.Column().Style(s.Gap(6)).Children(func() {
			ui.Textf("Detail height %.0f", chart)
			ui.Slider(chart, 80, 300).Label("Detail height")
			ui.Textf("Numeral size %.0f", numeral)
			ui.Slider(numeral, 17, 64).Label("Numeral size")
			ui.Textf("Minimum span %.0f samples", minimum)
			ui.Slider(minimum, 1, 30).Label("Minimum span")
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Range Lens",
			Width:   960,
			Height:  760,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
