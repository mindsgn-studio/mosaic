// Command aurora shows the Aurora with a control for its props.
//
//	go run ./examples/aurora
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/aurora"
)

func demo() {
	// The state the controls set; the aurora reads it for every frame.
	speed := ui.NewSignal(0.5)
	intensity := ui.NewSignal(1.0)
	dirX := ui.NewSignal(9.0)
	dirY := ui.NewSignal(-9.0)
	paused := ui.NewSignal(false)

	c0 := ui.NewSignal("#00ff87")
	c1 := ui.NewSignal("#60efff")
	c2 := ui.NewSignal("#b967ff")

	palette := func(label, a, b, c string) {
		ui.Button(label).OnClick(func() { c0.Set(a); c1.Set(b); c2.Set(c) })
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Align(s.Center), s.Justify(s.Center), s.Gap(16),
	).Children(func() {

		aurora.AuroraFunc(func() aurora.Props {
			p := aurora.DefaultProps()
			p.Width = 480 // read once, as the aurora is built
			p.Height = 240
			p.Speed = speed.Peek()
			p.Intensity = intensity.Peek()
			p.WaveDirectionX = dirX.Peek()
			p.WaveDirectionY = dirY.Peek()
			p.AuroraColor0 = c0.Peek()
			p.AuroraColor1 = c1.Peek()
			p.AuroraColor2 = c2.Peek()
			p.Paused = paused.Peek()
			return p
		})

		ui.Row().Style(s.Gap(6)).Children(func() {
			palette("Classic", "#00ff87", "#60efff", "#b967ff")
			palette("Sunset", "#ff6b35", "#f7c59f", "#3a0ca3")
			palette("Ocean", "#00f5d4", "#00bbf9", "#023e8a")
			palette("Neon", "#f72585", "#b5179e", "#4cc9f0")
		})

		ui.Column().Style(s.Width(480), s.Gap(8), s.Align(s.Stretch)).Children(func() {
			ui.Textf("Speed %.2f", speed)
			ui.Slider(speed, 0, 4).Label("Speed")

			ui.Textf("Intensity %.2f", intensity)
			ui.Slider(intensity, 0, 2).Label("Intensity")

			ui.Textf("Direction X %.0f", dirX)
			ui.Slider(dirX, -20, 20).Label("Wave direction X")

			ui.Textf("Direction Y %.0f", dirY)
			ui.Slider(dirY, -20, 20).Label("Wave direction Y")

			ui.Button("Pause / resume").OnClick(func() {
				paused.Update(func(v bool) bool { return !v })
			})
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Aurora",
			Width:   900,
			Height:  760,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
