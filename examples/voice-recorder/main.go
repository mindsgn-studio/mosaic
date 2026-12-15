// Command voice-recorder shows the Voice Recorder with the simulated source.
//
//	go run ./examples/voice-recorder
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/audio"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/voicerecorder"
	"github.com/mindsgn-studio/mosaic/voicerecorder/voicerecorderconf"
)

func demo() {
	status := ui.NewSignal("Hold the mic to record, slide to cancel, slide up to lock.")
	last := ui.NewSignal("")

	// play sounds a sent take, the WAV the recorder wrote.
	play := func(path string) {
		data, err := os.ReadFile(path)
		if err != nil {
			return
		}
		snd, err := audio.DecodeSound(data)
		if err != nil {
			return
		}
		snd.Play()
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(24), s.Gap(16),
	).Children(func() {
		ui.Text("Voice Recorder").Style(s.FontSize(26), s.FontWeight(s.Bold))
		ui.Text("The simulated source records a speech-like tone, so no microphone is needed.").
			Style(s.FontSize(13), s.Opacity(0.7))

		ui.Text(status).Style(s.FontSize(14))
		ui.Text(last).Style(s.FontSize(13), s.Opacity(0.7))

		ui.Box().Style(
			s.Width(s.Fill), s.Grow(1),
			s.Background(s.Palette.Surface),
			s.Radius(16), s.Padding(16),
			s.Justify(s.End),
		).Children(func() {
			voicerecorder.VoiceRecorder(voicerecorder.DefaultProps(), voicerecorder.Options{
				Source: voicerecorder.Simulated{},
				OnSend: func(rec voicerecorder.Recording) {
					status.Set(fmt.Sprintf("Sent %s, %d waveform samples.", voicerecorderconf.FormatTime(rec.Duration), len(rec.Samples)))
					last.Set(filepath.Base(rec.Path))
					play(rec.Path)
				},
				OnCancel: func() {
					status.Set("Take discarded.")
					last.Set("")
				},
			})
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Voice Recorder",
			Width:   720,
			Height:  420,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
