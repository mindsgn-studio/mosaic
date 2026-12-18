// Command circular-text shows Circular Text with a control for its props.
//
//	go run ./examples/circular-text
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/circulartext"
)

func demo() {
	text := ui.NewSignal(" ✦ ⋆ REACTICX IS ✦ ⋆ AWESOME")
	spin := ui.NewSignal(20.0)
	effect := ui.NewSignal("speedUp")
	radius := ui.NewSignal(85.0)
	fontSize := ui.NewSignal(24.0)
	color := ui.NewSignal("#ffffff")
	speed := ui.NewSignal(1.0)
	paused := ui.NewSignal(false)

	preset := func(label, hex string) {
		ui.Button(label).OnClick(func() { color.Set(hex) })
	}
	effectButton := func(label, value string) {
		ui.Button(label).OnClick(func() { effect.Set(value) })
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(24), s.Gap(14), s.Align(s.Center),
	).Children(func() {
		ui.Box().Style(
			s.Width(360), s.Height(360),
			s.Radius(18),
			s.Background(s.RGBA(17, 17, 17, 1)),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			circulartext.CircularTextFunc(func() circulartext.Props {
				p := circulartext.DefaultProps()
				p.Text = text.Peek()
				p.SpinDuration = spin.Peek()
				p.PressEffect = effect.Peek()
				p.Radius = radius.Peek()
				p.FontSize = fontSize.Peek()
				p.Color = color.Peek()
				p.Speed = speed.Peek()
				p.Paused = paused.Peek()
				return p
			})
		})

		ui.Text("Press and hold the ring to see the press effect.").Style(s.FontSize(13), s.Opacity(0.7))

		ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
			effectButton("Speed up", "speedUp")
			effectButton("Slow down", "slowDown")
			effectButton("Pause", "pause")
			effectButton("Go bonkers", "goBonkers")
			effectButton("None", "none")
		})
		ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
			preset("White", "#ffffff")
			preset("Butter", "#ffc21a")
			preset("Sky", "#2e8bff")
			preset("Sage", "#2fb48c")
			preset("Lilac", "#b57bff")
		})

		ui.Column().Style(s.Width(440), s.Gap(6), s.Align(s.Stretch)).Children(func() {
			ui.Text("Text")
			ui.TextInput(text).Label("Text")
			ui.Textf("Spin duration %.0f s", spin)
			ui.Slider(spin, 2, 40).Label("Spin duration")
			ui.Textf("Radius %.0f", radius)
			ui.Slider(radius, 40, 160).Label("Radius")
			ui.Textf("Font size %.0f", fontSize)
			ui.Slider(fontSize, 10, 64).Label("Font size")
			ui.Textf("Speed %.2f", speed)
			ui.Slider(speed, 0, 4).Label("Speed")
			ui.Checkbox(paused, "Paused")
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Circular Text",
			Width:   720,
			Height:  860,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
