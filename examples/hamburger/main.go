// Command hamburger shows Hamburger with a control for its props.
//
//	go run ./examples/hamburger
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/hamburger"
)

func demo() {
	progress := ui.NewSignal(0.0)
	color := ui.NewSignal("#f6f3ec")
	strokeWidth := ui.NewSignal(0.0)
	lineWidth := ui.NewSignal(0.0)
	lineGap := ui.NewSignal(0.0)
	speed := ui.NewSignal(1.0)
	paused := ui.NewSignal(false)

	swatch := func(name, hex string) {
		ui.Button(name).OnClick(func() { color.Set(hex) })
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(24), s.Gap(16), s.Align(s.Center),
	).Children(func() {
		ui.Box().Style(
			s.Width(360), s.Height(160),
			s.Radius(16),
			s.Background(s.RGBA(11, 13, 20, 1)),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			hamburger.HamburgerFunc(func() hamburger.Props {
				p := hamburger.DefaultProps()
				p.Progress = progress.Peek()
				p.Color = color.Peek()
				p.StrokeWidth = float32(strokeWidth.Peek())
				p.LineWidth = float32(lineWidth.Peek())
				p.LineGap = float32(lineGap.Peek())
				p.Speed = speed.Peek()
				p.Paused = paused.Peek()
				return p
			}, hamburger.Options{OnPress: func(open bool) {
				if open {
					progress.Set(1)
				} else {
					progress.Set(0)
				}
			}})
		})

		ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
			swatch("Paper", "#f6f3ec")
			swatch("Butter", "#FFC21A")
			swatch("Sky", "#2E8BFF")
			swatch("Ink", "#0b0d14")
		})

		ui.Column().Style(s.Width(360), s.Gap(5), s.Align(s.Stretch)).Children(func() {
			ui.Textf("Progress %.2f", progress)
			ui.Slider(progress, 0, 1).Label("Progress")
			ui.Text("Stroke width (0 is auto)")
			ui.Slider(strokeWidth, 0, 12).Label("Stroke width")
			ui.Text("Line width (0 is auto)")
			ui.Slider(lineWidth, 0, 120).Label("Line width")
			ui.Text("Line gap (0 is auto)")
			ui.Slider(lineGap, 0, 50).Label("Line gap")
			ui.Textf("Speed %.2f", speed)
			ui.Slider(speed, 0, 4).Label("Speed")
			ui.Checkbox(paused, "Paused")
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Hamburger",
			Width:   640,
			Height:  640,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
