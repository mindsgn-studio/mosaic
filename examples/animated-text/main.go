// Command animated-text shows Animated Text with a control for its props.
//
//	go run ./examples/animated-text
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/animatedtext"
)

func demo() {
	text := ui.NewSignal("Animated Text")
	fontSize := ui.NewSignal(48.0)
	delay := ui.NewSignal(40.0)
	enter := ui.NewSignal(350.0)
	exit := ui.NewSignal(250.0)
	blur := ui.NewSignal(12.0)
	enterY := ui.NewSignal(25.0)
	enterScale := ui.NewSignal(0.5)
	exitY := ui.NewSignal(-20.0)
	exitScale := ui.NewSignal(0.8)
	exitRotate := ui.NewSignal(-15.0)
	speed := ui.NewSignal(1.0)
	paused := ui.NewSignal(false)

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(24), s.Gap(14), s.Align(s.Center),
	).Children(func() {
		ui.Box().Style(
			s.Width(560), s.Height(150),
			s.Radius(14), s.Padding(16),
			s.Background(s.RGBA(17, 17, 17, 1)),
		).Children(func() {
			animatedtext.AnimatedTextFunc(func() animatedtext.Props {
				p := animatedtext.DefaultProps()
				p.Text = text.Peek()
				p.FontSize = fontSize.Peek()
				p.Color = "#ffffff"
				p.CharacterDelay = delay.Peek()
				p.EnterDuration = enter.Peek()
				p.ExitDuration = exit.Peek()
				p.MaxBlur = blur.Peek()
				p.EnterTranslateY = enterY.Peek()
				p.EnterScale = enterScale.Peek()
				p.ExitTranslateY = exitY.Peek()
				p.ExitScale = exitScale.Peek()
				p.ExitRotate = exitRotate.Peek()
				p.Speed = speed.Peek()
				p.Paused = paused.Peek()
				return p
			})
		})

		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Button("Short text").OnClick(func() { text.Set("Hello!") })
			ui.Button("Long text").OnClick(func() { text.Set("Animated Text") })
			ui.Button("Pause / resume").OnClick(func() {
				paused.Update(func(v bool) bool { return !v })
			})
		})

		ui.Column().Style(s.Width(440), s.Gap(6), s.Align(s.Stretch)).Children(func() {
			ui.Text("Text")
			ui.TextInput(text).Label("Text")
			ui.Textf("Font size %.0f", fontSize)
			ui.Slider(fontSize, 16, 96).Label("Font size")
			ui.Textf("Character delay %.0f ms", delay)
			ui.Slider(delay, 0, 200).Label("Character delay")
			ui.Textf("Enter duration %.0f ms", enter)
			ui.Slider(enter, 50, 1200).Label("Enter duration")
			ui.Textf("Exit duration %.0f ms", exit)
			ui.Slider(exit, 50, 1200).Label("Exit duration")
			ui.Textf("Max blur %.0f", blur)
			ui.Slider(blur, 0, 32).Label("Max blur")
			ui.Textf("Enter Y %.0f", enterY)
			ui.Slider(enterY, -80, 80).Label("Enter Y")
			ui.Textf("Enter scale %.2f", enterScale)
			ui.Slider(enterScale, 0, 1.5).Label("Enter scale")
			ui.Textf("Exit Y %.0f", exitY)
			ui.Slider(exitY, -80, 80).Label("Exit Y")
			ui.Textf("Exit scale %.2f", exitScale)
			ui.Slider(exitScale, 0, 1.5).Label("Exit scale")
			ui.Textf("Exit rotate %.0f", exitRotate)
			ui.Slider(exitRotate, -90, 90).Label("Exit rotate")
			ui.Textf("Speed %.2f", speed)
			ui.Slider(speed, 0, 4).Label("Speed")
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Animated Text",
			Width:   720,
			Height:  860,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
