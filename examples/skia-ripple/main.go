// Command skia-ripple shows Skia Ripple with a control for its props.
//
//	go run ./examples/skia-ripple
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/skiaripple"
)

func demo() {
	amplitude := ui.NewSignal(12.0)
	frequency := ui.NewSignal(15.0)
	decay := ui.NewSignal(8.0)
	speed := ui.NewSignal(1200.0)
	duration := ui.NewSignal(4.0)
	radius := ui.NewSignal(24.0)
	paused := ui.NewSignal(false)

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Align(s.Center), s.Justify(s.Center), s.Gap(16),
	).Children(func() {
		ui.Box().Style(s.Width(320), s.Height(340), s.Radius(24), s.Overflow(s.Clip)).Children(func() {
			skiaripple.SkiaRippleFunc(func() skiaripple.Props {
				p := skiaripple.DefaultProps()
				p.Width, p.Height = 320, 340
				p.Amplitude = amplitude.Peek()
				p.Frequency = frequency.Peek()
				p.Decay = decay.Peek()
				p.Speed = speed.Peek()
				p.Duration = duration.Peek()
				p.BorderRadius = radius.Peek()
				p.Paused = paused.Peek()
				return p
			})
		})

		ui.Text("Click the card to send a ripple.").Style(s.FontSize(13), s.Opacity(0.7))

		ui.Column().Style(s.Width(420), s.Gap(8), s.Align(s.Stretch)).Children(func() {
			ui.Textf("Amplitude %.1f", amplitude)
			ui.Slider(amplitude, 0, 40).Label("Amplitude")
			ui.Textf("Frequency %.1f", frequency)
			ui.Slider(frequency, 0, 40).Label("Frequency")
			ui.Textf("Decay %.1f", decay)
			ui.Slider(decay, 0, 20).Label("Decay")
			ui.Textf("Speed %.0f", speed)
			ui.Slider(speed, 100, 4000).Label("Speed")
			ui.Textf("Duration %.1f s", duration)
			ui.Slider(duration, 0.5, 10).Label("Duration")
			ui.Textf("Border radius %.0f", radius)
			ui.Slider(radius, 0, 120).Label("Border radius")
			ui.Button("Pause / resume").OnClick(func() {
				paused.Update(func(v bool) bool { return !v })
			})
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Skia Ripple",
			Width:   700,
			Height:  860,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
