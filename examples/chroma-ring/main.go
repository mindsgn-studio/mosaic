// Command chroma-ring shows the Chroma Ring with a control for its props.
//
//	go run ./examples/chroma-ring
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/chromaring"
)

func demo() {
	// The state the controls set; the ring reads it for every frame.
	radius := ui.NewSignal(-1.0) // -1 follows half the height
	border := ui.NewSignal(2.0)
	speed := ui.NewSignal(1.0)
	paused := ui.NewSignal(false)

	base := ui.NewSignal("#333340")
	glow := ui.NewSignal("#c0c8e0")
	background := ui.NewSignal("#0a0a0a")

	preset := func(label, b, g, bg string) {
		ui.Button(label).OnClick(func() { base.Set(b); glow.Set(g); background.Set(bg) })
	}

	ui.Row().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Align(s.Center), s.Justify(s.SpaceEvenly),
	).Children(func() {

		chromaring.ChromaRingFunc(func() chromaring.Props {
			p := chromaring.DefaultProps()
			p.Width = 420 // read once, as the ring is built
			p.Height = 140
			p.BorderRadius = radius.Peek()
			p.BorderWidth = border.Peek()
			p.Speed = speed.Peek()
			p.Base = base.Peek()
			p.Glow = glow.Peek()
			p.Background = background.Peek()
			p.Paused = paused.Peek()
			return p
		}, func() {
			ui.Column().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Text("Chroma Ring").Style(s.FontSize(24), s.FontWeight(s.Bold))
				ui.Text("a ring around anything").Style(s.FontSize(13), s.Opacity(0.7))
			})
		})

		ui.Column().Style(s.Width(300), s.Gap(10), s.Align(s.Stretch)).Children(func() {
			ui.Text("Chroma Ring").Style(s.FontSize(22), s.FontWeight(s.Bold))

			ui.Row().Style(s.Gap(6)).Children(func() {
				preset("Steel", "#333340", "#c0c8e0", "#0a0a0a")
				preset("Ember", "#4a1d0f", "#ffb26b", "#140603")
				preset("Neon", "#231a45", "#7cf7ff", "#060512")
				preset("Rose", "#47101f", "#ff9ec4", "#14020a")
			})

			ui.Textf("Border radius %.0f (-1 is auto)", radius)
			ui.Slider(radius, -1, 70).Label("Border radius")

			ui.Textf("Border width %.0f", border)
			ui.Slider(border, 0, 20).Label("Border width")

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
			Title:   "Chroma Ring",
			Width:   1000,
			Height:  700,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
