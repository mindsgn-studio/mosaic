// Command curved-marquee shows Curved Marquee with a control for its props.
//
//	go run ./examples/curved-marquee
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/curvedmarquee"
)

func demo() {
	text := ui.NewSignal("⟣ REACTICX ⟢ 🤍")
	speed := ui.NewSignal(500.0)
	curve := ui.NewSignal(-500.0)
	direction := ui.NewSignal("left")
	textColor := ui.NewSignal("#ffffff")
	fontSize := ui.NewSignal(100.0)
	copies := ui.NewSignal(50.0)
	paused := ui.NewSignal(false)

	preset := func(label, hex string) {
		ui.Button(label).OnClick(func() { textColor.Set(hex) })
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(24), s.Gap(14), s.Align(s.Center),
	).Children(func() {
		ui.Box().Style(
			s.Width(620), s.Height(curvedmarquee.Height),
			s.Radius(16), s.Overflow(s.Clip),
			s.Background(s.RGBA(17, 17, 17, 1)),
		).Children(func() {
			curvedmarquee.CurvedMarqueeFunc(func() curvedmarquee.Props {
				p := curvedmarquee.DefaultProps()
				p.Text = text.Peek()
				p.Speed = speed.Peek()
				p.Curve = curve.Peek()
				p.Direction = direction.Peek()
				p.TextColor = textColor.Peek()
				p.FontSize = fontSize.Peek()
				p.Copies = copies.Peek()
				p.Paused = paused.Peek()
				return p
			})
		})

		ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
			ui.Button("Left").OnClick(func() { direction.Set("left") })
			ui.Button("Right").OnClick(func() { direction.Set("right") })
			preset("White", "#ffffff")
			preset("Butter", "#ffc21a")
			preset("Sky", "#2e8bff")
			preset("Sage", "#2fb48c")
			preset("Lilac", "#b57bff")
			ui.Button("Pause / resume").OnClick(func() {
				paused.Update(func(v bool) bool { return !v })
			})
		})

		ui.Column().Style(s.Width(460), s.Gap(6), s.Align(s.Stretch)).Children(func() {
			ui.Text("Text")
			ui.TextInput(text).Label("Text")
			ui.Textf("Speed %.0f", speed)
			ui.Slider(speed, 0, 1500).Label("Speed")
			ui.Textf("Curve %.0f", curve)
			ui.Slider(curve, -1000, 1000).Label("Curve")
			ui.Textf("Font size %.0f", fontSize)
			ui.Slider(fontSize, 20, 160).Label("Font size")
			ui.Textf("Copies %.0f", copies)
			ui.Slider(copies, 1, 100).Label("Copies")
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Curved Marquee",
			Width:   760,
			Height:  760,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
