// Command energy-orb shows the Energy Orb with a control for its props.
//
//	go run ./examples/energy-orb
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/energy"
)

func demo() {
	// The state the controls set; the orb reads it for every frame.
	speed := ui.NewSignal(1.0)
	intensity := ui.NewSignal(2.0)
	glowRadius := ui.NewSignal(0.45)
	paused := ui.NewSignal(false)

	c0 := ui.NewSignal("#4D80FF")
	c1 := ui.NewSignal("#FF4D80")
	c2 := ui.NewSignal("#80FF4D")

	palette := func(label, a, b, c string) {
		ui.Button(label).OnClick(func() { c0.Set(a); c1.Set(b); c2.Set(c) })
	}

	ui.Row().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Align(s.Center), s.Justify(s.SpaceEvenly),
	).Children(func() {

		energy.OrbFunc(func() energy.Props {
			p := energy.DefaultProps()
			p.Width = 360 // read once, as the orb is built
			p.Height = 360
			p.Speed = speed.Peek()
			p.Intensity = intensity.Peek()
			p.GlowRadius = glowRadius.Peek()
			p.Color0 = c0.Peek()
			p.Color1 = c1.Peek()
			p.Color2 = c2.Peek()
			p.Paused = paused.Peek()
			return p
		})

		ui.Column().Style(s.Width(300), s.Gap(10), s.Align(s.Stretch)).Children(func() {
			ui.Text("Energy Orb").Style(s.FontSize(22), s.FontWeight(s.Bold))

			ui.Row().Style(s.Gap(6)).Children(func() {
				palette("Default", "#4D80FF", "#FF4D80", "#80FF4D")
				palette("Amber", "#FFF3B0", "#FFD166", "#FFB703")
				palette("Ocean", "#BDE0FE", "#48CAE4", "#023E8A")
				palette("Rose", "#FFE5EC", "#FF8FAB", "#9D0208")
			})

			ui.Textf("Speed %.2f", speed)
			ui.Slider(speed, 0, 4).Label("Speed")

			ui.Textf("Intensity %.2f", intensity)
			ui.Slider(intensity, 0, 4).Label("Intensity")

			ui.Textf("Glow radius %.2f", glowRadius)
			ui.Slider(glowRadius, 0, 1).Label("Glow radius")

			ui.Button("Pause / resume").OnClick(func() {
				paused.Update(func(v bool) bool { return !v })
			})
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Energy Orb",
			Width:   900,
			Height:  620,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
