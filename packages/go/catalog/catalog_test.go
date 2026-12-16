package catalog

import (
	"compress/flate"
	"encoding/json"
	"encoding/xml"
	"os"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
)

func TestSamples(t *testing.T) {
	for _, style := range []Style{Line, Duotone, Layered} {
		start := time.Now()
		for _, name := range []string{"folder", "copy", "camera", "heart"} {
			i, e := New(style, name, Options{})
			if e != nil {
				t.Fatal(e)
			}
			s, e := i.FrameAt(120 * time.Millisecond)
			if e != nil || s == i.SVG() {
				t.Fatal(style, name, e)
			}
			if strings.Contains(s, "var(") || strings.Contains(s, "NaN") {
				t.Fatal(s)
			}
			if e = xml.Unmarshal([]byte(s), new(struct{})); e != nil {
				t.Fatal(e)
			}
		}
		t.Log(style, time.Since(start))
	}
}

func TestAll(t *testing.T) {
	if testing.Short() {
		t.Skip("full catalog")
	}
	for _, style := range []Style{Line, Duotone, Layered} {
		names := Names(style)
		count, toggles, loops := 0, 0, 0
		for _, name := range names {
			icon, err := New(style, name, Options{})
			if err != nil {
				t.Error(err)
				continue
			}
			if icon.Toggle() {
				toggles++
			}
			if icon.Loops() {
				loops++
			}
			if icon.Duration() <= 0 {
				t.Error(style, name, "invalid duration")
				continue
			}
			changed := false
			for _, at := range []time.Duration{-1, icon.EnterDuration() / 3, icon.Duration() * 4 / 5} {
				frame, e := icon.FrameAt(at)
				if e != nil {
					t.Error(style, name, e)
					break
				}
				if strings.Contains(frame, "NaN") || strings.Contains(frame, "undefined") || strings.Contains(frame, "__K__") || strings.Contains(frame, "var(") {
					t.Error(style, name, "unresolved values")
					break
				}
				if e = xml.Unmarshal([]byte(frame), new(struct{})); e != nil {
					t.Error(style, name, e)
					break
				}
				if frame != icon.SVG() {
					changed = true
				}
			}
			if changed {
				count++
			} else {
				// Some icons finish their gesture early, e.g. the skull's jaw.
				for ms := 17 * time.Millisecond; ms < icon.Duration(); ms += 17 * time.Millisecond {
					f, err := icon.FrameAt(ms)
					if err != nil {
						t.Error(style, name, err)
						break
					}
					if f != icon.SVG() {
						count++
						break
					}
				}
			}
		}
		if count != len(names) || count == 0 {
			t.Errorf("%s: %d changed of %d", style, count, len(names))
		}
		t.Log(style, len(names), count, toggles, loops)
	}
}

func TestSeek(t *testing.T) {
	for _, s := range []Style{Line, Duotone, Layered} {
		i, err := New(s, "folder", Options{})
		if err != nil {
			t.Fatal(err)
		}
		first, err := i.FrameAt(123 * time.Millisecond)
		if err != nil {
			t.Fatal(err)
		}
		for _, at := range []time.Duration{i.Duration() - 100*time.Millisecond, i.Duration() / 2, 0} {
			if _, err = i.FrameAt(at); err != nil {
				t.Fatal(err)
			}
			got, e := i.FrameAt(123 * time.Millisecond)
			if e != nil || got != first {
				t.Fatal("seek", s, at, e)
			}
		}
		if p, e := i.Progress(.5); e != nil || p == i.SVG() {
			t.Fatal(s, e)
		}
	}
	i, err := New(Layered, "bookmark", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !i.Toggle() {
		t.Fatal("bookmark should toggle")
	}
	a, e := i.ToggleAt(i.Duration())
	if e != nil || a == i.SVG() {
		t.Fatal("toggle", e)
	}
	for _, variant := range []string{"outline", "line-duo", "fill", "solid-tint"} {
		i, e := New(Line, "camera", Options{Variant: variant, Stroke: 1.5, Color: "#FFEEDD"})
		if e != nil || !strings.Contains(i.SVG(), "#FFEEDD") {
			t.Fatal(variant, e)
		}
	}
}

func TestInvalid(t *testing.T) {
	for _, o := range []Options{{Variant: "invalid"}, {Color: "red"}, {Size: -1}, {Stroke: -1}} {
		if _, e := New(Line, "copy", o); e == nil {
			t.Fatal(o)
		}
	}
	if _, e := New(Duotone, "missing", Options{}); e == nil {
		t.Fatal("missing icon")
	}
}

func BenchmarkFrame(b *testing.B) {
	for _, style := range []Style{Line, Duotone, Layered} {
		i, e := New(style, "folder", Options{})
		if e != nil {
			b.Fatal(e)
		}
		b.Run(string(style), func(b *testing.B) {
			for n := 0; n < b.N; n++ {
				if _, e := i.FrameAt(time.Duration(n%400) * time.Millisecond); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}

func TestSwiftNames(t *testing.T) {
	if os.Getenv("KUBAI_REFERENCE") == "" {
		t.Skip("requires npm run build")
	}
	for _, style := range []Style{Layered, Duotone, Line} {
		file, e := os.Open("../../swift/Sources/KubaiIcons/Resources/" + string(style) + ".json.deflate")
		if e != nil {
			t.Fatal(e)
		}
		r := flate.NewReader(file)
		var icons []struct{ Name string }
		e = json.NewDecoder(r).Decode(&icons)
		r.Close()
		file.Close()
		if e != nil {
			t.Fatal(e)
		}
		var names []string
		for _, i := range icons {
			names = append(names, i.Name)
		}
		sort.Strings(names)
		if !slices.Equal(names, Names(style)) {
			t.Error(style, "name mismatch")
		}
	}
}

func TestConcurrentFrames(t *testing.T) {
	for _, s := range []Style{Line, Duotone, Layered} {
		i, e := New(s, "camera", Options{})
		if e != nil {
			t.Fatal(e)
		}
		for _, at := range []time.Duration{50 * time.Millisecond, 350 * time.Millisecond, i.Duration() - 50*time.Millisecond} {
			want, e := i.FrameAt(at)
			if e != nil {
				t.Fatal(e)
			}
			t.Run(string(s)+at.String(), func(t *testing.T) {
				t.Parallel()
				for n := 0; n < 5; n++ {
					if got, e := i.FrameAt(at); e != nil || got != want {
						t.Fatal("frame drift", e)
					}
				}
			})
		}
	}
}

func TestPlayer(t *testing.T) {
	for _, s := range []Style{Line, Duotone, Layered} {
		p, e := NewPlayer(s, "folder", Options{})
		if e != nil {
			t.Fatal(e)
		}
		at := func(ms int, on bool) (string, bool) {
			svg, more, e := p.Update(time.Duration(ms)*time.Millisecond, on)
			if e != nil {
				t.Fatal(e)
			}
			return svg, more
		}
		idle, more := at(0, false)
		if more {
			t.Fatal("idle", s)
		}
		_, more = at(10, true)
		if !more {
			t.Fatal("entry", s)
		}
		in, more := at(105, true)
		if !more || idle == in {
			t.Fatal("still", s)
		}
		out, more := at(105, false)
		if !more || in != out {
			t.Fatal("jump on reversal", s)
		}
		_, more = at(2000, false)
		if more {
			t.Fatal("did not stop", s)
		}
		if _, _, e = p.Update(0, true); e == nil {
			t.Fatal("clock regression")
		}
	}
}
