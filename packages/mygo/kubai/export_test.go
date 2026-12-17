package kubai

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// Frame draws the icon at hover progress v (0 to 1) on its way in, size DIPs square, for tests that compare poses.
func (ic *Icon) Frame(c *ui.Context, o Options, size float32, v float64) {
	p := ic.paint(o)
	view := motionView{}
	view.markup = ic.projected(newFrameKey(p, v, 0, false))
	ui.Box(c).Size(size, size).Draw(view.painter(p, !o.NoShadow))
}

// Pose renders the icon at hover progress v and toggle progress a, on its way out (back to rest) or in.
func (ic *Icon) Pose(v, a float64, out bool) *ui.SVG {
	return ic.frame(ic.paint(Options{}), v, a, out)
}

// Bitmap draws the icon at rest with its shadow, px device pixels square.
func (ic *Icon) Bitmap(px int) *ui.Bitmap {
	return ic.bitmap(ic.paint(Options{}), 0, 0, false, px, true)
}

// FreshBudget starts a new frame's budget for drawing bitmaps. The budget runs on the wall clock and is shared by every icon, so a test that draws many frames can leave it spent for the next one, which would then see a bitmap held back.
func FreshBudget() {
	budget.mu.Lock()
	budget.window, budget.spent = time.Time{}, 0
	budget.mu.Unlock()
}

// NoBudget lifts the budget for drawing bitmaps until the test ends. A tester advances its own clock between frames while the budget runs on the wall clock, so on a slow machine the frames of one motion can spend a single frame's budget and see their bitmaps held back.
func NoBudget(t testing.TB) {
	FreshBudget()
	was := budgetPerFrame
	budgetPerFrame = time.Hour
	t.Cleanup(func() { budgetPerFrame = was })
}

// Layers returns, for each layer of the pose at hover progress v in the default colours, whether it casts the drop shadow, and parses the layers as the shadowed bitmap draws them.
func (ic *Icon) Layers(v float64) []bool {
	k := newFrameKey(ic.paint(Options{}), v, 0, false)
	_, ls := splitLayers(ic.markup(ic.paint(Options{}), k))
	ic.layers(ic.paint(Options{}), k)
	out := make([]bool, len(ls))
	for i, l := range ls {
		out[i] = l.shadow
	}
	return out
}

// RawMarkup returns the markup of the pose at hover progress v in the default colours, layer markers included.
func (ic *Icon) RawMarkup(v float64) string {
	return ic.markup(ic.paint(Options{}), newFrameKey(ic.paint(Options{}), v, 0, false))
}
