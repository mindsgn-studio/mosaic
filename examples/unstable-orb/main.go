// Command unstable-orb shows the Unstable Orb with a control for its props.
//
//	go run ./examples/unstable-orb
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/unstable"
)

func demo() {
	colorShift := ui.NewSignal(0.0)
	intensity := ui.NewSignal(0.6)
	speed := ui.NewSignal(1.0)
	paused := ui.NewSignal(false)

	// reacticx's colors array, as three signals.
	c1 := ui.NewSignal("#9C43FE")
	c2 := ui.NewSignal("#4CC2E9")
	c3 := ui.NewSignal("#101499")
	bg := ui.NewSignal("#000000")

	palette := func(label, a, b, c string) {
		ui.Button(label).OnClick(func() { c1.Set(a); c2.Set(b); c3.Set(c) })
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Align(s.Center), s.Justify(s.Center), s.Gap(18),
	).Children(func() {

		unstable.OrbFunc(func() unstable.Props {
			p := unstable.DefaultProps()
			p.Width = 420 // read once, as the orb is built
			p.Height = 260
			p.ColorShift = colorShift.Peek()
			p.Intensity = intensity.Peek()
			p.Speed = speed.Peek()
			p.Background = bg.Peek()
			p.Color1 = c1.Peek()
			p.Color2 = c2.Peek()
			p.Color3 = c3.Peek()
			p.Paused = paused.Peek()
			return p
		})

		ui.Row().Style(s.Gap(6)).Children(func() {
			palette("Original", "#9C43FE", "#4CC2E9", "#101499")
			palette("Ember", "#ed5d1f", "#FFD84D", "#9c4f03")
			palette("Ocean", "#00f5d4", "#00bbf9", "#023e8a")
			palette("Neon", "#f72585", "#b5179e", "#4cc9f0")
			ui.Button("Black / white").OnClick(func() {
				if bg.Peek() == "#000000" {
					bg.Set("#ffffff")
				} else {
					bg.Set("#000000")
				}
			})
		})

		ui.Column().Style(s.Width(420), s.Gap(8), s.Align(s.Stretch)).Children(func() {
			ui.Textf("Color shift %.0f°", colorShift)
			ui.Slider(colorShift, -180, 180).Label("Color shift")

			ui.Textf("Intensity %.2f", intensity)
			ui.Slider(intensity, 0, 3).Label("Intensity")

			ui.Textf("Speed %.2f", speed)
			ui.Slider(speed, 0, 4).Label("Speed")

			ui.Button("Pause / resume").OnClick(func() {
				paused.Update(func(v bool) bool { return !v })
			})
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Unstable Orb",
			Width:   900,
			Height:  760,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
