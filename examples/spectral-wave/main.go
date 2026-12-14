// Command spectral-wave shows the Spectral Wave with a control for its props.
//
//	go run ./examples/spectral-wave
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/spectral"
)

func demo() {
	// The state the controls set; the wave reads it for every frame.
	iterations := ui.NewSignal(6.0)
	scale := ui.NewSignal(1.2)
	offset := ui.NewSignal(500.0)
	spread := ui.NewSignal(80.0)
	speed := ui.NewSignal(1.0)
	timeScale := ui.NewSignal(0.6)
	border := ui.NewSignal(0.0)
	glow := ui.NewSignal(0.0)
	brightness := ui.NewSignal(1.0)
	paused := ui.NewSignal(false)

	// reacticx's colors array, as three signals. All empty is the spectrum.
	c0 := ui.NewSignal("")
	c1 := ui.NewSignal("")
	c2 := ui.NewSignal("")

	palette := func(label, a, b, c string) {
		ui.Button(label).OnClick(func() { c0.Set(a); c1.Set(b); c2.Set(c) })
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Align(s.Center), s.Justify(s.Center), s.Gap(18),
	).Children(func() {

		spectral.WaveFunc(func() spectral.Props {
			p := spectral.DefaultProps()
			p.Width = 420 // read once, as the wave is built
			p.Height = 96
			p.BorderRadius = 24
			p.Iterations = iterations.Peek()
			p.Scale = scale.Peek()
			p.WavelengthOffset = offset.Peek()
			p.WavelengthRange = spread.Peek()
			p.Speed = speed.Peek()
			p.TimeScale = timeScale.Peek()
			p.BorderWidth = border.Peek()
			p.BorderGlow = glow.Peek()
			p.Brightness = brightness.Peek()
			p.Color0 = c0.Peek()
			p.Color1 = c1.Peek()
			p.Color2 = c2.Peek()
			p.Paused = paused.Peek()
			return p
		})

		ui.Row().Style(s.Gap(6)).Children(func() {
			palette("Spectral", "", "", "")
			palette("Sunset", "#ff6b35", "#f7c59f", "#3a0ca3")
			palette("Ocean", "#00f5d4", "#00bbf9", "#023e8a")
			palette("Neon", "#f72585", "#b5179e", "#4cc9f0")
		})

		ui.Column().Style(s.Width(420), s.Gap(8), s.Align(s.Stretch)).Children(func() {
			ui.Textf("Iterations %.1f", iterations)
			ui.Slider(iterations, 0, 12).Label("Iterations")

			ui.Textf("Scale %.2f", scale)
			ui.Slider(scale, 0.5, 2.5).Label("Scale")

			ui.Textf("Wavelength offset %.0f nm", offset)
			ui.Slider(offset, 380, 700).Label("Wavelength offset")

			ui.Textf("Wavelength range %.0f nm", spread)
			ui.Slider(spread, 0, 200).Label("Wavelength range")

			ui.Textf("Speed %.2f", speed)
			ui.Slider(speed, 0, 4).Label("Speed")

			ui.Textf("Time scale %.2f", timeScale)
			ui.Slider(timeScale, 0, 2).Label("Time scale")

			ui.Textf("Border width %.1f", border)
			ui.Slider(border, 0, 20).Label("Border width")

			ui.Textf("Border glow %.2f", glow)
			ui.Slider(glow, 0, 2).Label("Border glow")

			ui.Textf("Brightness %.2f", brightness)
			ui.Slider(brightness, 0, 2).Label("Brightness")

			ui.Button("Pause / resume").OnClick(func() {
				paused.Update(func(v bool) bool { return !v })
			})
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Spectral Wave",
			Width:   900,
			Height:  820,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
