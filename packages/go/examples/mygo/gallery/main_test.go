package main

import (
	"bytes"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/kubai087/kubai-icons/packages/go/catalog"
)

func TestGallery(t *testing.T) {
	for _, style := range styles {
		for _, name := range names {
			i, err := catalog.New(style, name, catalog.Options{Color: "#4879ED", Size: 36})
			if err != nil {
				t.Fatal(err)
			}
			render := func(frame string) []byte {
				doc := ui.MustParseSVG([]byte(frame))
				return doc.Image(72, 72, color.Black).Pix
			}
			idle := render(i.SVG())
			if bytes.Equal(idle, make([]byte, len(idle))) {
				t.Fatal(style, name, "blank")
			}
			changed := false
			for _, ms := range []int{45, 130, 275} {
				s, err := i.FrameAt(time.Duration(ms) * time.Millisecond)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(idle, render(s)) {
					changed = true
				}
			}
			if !changed {
				t.Error(style, name, "unchanged")
			}
		}
	}
}
