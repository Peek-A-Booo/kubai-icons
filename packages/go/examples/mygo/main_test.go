package main

import (
	"bytes"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/kubai087/kubai-icons/packages/go"
)

func TestProductSizes(t *testing.T) {
	for name, icon := range map[string]kubai.Icon{
		"copy": kubai.Copy(), "pin": kubai.Pin(), "save": kubai.Save(), "camera": kubai.Camera(),
		"settings": kubai.Settings(), "sparkles": kubai.Sparkles(), "check": kubai.Check(), "search": kubai.Search(),
	} {
		for _, size := range []int{12, 13, 24, 26} {
			for _, ink := range []color.RGBA{{0, 0, 0, 255}, {255, 255, 255, 255}} {
				render := func(svg string) []byte {
					doc := ui.MustParseSVG([]byte(svg))
					if u := doc.Unsupported(); len(u) != 0 {
						t.Fatal(name, u)
					}
					return doc.Image(size, size, ink).Pix
				}
				idle := render(icon.SVG())
				if bytes.Equal(idle, make([]byte, len(idle))) {
					t.Fatal(name, size, "blank")
				}
				changed := false
				for ms := time.Duration(0); ms < icon.Duration(); ms += time.Millisecond * 17 {
					pixels := render(icon.FrameAt(ms))
					if !bytes.Equal(pixels, idle) {
						changed = true
					}
					if name == "check" && ms == 0 && !bytes.Equal(pixels, make([]byte, len(idle))) {
						t.Fatal("check should start hidden")
					}
				}
				if !changed || !bytes.Equal(idle, render(icon.FrameAt(icon.Duration()))) {
					t.Fatal(name, size, "motion or reset")
				}
			}
		}
	}
}

func TestPlayback(t *testing.T) {
	icon := kubai.Copy()
	button := item{label: "Copy", icon: icon, idle: ui.MustParseSVG([]byte(icon.SVG()))}
	view := ui.NewTester(button.draw, 82, 84)
	view.Move(81, 83)
	view.Advance(time.Second)
	idle := bytes.Clone(view.Image().Pix)
	view.Move(40, 40)
	view.ClickAt(40, 40)
	view.Advance(170 * time.Millisecond)
	if bytes.Equal(idle, view.Image().Pix) {
		t.Fatal("no motion on click")
	}
	view.Advance(time.Second)
	if !bytes.Equal(idle, view.Image().Pix) {
		t.Fatal("did not reset")
	}
	view.Move(120, 120)
	view.Move(40, 40)
	view.Advance(170 * time.Millisecond)
	if bytes.Equal(idle, view.Image().Pix) {
		t.Fatal("no motion on hover")
	}
	view.Advance(time.Second)
	view.SetPreferences(ui.Preferences{ReduceMotion: true})
	view.ClickAt(40, 40)
	view.Advance(170 * time.Millisecond)
	if !bytes.Equal(idle, view.Image().Pix) {
		t.Fatal("unexpected motion with reduced motion")
	}
}
