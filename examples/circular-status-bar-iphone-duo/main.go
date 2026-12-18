// Command circular-status-bar-iphone-duo shows Circular Status Bar iPhone Duo
// with a control for its props.
//
//	go run ./examples/circular-status-bar-iphone-duo
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/statusduo"
)

func demo() {
	size := ui.NewSignal(320.0)
	color := ui.NewSignal("#f6f3ec")
	speed := ui.NewSignal(1.0)
	loop := ui.NewSignal(true)
	loopDelay := ui.NewSignal(533.0)
	autoPlay := ui.NewSignal(true)
	reverse := ui.NewSignal(false)
	paused := ui.NewSignal(false)
	label := ui.NewSignal("Cellular signal and battery morph into a ring around Wi-Fi")
	ends := ui.NewSignal(0.0)

	swatch := func(name, hex string) {
		ui.Button(name).OnClick(func() { color.Set(hex) })
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(24), s.Gap(14), s.Align(s.Center),
	).Children(func() {
		ui.Box().Style(
			s.Width(520), s.Height(340),
			s.Radius(20),
			s.Background(s.RGBA(11, 13, 20, 1)),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			statusduo.StatusDuoFunc(func() statusduo.Props {
				p := statusduo.DefaultProps()
				p.Size = float32(size.Peek())
				p.Color = color.Peek()
				p.Speed = speed.Peek()
				p.Loop = loop.Peek()
				p.LoopDelay = loopDelay.Peek()
				p.AutoPlay = autoPlay.Peek()
				p.Reverse = reverse.Peek()
				p.AccessibilityLabel = label.Peek()
				p.Paused = paused.Peek()
				return p
			}, statusduo.Options{OnAnimationEnd: func() {
				ends.Update(func(v float64) float64 { return v + 1 })
			}})
		})

		ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
			swatch("Paper", "#f6f3ec")
			swatch("Sky", "#2e8bff")
			swatch("Butter", "#ffc21a")
			swatch("Rose", "#ff9fb8")
		})

		ui.Column().Style(s.Width(420), s.Gap(5), s.Align(s.Stretch)).Children(func() {
			ui.Text("Accessibility label")
			ui.TextInput(label).Label("Accessibility label")
			ui.Textf("Size %.0f", size)
			ui.Slider(size, 160, 420).Label("Size")
			ui.Textf("Speed %.2f", speed)
			ui.Slider(speed, 0, 4).Label("Speed")
			ui.Textf("Loop delay %.0f ms", loopDelay)
			ui.Slider(loopDelay, 0, 2000).Label("Loop delay")
			ui.Checkbox(loop, "Loop")
			ui.Checkbox(autoPlay, "Auto play")
			ui.Checkbox(reverse, "Reverse")
			ui.Checkbox(paused, "Paused")
			ui.Textf("Finished %.0f", ends)
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Circular Status Bar iPhone Duo",
			Width:   700,
			Height:  820,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
