package kubai

import (
	"encoding/json"
	"io"
	"math"
	"os"

	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestLayeredPlayback(t *testing.T) {
	if Abacus().binding.newPlayer == nil {
		t.Fatal("missing motion program")
	}
	for _, makeIcon := range []func() *Icon{Search, Bell, Heart, Copy, Bookmark, Wifi, WifiOff, BellPlus, Camera, Folder, Shuffle} {
		ic := makeIcon()
		t.Run(ic.Name(), func(t *testing.T) {
			if ic != makeIcon() || ic.binding.newPlayer == nil {
				t.Fatal("constructor")
			}
			var a, b playback
			now := time.Unix(5, 0)
			a.input(ic, now, false, false, false)
			b.input(ic, now, false, false, false)
			rest := a.frame(now)
			a.input(ic, now, true, ic.tap, false)
			now = now.Add(127 * time.Millisecond)
			mid := a.frame(now)
			if mid == rest || b.frame(now) != rest {
				t.Fatal("stuck or leaked state")
			}
			a.input(ic, now, false, false, false)
			if a.frame(now) != mid {
				t.Fatal("jump on leave")
			}
			now = now.Add(time.Millisecond * 55)
			back := a.frame(now)
			a.input(ic, now, true, ic.tap, false)
			if a.frame(now) != back {
				t.Fatal("jump on reentry")
			}
			end := a.frame(now.Add(time.Second))
			b.input(ic, now, true, ic.tap, true)
			if b.frame(now) != end || b.running || a.running {
				t.Fatal("reduced motion endpoint")
			}
			for _, raw := range []string{rest, mid, back, end} {
				for _, opt := range []Options{{}, {Variant: Soft, SemanticBadge: true}} {
					markup := ic.paint(opt).fill(raw)
					if strings.ContainsAny(markup, "@{}") {
						t.Fatal("placeholder")
					}
					ui.MustParseSVG([]byte(svgHead+whole(markup)+"</svg>")).Image(72, 72, nil)
					parseLayers(markup)
				}
			}
		})
	}
}

func BenchmarkLayered(b *testing.B) {
	var a playback
	now := time.Unix(0, 0)
	a.input(Search(), now, false, false, false)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if i%20 == 0 {
			a.input(Search(), now, i%40 == 0, false, false)
		}
		now = now.Add(16 * time.Millisecond)
		a.frame(now)
	}
}

// Set MOVO_TRACE to the toolkit projection produced by --motion-web.
// Compare the geometry inserted into the native layers, before rasterization.
func TestLayeredWeb(t *testing.T) {
	icons := map[string]*Icon{}
	for _, ic := range []*Icon{Search(), Bell(), Heart(), Copy(), Bookmark(), Wifi(), WifiOff(), BellPlus(), Camera(), Folder(), Shuffle()} {
		icons[ic.Name()] = ic
	}
	replayWeb(t, icons, func(got, want string) bool { return got == want })
}

func replayWeb(t *testing.T, icons map[string]*Icon, equal func(string, string) bool) {
	path := os.Getenv("MOVO_TRACE")
	if path == "" {
		t.Skip("requires independent Web capture")
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	seen := map[string]int{}
	var player playback
	var hover, active bool
	var frames int
	start := time.Unix(0, 0)
	dec := json.NewDecoder(f)
	for {
		var row struct {
			N, S, Kind, Markup string
			K                  int
			T                  float64
			On                 bool
		}
		if err := dec.Decode(&row); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		ic := icons[row.N]
		if ic == nil {
			continue
		}
		now := start.Add(time.Duration(math.Round(row.T * 1e6)))
		if row.K == 0 {
			player = playback{}
			hover, active = false, false
			player.input(ic, now, false, false, false)
		}
		got, want := player.sample(now, 460*time.Millisecond, nil), row.Markup
		if !equal(got, want) {
			i := 0
			for i < len(got) && i < len(want) && got[i] == want[i] {
				i++
			}
			t.Fatalf("%s %s frame %d at %v ms: got %q want %q", row.N, row.S, row.K, row.T, got[i:min(i+90, len(got))], want[i:min(i+90, len(want))])
		}
		switch row.Kind {
		case "hover":
			hover = row.On
		case "state":
			active = row.On
		case "":
		default:
			t.Fatal(row.Kind)
		}
		if row.Kind != "" {
			player.input(ic, now, hover, active, false)
		}
		seen[row.N]++
		frames++
	}
	if len(seen) != len(icons) {
		t.Fatal("incomplete trace", seen)
	}
	t.Log(frames, "frames", seen)
}

func TestLayeredHostClock(t *testing.T) {
	var p playback
	now := time.Unix(0, 0)
	p.input(Search(), now, false, false, false)
	p.input(Search(), now, true, false, false)
	invoked := false
	old := Motion
	t.Cleanup(func() { Motion = old })
	Motion.Duration = 200 * time.Millisecond
	Motion.Ease = func(u float32) float32 {
		invoked = true
		if u != .25 {
			t.Fatal(u)
		}
		return .5
	}
	got := p.frame(now.Add(50 * time.Millisecond))
	ref := Search().binding.newPlayer()
	ref.Begin(true, false)
	ref.SampleEased(.5)
	if !invoked || got != projectPose(Search().binding.layout, ref) || !p.running {
		t.Fatal("host easing")
	}
	p.frame(now.Add(200 * time.Millisecond))
	if p.running {
		t.Fatal("duration")
	}
}

// A deferred paint must not advance the pose that a reversal will snapshot.
func TestLayeredPaintBudget(t *testing.T) {
	NoBudget(t)
	budgetPerFrame = 0
	var view motionView
	ic := Camera()
	ic.mu.Lock()
	ic.bitmaps = nil
	ic.mu.Unlock()
	view.input(ic, time.Time{}, false, false, false)
	opts := Options{}
	draw := func() {
		ui.Render(func(c *ui.Context) {
			ui.Box(c).Size(48, 48).Draw(view.painter(ic.paint(opts), true))
		}, 64, 64, 1)
	}
	draw()
	if view.bitmap != nil || view.markup != "" {
		t.Fatal("rendered despite exhausted budget")
	}
	budgetPerFrame = time.Hour
	draw()
	if view.bitmap == nil || view.player != nil {
		t.Fatal("deferred view did not render")
	}
	last := view.bitmap
	view = motionView{}
	view.input(ic, time.Time{}, false, false, false)
	budgetPerFrame = 0
	draw()
	if view.bitmap != last {
		t.Fatal("rest bitmap was not shared on remount")
	}
	view.input(ic, time.Now(), true, false, false)
	budgetPerFrame = 0
	draw()
	if last != view.bitmap || !view.running {
		t.Fatal("lost visible frame while deferred")
	}
	view.inactive = true
	opts.Color = ui.Hex("#EC4899")
	draw()
	if view.bitmap == last || view.key.p != ic.paint(opts) {
		t.Fatal("inactive window retained a stale palette")
	}
}

func TestLayeredShiftedPath(t *testing.T) {
	var out strings.Builder
	writeShifted(&out, "M3 4H6V8A1 2 0 1 0 7 9H4Z", .5)
	if got := out.String(); got != "M3 4.5L6 4.5L6 8.5A1 2 0 1 0 7 9.5L4 9.5Z" {
		t.Fatal(got)
	}
}
