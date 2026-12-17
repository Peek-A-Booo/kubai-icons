// Package kubai is Kubai Icons for MyGo native UI: 3,100+ layered, colour-derived icons that move on hover, drawn by MyGo itself.
//
// Each icon is a function returning a shared *Icon; View shows it in a view, animating on hover:
//
//	ui.Row(c).Gap(8).Children(func() {
//		kubai.Folder().View(c, kubai.Options{Size: 24})
//		ui.Text(c, "Documents")
//	})
//
// The icons are generated from kubai087/kubai-icons (MIT) by packages/go/generate.mjs, which compiles per-icon Movo programs and native layer layouts. Unused icons are left out of the executable.
package kubai

import (
	"image"
	"math"
	"strconv"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
)

// Variant is the look of an icon.
type Variant uint8

const (
	// Color is the default look: the accent at full strength, with white marks.
	Color Variant = iota
	// Soft is the clear look: fills lifted toward white, outlines a step deeper, white marks turned deep.
	Soft
)

// Options says how View shows an icon. The zero value is a 24 DIP icon in the default blue that moves when the pointer is over it.
type Options struct {
	// Size is the side of the icon's canvas in DIPs; 24 when 0. The shadow reaches a little past it.
	Size float32
	// Color is the accent every colour of the icon derives from; DefaultColor when zero.
	Color ui.Color
	// Variant is Color or Soft.
	Variant Variant
	// BadgeColor is the ink of a corner badge's disc; each badge's dark grey when zero.
	BadgeColor ui.Color
	// SemanticBadge inks a corner badge in its own meaning's colour, green for add and red for remove, over BadgeColor.
	SemanticBadge bool
	// Hovered plays the hover motion as if the pointer were over the icon, so that a parent such as a button can drive it: kubai.Folder().View(c, kubai.Options{Hovered: button.Hovered()}).
	Hovered bool
	// Still keeps the icon at rest whatever the pointer does; Hovered still moves it.
	Still bool
	// Active is the toggled state of an icon a click toggles (Icon.Tap), such as a saved bookmark. Icons that do not toggle ignore it.
	Active bool
	// NoShadow leaves out the drop shadow.
	NoShadow bool
	// Label names the icon for assistive technology; without one it is a decoration it does not see.
	Label string
}

// Motion is the curve every icon moves along, upstream's 460 ms on cubic-bezier(.22, 1, .36, 1).
var Motion = ui.Animation{Duration: 460 * time.Millisecond, Ease: ui.CubicBezier(0.22, 1, 0.36, 1)}

// Icon is one icon. Icon functions return the same *Icon each time; it is safe to use from any goroutine.
type Icon struct {
	binding motionBinding
	name    string
	tone    string
	tap     bool

	mu    sync.Mutex
	cache map[frameKey]*ui.SVG

	bitmaps    map[bitmapKey]*ui.Bitmap
	restOnce   sync.Once
	restLayout string
}

// Name is the icon's upstream id, such as "folder-plus".
func (ic *Icon) Name() string { return ic.name }

// Tap reports whether a click toggles the icon (see Options.Active).
func (ic *Icon) Tap() bool { return ic.tap }

// Tone is the semantic colour of the icon's corner badge as a hex string, or "" when it has none.
func (ic *Icon) Tone() string { return ic.tone }

// Canvas geometry: icons are drawn on a 31-unit canvas whose viewBox is 0 -3 31 31, and rendered with room for the shadow round it, as upstream's standalone SVGs are.
const (
	canvas = 31
	pad    = 2.5
	side   = canvas + 2*pad
)

const svgHead = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="-2.5 -5.5 36 36" width="36" height="36" fill="none">`

type frameKey struct {
	p    paint
	v, a uint16
	out  bool
}

// The cache holds the poses icons rest in and those passed through recently; it is cleared when it grows past this many.
const cacheMax = 256

func newFrameKey(p paint, v, a float64, out bool) frameKey {
	return frameKey{p: p, v: uint16(v*1024 + 0.5), a: uint16(a*1024 + 0.5), out: out}
}

// frame renders the icon at hover progress v and toggle progress a, both 0 to 1, on its way out (back to rest) or in.
func (ic *Icon) frame(p paint, v, a float64, out bool) *ui.SVG {
	k := newFrameKey(p, v, a, out)
	ic.mu.Lock()
	s := ic.cache[k]
	ic.mu.Unlock()
	if s != nil {
		return s
	}
	s = ui.MustParseSVG([]byte(svgHead + whole(ic.markup(p, k)) + "</svg>"))
	ic.mu.Lock()
	if ic.cache == nil || len(ic.cache) >= cacheMax {
		ic.cache = make(map[frameKey]*ui.SVG)
	}
	ic.cache[k] = s
	ic.mu.Unlock()
	return s
}

// markup writes the markup of the pose k names, layer markers included.
func (ic *Icon) markup(p paint, k frameKey) string {
	// Recolouring a grid should not reload the motion program for every tile.
	if k.v == 0 && k.a == 0 && !k.out {
		ic.restOnce.Do(func() { ic.restLayout = ic.projected(k) })
		return p.fill(ic.restLayout)
	}
	return p.fill(ic.projected(k))
}

// A layerSVG is one layer of a pose (see layer), drawn on its own.
type layerSVG struct {
	svg    *ui.SVG
	shadow bool
}

// layers returns the non-empty layers of a pose, in drawing order, each a document with the pose's definitions.
func (ic *Icon) layers(p paint, k frameKey) []layerSVG {
	return parseLayers(ic.markup(p, k))
}

func parseLayers(markup string) []layerSVG {
	defs, ls := splitLayers(markup)
	out := make([]layerSVG, 0, len(ls))
	for _, l := range ls {
		if l.body == "" {
			continue
		}
		out = append(out, layerSVG{ui.MustParseSVG(layerDocument(defs, l.body)), l.shadow})
	}
	return out
}

type bitmapKey struct {
	frameKey
	px     int
	shadow bool
}

// Bound the number of settled sizes and palettes retained per icon.
const bitmapMax = 8

// Drawing new bitmaps is the work a switch of colour, look or size brings to every icon on screen at once. budget spreads it over frames: once a frame spent budgetPerFrame on it, the icons still waiting show the bitmap they showed before, or nothing yet, and ask for the next frame, so that the switch shows at once and the icons follow within a few frames.
var budget struct {
	mu     sync.Mutex
	window time.Time
	spent  time.Duration
}

// budgetPerFrame is how long a frame may spend drawing bitmaps. A variable so that tests, which drive frames on a clock of their own while the budget runs on the wall clock, can lift it.
var budgetPerFrame = 8 * time.Millisecond

// budgetWindow is how long after the first bitmap of a frame others count as the same frame's.
const budgetWindow = 12 * time.Millisecond

func overBudget() bool {
	budget.mu.Lock()
	defer budget.mu.Unlock()
	if now := time.Now(); now.Sub(budget.window) > budgetWindow {
		budget.window, budget.spent = now, 0
	}
	return budget.spent >= budgetPerFrame
}

func spend(d time.Duration) {
	budget.mu.Lock()
	budget.spent += d
	budget.mu.Unlock()
}

// bitmap returns the icon drawn at a moment of its motion, px device pixels square for the padded box, with its drop shadow unless shadow is false. As upstream, the shadow is cast by the parts it marks, each part's shadow falling under that part and over what is drawn before it: the layers of the pose are drawn one by one, a shadowed layer over its own shadow. Drawing an icon as one bitmap, rather than an SVG over a blurred one, keeps a screen of icons to one texture each, with no offscreen pass a frame per icon.
func (ic *Icon) bitmap(p paint, v, a float64, out bool, px int, shadow bool) *ui.Bitmap {
	k := bitmapKey{newFrameKey(p, v, a, out), px, shadow}
	ic.mu.Lock()
	b := ic.bitmaps[k]
	ic.mu.Unlock()
	if b != nil {
		return b
	}
	b = raster(p, px, shadow, func() []layerSVG { return ic.layers(p, k.frameKey) }, func() *ui.SVG { return ic.frame(p, v, a, out) })

	ic.mu.Lock()
	if ic.bitmaps == nil || len(ic.bitmaps) >= bitmapMax {
		ic.bitmaps = make(map[bitmapKey]*ui.Bitmap)
	}
	ic.bitmaps[k] = b
	ic.mu.Unlock()
	return b
}

func (ic *Icon) paint(o Options) paint {
	accent := o.Color
	if accent == (ui.Color{}) {
		accent = DefaultColor
	}
	badge := ""
	switch {
	case o.SemanticBadge && ic.tone != "":
		badge = ic.tone
	case o.BadgeColor != (ui.Color{}):
		badge = hexOf(o.BadgeColor)
	}
	return newPaint(colorRGB(accent), o.Variant == Soft, badge)
}

func hexOf(c ui.Color) string { return colorRGB(c).hex() }

// SVG returns the icon as an SVG in its own colours, at rest or at the end of its hover, without the shadow (MyGo does not draw SVG filters): for ui.Image, a menu or a tray icon. Its viewBox has room for the shadow round the 31-unit canvas, so the artwork fills about 86% of it.
func (ic *Icon) SVG(o Options, hovered bool) *ui.SVG {
	v := 0.0
	if hovered {
		v = 1
	}
	a := 0.0
	if o.Active {
		a = 1
	}
	return ic.frame(ic.paint(o), v, a, false)
}

// View shows the icon, o.Size DIPs square, moving on hover. Give each icon of a view its own key (c.Key) when icons come and go, so that each keeps its motion.
func (ic *Icon) View(c *ui.Context, o Options) ui.Element {
	size := o.Size
	if size <= 0 {
		size = 24
	}
	box := ui.Box(c).Size(size, size)
	if o.Label != "" {
		box = box.Label(o.Label)
	}
	hovered := o.Hovered || (!o.Still && box.Hovered())
	now, still := c.Now(), c.Preferences().ReduceMotion
	state := ui.Local(box, "kubai.movo", func() motionView { return motionView{} })
	if state.icon != ic {
		*state = motionView{}
	}
	state.input(ic, now, hovered, o.Active, still)
	state.inactive = !c.WindowActive()
	return box.Draw(state.painter(ic.paint(o), !o.NoShadow))
}

func (ic *Icon) String() string { return "kubai." + strconv.Quote(ic.name) }

func raster(p paint, px int, shadow bool, layers func() []layerSVG, plain func() *ui.SVG) *ui.Bitmap {
	var img *image.RGBA
	if shadow {
		// Upstream's shadow: the part's silhouette moved down 2 units and blurred by 2, in a light tint of the accent at 21% opacity.
		u := float64(px) / side
		c := parseHex(tint("#8AB6FF", p.c))
		img = image.NewRGBA(image.Rect(0, 0, px, px))
		for _, l := range layers() {
			li := l.svg.Image(px, px, nil)
			if l.shadow {
				shadowOnto(img, li, c, 2*u, 2*u, 0.21)
			}
			over(img, li)
		}
	} else {
		img = plain().Image(px, px, nil)
	}
	return ui.NewBitmap(img)
}

// Retain only the last moving bitmap per view. Two interrupted poses can have the
// same progress but different geometry, so the old progress cache is unsafe.
type motionView struct {
	playback
	key        bitmapKey
	lastMarkup string
	inactive   bool
	bitmap     *ui.Bitmap
}

func (m *motionView) painter(p paint, shadow bool) func(*ui.Painter, ui.Rect) {
	return func(pt *ui.Painter, r ui.Rect) {
		unit := r.W / canvas
		full := side * unit
		px := int(math.Ceil(float64(full * pt.Scale())))
		key := bitmapKey{frameKey: frameKey{p: p}, px: px, shadow: shadow}
		dst := ui.Rect{X: r.X - pad*unit, Y: r.Y - pad*unit, W: full, H: full}
		// Only the initial rest pose is independent of playback history.
		// A remounted gallery tile can reuse it even under drawing pressure.
		rest := m.icon != nil && m.player == nil && !m.running && !m.hover && !m.active && m.markup == ""
		if rest {
			m.icon.mu.Lock()
			cached := m.icon.bitmaps[key]
			m.icon.mu.Unlock()
			if cached != nil {
				m.bitmap, m.key, m.lastMarkup = cached, key, ""
				pt.Image(cached, dst, ui.Contain)
				return
			}
		}
		// Inactive windows can suspend frame callbacks. A style change made
		// through accessibility must not leave the old palette on screen.
		stale := m.bitmap == nil || m.key != key
		if (m.running || m.markup == "" || stale) && !(m.inactive && stale) && overBudget() {
			if m.bitmap != nil {
				pt.Image(m.bitmap, dst, ui.Contain)
			}
			pt.AnimationFrame()
			return
		}
		start := time.Now()
		if rest {
			m.bitmap = m.icon.bitmap(p, 0, 0, false, px, shadow)
			m.key, m.lastMarkup = key, ""
			spend(time.Since(start))
			pt.Image(m.bitmap, dst, ui.Contain)
			return
		}
		markup := m.frame(pt.Now())
		if m.running {
			pt.AnimationFrame()
		}
		if m.bitmap == nil || m.key != key || m.lastMarkup != markup {
			painted := p.fill(markup)
			m.bitmap = raster(p, px, shadow, func() []layerSVG { return parseLayers(painted) }, func() *ui.SVG { return ui.MustParseSVG([]byte(svgHead + whole(painted) + "</svg>")) })
			m.key, m.lastMarkup = key, markup
			spend(time.Since(start))
		}
		pt.Image(m.bitmap, dst, ui.Contain)
	}
}

func (m *playback) frame(at time.Time) string {
	ease := Motion.Ease
	if ease == nil {
		ease = ui.EaseOut
	}
	return m.sample(at, Motion.Duration, ease)
}
