package unstableconf

import "testing"

func TestNormalizeKeepsDefaults(t *testing.T) {
	d := Defaults()
	if got := Normalize(d); got != d {
		t.Errorf("Normalize(Defaults()) = %+v, want %+v", got, d)
	}
}

func TestNormalizeClampsEveryNumber(t *testing.T) {
	p := Normalize(Props{
		Width: -5, Height: 99999, ColorShift: 999, Intensity: -2, Speed: 99,
	})
	d := Defaults()
	checks := []struct {
		name      string
		got, want float64
	}{
		{"Width", float64(p.Width), float64(d.Width)},
		{"Height", float64(p.Height), 4096},
		{"ColorShift", p.ColorShift, 360},
		{"Intensity", p.Intensity, 0},
		{"Speed", p.Speed, 10},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
}

func TestNormalizeResetsBadColours(t *testing.T) {
	d := Defaults()
	p := Normalize(Props{Background: "nope", Color1: "nope", Color2: "#fff", Color3: "also nope"})
	if p.Background != d.Background {
		t.Errorf("Background = %q, want %q", p.Background, d.Background)
	}
	if p.Color1 != d.Color1 || p.Color3 != d.Color3 {
		t.Errorf("bad orb colours not reset: %+v", p)
	}
	if p.Color2 != "#fff" {
		t.Errorf("good orb colour lost: %q", p.Color2)
	}
}

func TestColors(t *testing.T) {
	bg, c1, c2, c3 := Colors(Defaults())
	if bg != kitRGB(0, 0, 0) {
		t.Errorf("background = %v, want black", bg)
	}
	if c1 != kitRGB(0x9C, 0x43, 0xFE) || c2 != kitRGB(0x4C, 0xC2, 0xE9) || c3 != kitRGB(0x10, 0x14, 0x99) {
		t.Errorf("orb colours = %v %v %v", c1, c2, c3)
	}
}

// kitRGB is a kit.RGB from 0-255 components, for readable expected values.
func kitRGB(r, g, b uint8) [3]float32 {
	return [3]float32{float32(r) / 255, float32(g) / 255, float32(b) / 255}
}
