package kubai

import (
	"encoding/json"
	"encoding/xml"
	"math"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestFrames(t *testing.T) {
	for name, makeIcon := range examples {
		icon := makeIcon()
		if icon.Duration() <= 0 || icon.FrameAt(icon.Duration()) != icon.SVG() || icon.FrameAt(100*time.Millisecond) == icon.SVG() {
			t.Fatal(name)
		}
		for ms := time.Duration(0); ms <= icon.Duration(); ms += time.Millisecond * 10 {
			frame := icon.FrameAt(ms)
			if err := xml.Unmarshal([]byte(frame), new(struct{})); err != nil || strings.ContainsAny(frame, "@") || strings.Contains(frame, "__K__") {
				t.Fatalf("%s %s: %v %s", name, ms, err, frame)
			}
		}
	}
}

func TestWebMotion(t *testing.T) {
	if os.Getenv("KUBAI_REFERENCE") == "" {
		t.Skip("set KUBAI_REFERENCE=1 after npm ci")
	}
	args := []string{"reference.mjs"}
	for name := range examples {
		args = append(args, name)
	}
	data, err := exec.Command("node", args...).Output()
	if err != nil {
		t.Fatal(err)
	}
	var refs map[string]struct {
		Duration int64
		Frames   map[int][]string
	}
	if err = json.Unmarshal(data, &refs); err != nil {
		t.Fatal(err)
	}
	attrs := regexp.MustCompile(`(?:transform|stroke-dasharray)="([^"]+)"`)
	for name, makeIcon := range examples {
		icon := makeIcon()
		ref := refs[name]
		if icon.Duration().Milliseconds() != ref.Duration || len(ref.Frames) == 0 {
			t.Fatal(name)
		}
		for ms, want := range ref.Frames {
			svg := icon.FrameAt(time.Duration(ms) * time.Millisecond)
			got := attrs.FindAllStringSubmatch(svg, -1)
			if icon.tracks[0].kind == "draw" {
				if ms == 0 && strings.Contains(svg, `stroke-opacity="0"`) {
					continue
				}
				if len(got) != 1 || len(want) != 1 {
					t.Fatal(name, ms)
				}
				dash, e := strconv.ParseFloat(strings.Fields(got[0][1])[0], 64)
				ratio, f := strconv.ParseFloat(strings.Fields(want[0])[0], 64)
				if e != nil || f != nil || math.Abs(dash/icon.tracks[0].length-ratio) > .0006 {
					t.Fatal(name, ms)
				}
				continue
			}
			if len(got) != len(want) {
				t.Fatalf("%s %d %v %v", name, ms, got, want)
			}
			for i, m := range got {
				if m[1] != want[i] {
					t.Fatalf("%s %d got %s want %s", name, ms, m[1], want[i])
				}
			}
		}
	}
}
