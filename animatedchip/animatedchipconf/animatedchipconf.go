// Package animatedchipconf holds the pure-Go parts of Animated Chip: its
// props, defaults and clamping. It does not import MyGo, so `go test` runs it
// anywhere.
package animatedchipconf

import (
	"math"

	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Fixed sizes from reacticx's animated-chip/const.ts.
const (
	ChipHeight = 50.0
	Collapsed  = 54.0 // padding 15 each side + icon 24
	IconSize   = 24.0
	LabelGap   = 8.0
	LabelShift = 12.0
)

// Props mirrors the props of reacticx's AnimatedChip group. reacticx uses
// compound child components (Item, Icon, Label); here up to four chips are
// Label0 to Label3, with an empty label skipped.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look.
type Props struct {
	Label0        string  // first chip's label
	Label1        string  // second chip's label; empty skips it
	Label2        string  // third chip's label
	Label3        string  // fourth chip's label
	Selected      float64 // selected chip index, 0 to 3
	ActiveColor   string  // chip background when selected
	InactiveColor string  // chip background when not selected
	LabelColor    string  // icon and label colour
	Gap           float64 // space between chips in DIPs, 0 to 40
	Speed         float64 // animation speed multiplier, 0 to 10
	Paused        bool    // freezes the expand animation
}

// Defaults returns reacticx's default look.
func Defaults() Props {
	return Props{
		Label0:        "Home",
		Label1:        "Search",
		Label2:        "Profile",
		ActiveColor:   "#ffffff",
		InactiveColor: "#1a1a1a",
		LabelColor:    "#ffffff",
		Gap:           8,
		Speed:         1,
	}
}

// Normalize returns p with every field inside its valid range.
func Normalize(p Props) Props {
	d := Defaults()
	if p.Label0 == "" && p.Label1 == "" && p.Label2 == "" && p.Label3 == "" {
		p.Label0, p.Label1, p.Label2 = d.Label0, d.Label1, d.Label2
	}
	if _, err := kit.ParseHex(p.ActiveColor); err != nil {
		p.ActiveColor = d.ActiveColor
	}
	if _, err := kit.ParseHex(p.InactiveColor); err != nil {
		p.InactiveColor = d.InactiveColor
	}
	if _, err := kit.ParseHex(p.LabelColor); err != nil {
		p.LabelColor = d.LabelColor
	}
	p.Selected = kit.Clamp(p.Selected, 0, 3)
	p.Gap = kit.Clamp(p.Gap, 0, 40)
	p.Speed = kit.Clamp(p.Speed, 0, 10)
	return p
}

// Labels is the non-empty chip labels in order.
func Labels(p Props) []string {
	out := make([]string, 0, 4)
	for _, s := range []string{p.Label0, p.Label1, p.Label2, p.Label3} {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

// SelectedIndex is the selected chip, clamped to the labels there are.
func SelectedIndex(p Props) int {
	n := len(Labels(p))
	if n == 0 {
		return 0
	}
	i := int(math.Round(p.Selected))
	if i < 0 {
		i = 0
	}
	if i >= n {
		i = n - 1
	}
	return i
}

// Width is a chip's width at progress: collapsed, or expanded to show its
// label.
func Width(progress, labelWidth float64) float64 {
	return Collapsed + (LabelGap+labelWidth)*kit.Clamp(progress, 0, 1)
}

// LabelAlpha is the label's opacity at progress, fading in from 0.35.
func LabelAlpha(progress float64) float64 {
	return kit.Clamp((kit.Clamp(progress, 0, 1)-0.35)/0.65, 0, 1)
}

// LabelOffset is the label's horizontal travel at progress, from -12 to 0.
func LabelOffset(progress float64) float64 {
	return -LabelShift * (1 - kit.Clamp(progress, 0, 1))
}
