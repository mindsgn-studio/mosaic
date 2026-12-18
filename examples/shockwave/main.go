// Command shockwave shows the Shockwave transition with a control for its
// props.
//
//	go run ./examples/shockwave
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/shockwave"
)

func demo() {
	to := ui.NewSignal(false)
	duration := ui.NewSignal(900.0)
	strength := ui.NewSignal(0.12)
	spread := ui.NewSignal(0.2)
	speed := ui.NewSignal(1.0)
	paused := ui.NewSignal(false)

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Align(s.Center), s.Justify(s.Center), s.Gap(16),
	).Children(func() {
		ui.Box().Style(s.Width(300), s.Height(320), s.Radius(16), s.Overflow(s.Clip)).Children(func() {
			shockwave.ShockwaveFunc(func() shockwave.Props {
				p := shockwave.DefaultProps()
				p.Width, p.Height = 300, 320
				p.Duration = duration.Peek()
				p.ShockStrength = strength.Peek()
				p.LensingSpread = spread.Peek()
				p.Speed = speed.Peek()
				p.To = to.Peek()
				p.Paused = paused.Peek()
				return p
			})
		})

		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Button("Play transition").OnClick(func() {
				to.Update(func(v bool) bool { return !v })
			})
			ui.Button("Pause / resume").OnClick(func() {
				paused.Update(func(v bool) bool { return !v })
			})
		})

		ui.Text("Click Play transition to run the shockwave between the two images.").Style(s.FontSize(13), s.Opacity(0.7))

		ui.Column().Style(s.Width(420), s.Gap(8), s.Align(s.Stretch)).Children(func() {
			ui.Textf("Duration %.0f ms", duration)
			ui.Slider(duration, 100, 4000).Label("Duration (ms)")
			ui.Textf("Shock strength %.2f", strength)
			ui.Slider(strength, 0, 1.5).Label("Shock strength")
			ui.Textf("Lensing spread %.2f", spread)
			ui.Slider(spread, 0, 1.5).Label("Lensing spread")
			ui.Textf("Speed %.2f", speed)
			ui.Slider(speed, 0, 4).Label("Speed")
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Shockwave",
			Width:   700,
			Height:  860,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
