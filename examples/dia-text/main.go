// Command dia-text shows Dia Text with a control for its props.
//
//	go run ./examples/dia-text
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/diatext"
)

func demo() {
	text := ui.NewSignal("beautiful.")
	text2 := ui.NewSignal("effortless.")
	text3 := ui.NewSignal("memorable.")
	duration := ui.NewSignal(1500.0)
	delay := ui.NewSignal(0.0)
	loop := ui.NewSignal(true)
	loopDelay := ui.NewSignal(900.0)
	bandRatio := ui.NewSignal(0.7)
	autoPlay := ui.NewSignal(true)
	fontSize := ui.NewSignal(48.0)
	speed := ui.NewSignal(1.0)
	paused := ui.NewSignal(false)
	baseColor := ui.NewSignal("#f6f3ec")
	color0 := ui.NewSignal("#c679c4")
	color1 := ui.NewSignal("#fa3d1d")
	color2 := ui.NewSignal("#ffb005")
	color3 := ui.NewSignal("#e1e1fe")
	color4 := ui.NewSignal("#0358f7")

	preset := func(label, hex string) {
		ui.Button(label).OnClick(func() { baseColor.Set(hex) })
	}
	palette := func(label string, colors [5]string) {
		ui.Button(label).OnClick(func() {
			color0.Set(colors[0])
			color1.Set(colors[1])
			color2.Set(colors[2])
			color3.Set(colors[3])
			color4.Set(colors[4])
		})
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(24), s.Gap(14), s.Align(s.Center),
	).Children(func() {
		ui.Box().Style(
			s.Width(620), s.Height(160),
			s.Radius(16), s.Padding(16),
			s.Background(s.RGBA(17, 17, 17, 1)),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			diatext.DiaTextFunc(func() diatext.Props {
				p := diatext.DefaultProps()
				p.Text = text.Peek()
				p.Text2 = text2.Peek()
				p.Text3 = text3.Peek()
				p.Color0 = color0.Peek()
				p.Color1 = color1.Peek()
				p.Color2 = color2.Peek()
				p.Color3 = color3.Peek()
				p.Color4 = color4.Peek()
				p.BaseColor = baseColor.Peek()
				p.Duration = duration.Peek()
				p.Delay = delay.Peek()
				p.Loop = loop.Peek()
				p.LoopDelay = loopDelay.Peek()
				p.BandRatio = bandRatio.Peek()
				p.AutoPlay = autoPlay.Peek()
				p.FontSize = fontSize.Peek()
				p.Speed = speed.Peek()
				p.Paused = paused.Peek()
				return p
			})
		})

		ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
			palette("Default", [5]string{"#c679c4", "#fa3d1d", "#ffb005", "#e1e1fe", "#0358f7"})
			palette("Sunset", [5]string{"#ff7a18", "#ff3d77", "#ffb005", "#ffe29a", "#7a2cff"})
			palette("Ocean", [5]string{"#00c2ff", "#0358f7", "#7b61ff", "#b8f2ff", "#0a7f6b"})
			palette("Mono", [5]string{"#ffffff", "#bdbdbd", "#8a8a8a", "#e8e8e8", "#5c5c5c"})
		})
		ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
			preset("Paper", "#f6f3ec")
			preset("Ink", "#111111")
			preset("Butter", "#ffc21a")
			preset("Sky", "#2e8bff")
		})

		ui.Column().Style(s.Width(460), s.Gap(6), s.Align(s.Stretch)).Children(func() {
			ui.Text("Text")
			ui.TextInput(text).Label("Text")
			ui.Text("Text 2")
			ui.TextInput(text2).Label("Text 2")
			ui.Text("Text 3")
			ui.TextInput(text3).Label("Text 3")
			ui.Textf("Duration %.0f ms", duration)
			ui.Slider(duration, 200, 5000).Label("Duration")
			ui.Textf("Delay %.0f ms", delay)
			ui.Slider(delay, 0, 2000).Label("Delay")
			ui.Textf("Loop delay %.0f ms", loopDelay)
			ui.Slider(loopDelay, 0, 2000).Label("Loop delay")
			ui.Textf("Band ratio %.2f", bandRatio)
			ui.Slider(bandRatio, 0.05, 1).Label("Band ratio")
			ui.Textf("Font size %.0f", fontSize)
			ui.Slider(fontSize, 16, 96).Label("Font size")
			ui.Textf("Speed %.2f", speed)
			ui.Slider(speed, 0, 4).Label("Speed")
			ui.Checkbox(loop, "Loop")
			ui.Checkbox(autoPlay, "Auto play")
			ui.Checkbox(paused, "Paused")
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Dia Text",
			Width:   760,
			Height:  900,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
