// Command wave-scrawler shows Wave Scrawler with a control for its props.
//
//	go run ./examples/wave-scrawler
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/wavescrawler"
)

func demo() {
	index := ui.NewSignal(0.0)
	duration := ui.NewSignal(800.0)
	amplitude := ui.NewSignal(1.0)
	waves := ui.NewSignal(30.0)
	separation := ui.NewSignal(0.3)
	speed := ui.NewSignal(1.0)
	paused := ui.NewSignal(false)

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Align(s.Center), s.Justify(s.Center), s.Gap(16),
	).Children(func() {
		ui.Box().Style(s.Width(280), s.Height(340), s.Radius(16), s.Overflow(s.Clip)).Children(func() {
			wavescrawler.WaveScrawlerFunc(func() wavescrawler.Props {
				p := wavescrawler.DefaultProps()
				p.Width, p.Height = 280, 340
				p.Duration = duration.Peek()
				p.Amplitude = amplitude.Peek()
				p.Waves = waves.Peek()
				p.ColorSeparation = separation.Peek()
				p.Index = index.Peek()
				p.Speed = speed.Peek()
				p.Paused = paused.Peek()
				return p
			})
		})

		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Button("Next image").OnClick(func() {
				index.Update(func(v float64) float64 { return float64((int(v) + 1) % 3) })
			})
			ui.Button("Pause / resume").OnClick(func() {
				paused.Update(func(v bool) bool { return !v })
			})
		})

		ui.Text("Click Next image to sweep between the three built-in scenes.").Style(s.FontSize(13), s.Opacity(0.7))

		ui.Column().Style(s.Width(420), s.Gap(8), s.Align(s.Stretch)).Children(func() {
			ui.Textf("Duration %.0f ms", duration)
			ui.Slider(duration, 100, 4000).Label("Duration (ms)")
			ui.Textf("Amplitude %.2f", amplitude)
			ui.Slider(amplitude, 0, 4).Label("Amplitude")
			ui.Textf("Waves %.0f", waves)
			ui.Slider(waves, 1, 80).Label("Waves")
			ui.Textf("Colour separation %.2f", separation)
			ui.Slider(separation, 0, 2).Label("Colour separation")
			ui.Textf("Speed %.2f", speed)
			ui.Slider(speed, 0, 4).Label("Speed")
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Wave Scrawler",
			Width:   700,
			Height:  860,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
