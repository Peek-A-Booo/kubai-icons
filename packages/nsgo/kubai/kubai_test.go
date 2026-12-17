package kubai_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/kubai087/kubai-icons/packages/nsgo/all"
	"github.com/kubai087/kubai-icons/packages/nsgo/kubai"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestEveryIconParses(t *testing.T) {
	if len(all.Entries) != kubai.Count {
		t.Fatalf("all.Entries has %d icons, Count says %d", len(all.Entries), kubai.Count)
	}
	seen := map[string]bool{}
	for _, e := range all.Entries {
		ic := e.Icon()
		if ic == nil || ic.Name() != e.Name || seen[e.Name] {
			t.Fatalf("%s: icon %v, listed before: %v", e.Name, ic, seen[e.Name])
		}
		seen[e.Name] = true
		for _, o := range []kubai.Options{{}, {Variant: kubai.Soft, Color: core.RGB(0xEC4899), SemanticBadge: true, Active: func() bool { return true }}} {
			for _, h := range []bool{false, true} {
				s := ic.SVG(o, h)
				if w, hh := s.Size(); w != 36 || hh != 36 {
					t.Fatalf("%s: SVG is %vx%v", e.Name, w, hh)
				}
			}
		}
	}
}

// Every pose along every track parses, on the way in and back, including between toggle states.
func TestEveryPoseParses(t *testing.T) {
	for _, e := range all.Entries {
		ic := e.Icon()
		for _, v := range []float64{0.13, 0.5, 0.87} {
			for _, out := range []bool{false, true} {
				ic.Pose(v, 0, out)
				if ic.Tap() {
					ic.Pose(v, 0.5, out)
					ic.Pose(v, 1, out)
				}
			}
		}
	}
}

// NSGo draws no masks and no filters: the markup holds none, and the outlines and badge gaps the masks cut are clip paths.
func TestNoMasksOrFilters(t *testing.T) {
	clipped := 0
	for _, e := range all.Entries {
		m := e.Icon().Markup(0.5)
		for _, bad := range []string{"<mask", "mask=", "<filter", "filter="} {
			if strings.Contains(m, bad) {
				t.Fatalf("%s holds %s", e.Name, bad)
			}
		}
		if strings.Contains(m, "<clipPath") {
			clipped++
		}
	}
	if clipped < len(all.Entries)/2 {
		t.Fatalf("only %d of %d icons have clip paths: the outlines' masks were not turned into them", clipped, len(all.Entries))
	}
}

// Text stays text, for the platform's text engine to draw.
func TestTextStaysText(t *testing.T) {
	m := kubai.RubyText().Markup(0)
	if !strings.Contains(m, ">字</text>") {
		t.Fatalf("ruby-text lost its text:\n%s", m)
	}
}

// drawing returns what the icon's views draw, its layers one after another.
func drawing(app *nsgotest.App) string {
	var sb strings.Builder
	var visit func(v *nsgotest.View)
	visit = func(v *nsgotest.View) {
		sb.WriteString(fmt.Sprint(v.Ops))
		for _, c := range v.Children {
			visit(c)
		}
	}
	visit(app.Find("id:icon"))
	return sb.String()
}

func page(o kubai.Options) func(*core.Scope) core.Node {
	o.TestID = "icon"
	return func(*core.Scope) core.Node {
		return core.View{Style: core.Style{Padding: core.All(16)}, Children: []core.Node{kubai.Folder().View(o)}}
	}
}

// The icon moves while the mouse is over it, lands on its hover pose, asks for no frames once there, and moves back when the mouse leaves.
func TestHoverMoves(t *testing.T) {
	app := nsgotest.Start(t, page(kubai.Options{Size: 48}), nsgotest.Size(80, 80))
	rest := drawing(app)
	if rest == "[]" {
		t.Fatal("the icon draws nothing")
	}
	app.Hover("id:icon")
	app.Advance(kubai.Motion / 3)
	mid := drawing(app)
	if mid == rest {
		t.Fatal("the icon did not move a third of the way in")
	}
	app.Advance(kubai.Motion)
	end := drawing(app)
	if end == mid {
		t.Fatal("the icon did not move on to the end of its hover")
	}
	app.Advance(kubai.Motion)
	if drawing(app) != end {
		t.Fatal("the icon kept moving after its hover ended")
	}
	app.HoverOut()
	app.Advance(2 * kubai.Motion)
	if got := drawing(app); got != rest {
		t.Fatal("the icon did not come back to rest")
	}
}

// While the system asks for less motion, the icon goes to its hover pose at once.
func TestLessMotionJumps(t *testing.T) {
	app := nsgotest.Start(t, page(kubai.Options{Size: 48}), nsgotest.Size(80, 80), nsgotest.Environment(core.Environment{ReduceMotion: true}))
	rest := drawing(app)
	app.Hover("id:icon")
	app.Advance(0)
	at := drawing(app)
	if at == rest {
		t.Fatal("the icon did not leave its rest pose")
	}
	app.Advance(kubai.Motion)
	if drawing(app) != at {
		t.Fatal("the icon kept moving after it jumped")
	}
}

// Still keeps the icon at rest under the mouse, and Hovered moves it without one.
func TestStillAndHovered(t *testing.T) {
	app := nsgotest.Start(t, page(kubai.Options{Size: 48, Still: true}), nsgotest.Size(80, 80))
	rest := drawing(app)
	app.Hover("id:icon")
	app.Advance(kubai.Motion)
	if drawing(app) != rest {
		t.Fatal("a still icon moved")
	}
	on := func() bool { return true }
	app = nsgotest.Start(t, page(kubai.Options{Size: 48, Hovered: on}), nsgotest.Size(80, 80))
	app.Advance(kubai.Motion)
	if drawing(app) == rest {
		t.Fatal("Hovered did not move the icon")
	}
}

// An icon a click toggles moves to its active pose when Active turns true, and back.
func TestActiveToggles(t *testing.T) {
	ic := kubai.Bookmark()
	if !ic.Tap() {
		t.Skip("bookmark no longer toggles")
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		on := core.NewSignal(cx, false)
		return core.View{Style: core.Style{Padding: core.All(16)}, OnPress: func(core.PressEvent) { on.Set(!on.Get()) }, TestID: "button",
			Children: []core.Node{ic.View(kubai.Options{Size: 48, Still: true, Active: on.Get, TestID: "icon"})}}
	}, nsgotest.Size(80, 80))
	off := drawing(app)
	app.Press("id:button")
	app.Advance(2 * kubai.Motion)
	on := drawing(app)
	if on == off {
		t.Fatal("the icon did not move to its active pose")
	}
	app.Press("id:button")
	app.Advance(2 * kubai.Motion)
	if drawing(app) != off {
		t.Fatal("the icon did not come back from its active pose")
	}
}

// Each pose is layers in drawing order, plain and shadowed by turns, starting and ending plain, so that each part upstream casts the drop shadow from is a layer of its own. Nearly every icon has such a part.
func TestShadowLayers(t *testing.T) {
	shadowed := 0
	for _, e := range all.Entries {
		for _, v := range []float64{0, 0.5, 1} {
			kinds := e.Icon().Layers(v)
			if len(kinds)%2 != 1 {
				t.Fatalf("%s at %v: %d layers", e.Name, v, len(kinds))
			}
			for i, s := range kinds {
				if s != (i%2 == 1) {
					t.Fatalf("%s at %v: layer %d of %v", e.Name, v, i, kinds)
				}
			}
			if v == 0 && len(kinds) > 1 {
				shadowed++
			}
		}
	}
	if shadowed < len(all.Entries)*99/100 {
		t.Fatalf("only %d of %d icons cast a shadow from a part", shadowed, len(all.Entries))
	}
}

// The inner highlight along the top of bodies is drawn without filters, by bands of white cut to shape: nearly every icon has one, as upstream.
func TestHighlight(t *testing.T) {
	lit := 0
	for _, e := range all.Entries {
		if strings.Contains(e.Icon().RawMarkup(0), `id="hl-`) {
			lit++
		}
	}
	if lit < len(all.Entries)*99/100 {
		t.Fatalf("%d of %d icons have the highlight", lit, len(all.Entries))
	}
}

func TestLayeredHover(t *testing.T) {
	for _, still := range []bool{false, true} {
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			return kubai.BellPlus().View(kubai.Options{Size: 48, TestID: "icon", Variant: kubai.Soft, SemanticBadge: true})
		}, nsgotest.Size(80, 80), nsgotest.Environment(core.Environment{ReduceMotion: still}))
		rest := drawing(app)
		app.Hover("id:icon")
		app.Advance(kubai.Motion / 3)
		mid := drawing(app)
		if mid == rest {
			t.Fatal("no hover")
		}
		app.Advance(kubai.Motion)
		if (mid == drawing(app)) != still {
			t.Fatal("reduced motion", still)
		}
		app.HoverOut()
		app.Advance(kubai.Motion)
		if drawing(app) != rest {
			t.Fatal("did not restore")
		}
	}
}
