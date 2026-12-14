// Command nebula-orb shows the Nebula Orb with a control for every prop.
//
//	go run ./examples/nebula-orb
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/nebula"
)

func demo() {
	// The state the controls set; the orb reads it for every frame.
	color := ui.NewSignal("#1a73f2")
	speed := ui.NewSignal(1.0)
	turbulence := ui.NewSignal(1.0)
	detail := ui.NewSignal(4.0)
	contrast := ui.NewSignal(1.5)
	edge := ui.NewSignal(0.08)
	paused := ui.NewSignal(false)

	preset := func(label, hex string) {
		ui.Button(label).OnClick(func() { color.Set(hex) })
	}

	ui.Row().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Align(s.Center), s.Justify(s.SpaceEvenly),
	).Children(func() {

		nebula.OrbFunc(func() nebula.Props {
			p := nebula.DefaultProps()
			p.Size = 320 // read once, as the orb is built
			p.Color = color.Peek()
			p.Speed = speed.Peek()
			p.Turbulence = turbulence.Peek()
			p.Detail = detail.Peek()
			p.Contrast = contrast.Peek()
			p.EdgeSoftness = edge.Peek()
			p.Paused = paused.Peek()
			return p
		})

		ui.Column().Style(s.Width(300), s.Gap(10), s.Align(s.Stretch)).Children(func() {
			ui.Text("Nebula Orb").Style(s.FontSize(22), s.FontWeight(s.Bold))

			ui.Row().Style(s.Gap(6)).Children(func() {
				preset("Blue", "#1a73f2")
				preset("Violet", "#8b5cf6")
				preset("Ember", "#f97316")
				preset("Emerald", "#10b981")
			})

			ui.Textf("Speed %.2f", speed)
			ui.Slider(speed, 0, 4).Label("Speed")

			ui.Textf("Turbulence %.2f", turbulence)
			ui.Slider(turbulence, 0, 3).Label("Turbulence")

			ui.Textf("Detail %.0f", detail)
			ui.StepSlider(detail, 1, 6, 1).Label("Detail")

			ui.Textf("Contrast %.2f", contrast)
			ui.Slider(contrast, 0.5, 3).Label("Contrast")

			ui.Textf("Edge softness %.2f", edge)
			ui.Slider(edge, 0, 0.6).Label("Edge softness")

			ui.Button("Pause / resume").OnClick(func() {
				paused.Update(func(v bool) bool { return !v })
			})
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Nebula Orb",
			Width:   900,
			Height:  560,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
