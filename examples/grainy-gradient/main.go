// Command grainy-gradient shows the Grainy Gradient with a control for its
// props.
//
//	go run ./examples/grainy-gradient
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/grainy"
)

func demo() {
	speed := ui.NewSignal(2.9)
	amplitude := ui.NewSignal(0.1)
	intensity := ui.NewSignal(0.112)
	grainSize := ui.NewSignal(1.9)
	brightness := ui.NewSignal(0.0)
	grain := ui.NewSignal(true)
	paused := ui.NewSignal(false)

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Align(s.Center), s.Justify(s.Center), s.Gap(10),
	).Children(func() {
		grainy.GrainyGradientFunc(func() grainy.Props {
			p := grainy.DefaultProps()
			p.Width = 360
			p.Height = 240
			p.Speed = speed.Peek()
			p.Amplitude = amplitude.Peek()
			p.GrainIntensity = intensity.Peek()
			p.GrainSize = grainSize.Peek()
			p.Brightness = brightness.Peek()
			p.GrainEnabled = grain.Peek()
			p.Paused = paused.Peek()
			return p
		})

		ui.Row().Style(s.Gap(10)).Children(func() {
			ui.Button("Pause / resume").OnClick(func() {
				paused.Update(func(v bool) bool { return !v })
			})
			ui.Button("Grain on / off").OnClick(func() {
				grain.Update(func(v bool) bool { return !v })
			})
		})

		ui.Textf("Speed %.2f", speed)
		ui.Slider(speed, 0, 6).Label("Speed").Style(s.Width(360))
		ui.Textf("Amplitude %.2f", amplitude)
		ui.Slider(amplitude, 0, 0.5).Label("Amplitude").Style(s.Width(360))
		ui.Textf("Grain intensity %.3f", intensity)
		ui.Slider(intensity, 0, 0.5).Label("Grain intensity").Style(s.Width(360))
		ui.Textf("Grain size %.1f", grainSize)
		ui.Slider(grainSize, 0.5, 8).Label("Grain size").Style(s.Width(360))
		ui.Textf("Brightness %.2f", brightness)
		ui.Slider(brightness, -0.5, 0.5).Label("Brightness").Style(s.Width(360))
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Grainy Gradient",
			Width:   640,
			Height:  720,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
