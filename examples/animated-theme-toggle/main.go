// Command animated-theme-toggle shows Animated Theme Toggle with a control
// for its props.
//
//	go run ./examples/animated-theme-toggle
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/themedtoggle"
)

func demo() {
	dark := ui.NewSignal(false)
	size := ui.NewSignal(96.0)
	duration := ui.NewSignal(700.0)
	color := ui.NewSignal("#f6f3ec")
	strokeWidth := ui.NewSignal(2.0)
	speed := ui.NewSignal(1.0)
	paused := ui.NewSignal(false)

	swatch := func(label, hex string) {
		ui.Button(label).OnClick(func() { color.Set(hex) })
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(24), s.Gap(16), s.Align(s.Center),
	).Children(func() {
		ui.Box().Style(
			s.Width(360), s.Height(200),
			s.Radius(16),
			s.Background(s.RGBA(17, 17, 19, 1)),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			themedtoggle.ThemeToggleFunc(func() themedtoggle.Props {
				p := themedtoggle.DefaultProps()
				p.IsDark = dark.Peek()
				p.Size = float32(size.Peek())
				p.Duration = duration.Peek()
				p.Color = color.Peek()
				p.StrokeWidth = strokeWidth.Peek()
				p.Speed = speed.Peek()
				p.Paused = paused.Peek()
				return p
			}, themedtoggle.Options{OnToggle: func(isDark bool) { dark.Set(isDark) }})
		})

		ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
			swatch("Paper", "#f6f3ec")
			swatch("Butter", "#ffc21a")
			swatch("Sky", "#2e8bff")
			swatch("Ink", "#111111")
		})

		ui.Column().Style(s.Width(360), s.Gap(6), s.Align(s.Stretch)).Children(func() {
			ui.Textf("Size %.0f", size)
			ui.Slider(size, 24, 160).Label("Size")
			ui.Textf("Duration %.0f ms", duration)
			ui.Slider(duration, 100, 3000).Label("Duration")
			ui.Textf("Stroke %.1f", strokeWidth)
			ui.Slider(strokeWidth, 0.5, 6).Label("Stroke width")
			ui.Textf("Speed %.2f", speed)
			ui.Slider(speed, 0, 4).Label("Speed")
			ui.Checkbox(dark, "Dark")
			ui.Checkbox(paused, "Paused")
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Animated Theme Toggle",
			Width:   640,
			Height:  640,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
