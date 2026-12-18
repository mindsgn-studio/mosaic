// Command elastic-slider shows Elastic Slider with a control for its props.
//
//	go run ./examples/elastic-slider
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/elasticslider"
)

func demo() {
	width := ui.NewSignal(280.0)
	value := ui.NewSignal(50.0)
	min := ui.NewSignal(0.0)
	max := ui.NewSignal(100.0)
	step := ui.NewSignal(1.0)
	stepped := ui.NewSignal(false)
	trackColor := ui.NewSignal("#9CA3AF")
	fillColor := ui.NewSignal("#6B7280")
	iconColor := ui.NewSignal("#6B7280")
	speed := ui.NewSignal(1.0)
	paused := ui.NewSignal(false)

	swatch := func(sig *ui.Signal[string], label, hex string) {
		ui.Button(label).OnClick(func() { sig.Set(hex) })
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(24), s.Gap(14), s.Align(s.Center),
	).Children(func() {
		ui.Box().Style(
			s.Width(460), s.Height(150),
			s.Radius(16),
			s.Background(s.RGBA(11, 13, 20, 1)),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			elasticslider.ElasticSliderFunc(func() elasticslider.Props {
				p := elasticslider.DefaultProps()
				p.Width = float32(width.Peek())
				p.Value = value.Peek()
				p.Min = min.Peek()
				p.Max = max.Peek()
				p.Step = step.Peek()
				p.IsStepped = stepped.Peek()
				p.TrackColor = trackColor.Peek()
				p.FillColor = fillColor.Peek()
				p.IconColor = iconColor.Peek()
				p.Speed = speed.Peek()
				p.Paused = paused.Peek()
				return p
			}, elasticslider.Options{
				OnValueChange: func(v float64) { value.Set(v) },
				OnDragEnd:     func(v float64) { value.Set(v) },
			})
		})

		ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
			swatch(trackColor, "Track gray", "#9CA3AF")
			swatch(trackColor, "Track slate", "#64748B")
			swatch(trackColor, "Track rose", "#F43F5E")
			swatch(fillColor, "Fill gray", "#6B7280")
			swatch(fillColor, "Fill ink", "#374151")
			swatch(fillColor, "Fill mint", "#34D399")
			swatch(iconColor, "Icons paper", "#F6F3EC")
			swatch(iconColor, "Icons butter", "#FFC21A")
		})

		ui.Column().Style(s.Width(420), s.Gap(5), s.Align(s.Stretch)).Children(func() {
			ui.Textf("Width %.0f", width)
			ui.Slider(width, 180, 360).Label("Width")
			ui.Textf("Value %.0f", value)
			ui.Slider(value, min.Peek(), max.Peek()).Label("Value")
			ui.Textf("Min %.0f", min)
			ui.Slider(min, -50, 50).Label("Min")
			ui.Textf("Max %.0f", max)
			ui.Slider(max, 50, 150).Label("Max")
			ui.Textf("Step %.1f", step)
			ui.Slider(step, 1, 20).Label("Step")
			ui.Textf("Speed %.2f", speed)
			ui.Slider(speed, 0, 4).Label("Speed")
			ui.Checkbox(stepped, "Is stepped")
			ui.Checkbox(paused, "Paused")
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Elastic Slider",
			Width:   680,
			Height:  820,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
