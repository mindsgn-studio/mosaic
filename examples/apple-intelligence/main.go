// Command apple-intelligence shows Apple Intelligence with a control for its
// props.
//
//	go run ./examples/apple-intelligence
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/appleintelligence"
)

func demo() {
	speed := ui.NewSignal(1.0)
	intensity := ui.NewSignal(1.0)
	waveStrength := ui.NewSignal(0.3)
	noiseStrength := ui.NewSignal(0.6)
	glowSpeed := ui.NewSignal(0.15)
	shimmerAmount := ui.NewSignal(0.3)
	borderRadius := ui.NewSignal(44.0)
	paused := ui.NewSignal(false)
	colors := ui.NewSignal([3]string{"", "", ""})

	palette := func(label, a, b, c string) {
		ui.Button(label).OnClick(func() { colors.Set([3]string{a, b, c}) })
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Align(s.Center), s.Justify(s.Center), s.Gap(16),
	).Children(func() {
		appleintelligence.AppleIntelligenceFunc(func() appleintelligence.Props {
			p := appleintelligence.DefaultProps()
			p.Width, p.Height = 420, 250
			p.Speed = speed.Peek()
			p.Intensity = intensity.Peek()
			p.WaveStrength = waveStrength.Peek()
			p.NoiseStrength = noiseStrength.Peek()
			p.GlowSpeed = glowSpeed.Peek()
			p.ShimmerAmount = shimmerAmount.Peek()
			p.BorderRadius = borderRadius.Peek()
			p.Paused = paused.Peek()
			c := colors.Peek()
			p.Color0, p.Color1, p.Color2 = c[0], c[1], c[2]
			return p
		})

		ui.Row().Style(s.Gap(6)).Children(func() {
			palette("Rainbow", "", "", "")
			palette("Sunset", "#ff9500", "#ff2d55", "#af52de")
			palette("Ocean", "#00c6ff", "#0a84ff", "#5e5ce6")
			palette("Mint", "#30d158", "#00c6ff", "#0a84ff")
		})

		ui.Column().Style(s.Width(420), s.Gap(8), s.Align(s.Stretch)).Children(func() {
			ui.Textf("Intensity %.2f", intensity)
			ui.Slider(intensity, 0, 1).Label("Intensity")
			ui.Textf("Wave strength %.2f", waveStrength)
			ui.Slider(waveStrength, 0, 2).Label("Wave strength")
			ui.Textf("Noise strength %.2f", noiseStrength)
			ui.Slider(noiseStrength, 0, 2).Label("Noise strength")
			ui.Textf("Glow speed %.2f", glowSpeed)
			ui.Slider(glowSpeed, 0, 1).Label("Glow speed")
			ui.Textf("Shimmer amount %.2f", shimmerAmount)
			ui.Slider(shimmerAmount, 0, 1).Label("Shimmer amount")
			ui.Textf("Border radius %.0f", borderRadius)
			ui.Slider(borderRadius, 8, 120).Label("Border radius")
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
			Title:   "Apple Intelligence",
			Width:   760,
			Height:  860,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
