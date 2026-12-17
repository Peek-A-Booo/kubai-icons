// Package kubai is Kubai Icons for NSGo: 3,100+ layered, colour-derived icons that move on hover, drawn by the platform through NSGo.
//
// Each icon is a function returning a shared *Icon; View shows it, moving on hover:
//
//	core.View{Class: "flex-row items-center gap-2", Children: []core.Node{
//		kubai.Folder().View(kubai.Options{Size: 24}),
//		core.Text{Content: "Documents"},
//	}}
//
// The icons are generated from kubai087/kubai-icons (MIT) by packages/go/generate.mjs, which compiles per-icon Movo programs and native layer layouts. NSGo draws SVG without masks or filters, so the generator turns the masks into clip paths and the highlight into bands cut to shape, and the view stacks the icon's layers, casting the drop shadow of each part that casts it on the web with a drop-shadow filter. Unused icons are left out of the executable.
package kubai

import (
	"strconv"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// Variant is the look of an icon.
type Variant uint8

const (
	// Color is the default look: the accent at full strength, with white marks.
	Color Variant = iota
	// Soft is the clear look: fills lifted toward white, outlines a step deeper, white marks turned deep.
	Soft
)

// Options says how View shows an icon. The zero value is a 24-point icon in the default blue that moves when the mouse is over it.
type Options struct {
	// Size is the side of the icon's canvas in points; 24 when 0. The shadow reaches a little past it.
	Size core.Points
	// Color is the accent every colour of the icon derives from; DefaultColor when zero. ColorFunc, when set, is followed instead.
	Color     core.Color
	ColorFunc func() core.Color
	// Variant is Color or Soft.
	Variant Variant
	// BadgeColor is the ink of a corner badge's disc; each badge's dark grey when zero.
	BadgeColor core.Color
	// SemanticBadge inks a corner badge in its own meaning's colour, green for add and red for remove, over BadgeColor.
	SemanticBadge bool
	// Hovered, when set, plays the hover motion while it reports true, so that a parent such as a button can drive it.
	Hovered func() bool
	// Still keeps the icon at rest whatever the mouse does; Hovered still moves it.
	Still bool
	// Active, when set, is the toggled state of an icon a click toggles (Icon.Tap), such as a saved bookmark. Icons that do not toggle ignore it.
	Active func() bool
	// NoShadow leaves out the drop shadow.
	NoShadow bool
	// Label names the icon for assistive technology; without one it is a decoration it does not see.
	Label string
	// TestID names the icon's view for tests.
	TestID string
}

// Motion is upstream's: 460 ms on cubic-bezier(.22, 1, .36, 1).
const Motion = 460 * time.Millisecond

// Icon is one icon. Icon functions return the same *Icon each time; it is safe to use from any goroutine.
type Icon struct {
	binding motionBinding
	name    string
	tone    string
	tap     bool

	mu         sync.Mutex
	cache      map[frameKey]*core.SVG
	layerCache map[frameKey][]*core.SVG
}

// Name is the icon's upstream id, such as "folder-plus".
func (ic *Icon) Name() string { return ic.name }

// Tap reports whether a click toggles the icon (see Options.Active).
func (ic *Icon) Tap() bool { return ic.tap }

// Tone is the semantic colour of the icon's corner badge as a hex string, or "" when it has none.
func (ic *Icon) Tone() string { return ic.tone }

// String returns the icon's name.
func (ic *Icon) String() string { return "kubai." + strconv.Quote(ic.name) }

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
const cacheMax = 8

func newFrameKey(p paint, v, a float64, out bool) frameKey {
	return frameKey{p: p, v: uint16(v*1024 + 0.5), a: uint16(a*1024 + 0.5), out: out}
}

// frame returns the icon at hover progress v and toggle progress a, both 0 to 1, on its way out (back to rest) or in.
func (ic *Icon) frame(p paint, v, a float64, out bool) *core.SVG {
	k := newFrameKey(p, v, a, out)
	ic.mu.Lock()
	s := ic.cache[k]
	ic.mu.Unlock()
	if s != nil {
		return s
	}
	s = core.MustParseSVG([]byte(svgHead + whole(ic.pose(p, k)) + "</svg>"))
	ic.mu.Lock()
	if ic.cache == nil || len(ic.cache) >= cacheMax {
		ic.cache = make(map[frameKey]*core.SVG)
	}
	ic.cache[k] = s
	ic.mu.Unlock()
	return s
}

// markup writes the SVG document of a pose.
func (ic *Icon) markup(p paint, v, a float64, out bool) string {
	return svgHead + whole(ic.pose(p, newFrameKey(p, v, a, out))) + "</svg>"
}

// empty is the document of a layer with nothing in it.
var empty = sync.OnceValue(func() *core.SVG { return core.MustParseSVG([]byte(svgHead + "</svg>")) })

// layer returns layer i of a pose (see layer) as a document with the pose's definitions; a pose with fewer layers, or nothing in layer i, gives an empty one. The layers of a pose are parsed together and kept as frame keeps whole poses.
func (ic *Icon) layer(p paint, v, a float64, out bool, i int) *core.SVG {
	k := newFrameKey(p, v, a, out)
	ic.mu.Lock()
	ls := ic.layerCache[k]
	ic.mu.Unlock()
	if ls == nil {
		defs, parts := splitLayers(ic.pose(p, k))
		ls = make([]*core.SVG, len(parts))
		for j, l := range parts {
			if l.body == "" {
				ls[j] = empty()
				continue
			}
			ls[j] = core.MustParseSVG(layerDocument(defs, l.body))
		}
		ic.mu.Lock()
		if ic.layerCache == nil || len(ic.layerCache) >= cacheMax {
			ic.layerCache = make(map[frameKey][]*core.SVG)
		}
		ic.layerCache[k] = ls
		ic.mu.Unlock()
	}
	if i >= len(ls) {
		return empty()
	}
	return ls[i]
}

// pose writes the markup of the pose k names, layer markers included.
func (ic *Icon) pose(p paint, k frameKey) string {
	return p.fill(ic.projected(k))
}

func (ic *Icon) paint(o Options) paint {
	accent := o.Color
	if o.ColorFunc != nil {
		accent = o.ColorFunc()
	}
	if accent == 0 {
		accent = DefaultColor
	}
	badge := ""
	switch {
	case o.SemanticBadge && ic.tone != "":
		badge = ic.tone
	case o.BadgeColor != 0:
		badge = colorRGB(o.BadgeColor).hex()
	}
	return newPaint(colorRGB(accent), o.Variant == Soft, badge)
}

// SVG returns the icon as an SVG in its own colours, at rest or at the end of its hover, without the shadow: for core.SVGView, a canvas, a menu or a tray icon. Its viewBox has room for the shadow round the 31-unit canvas, so the artwork fills about 86% of it. o.Active, when set, is read once.
func (ic *Icon) SVG(o Options, hovered bool) *core.SVG {
	v, a := 0.0, 0.0
	if hovered {
		v = 1
	}
	if o.Active != nil && o.Active() {
		a = 1
	}
	return ic.frame(ic.paint(o), v, a, false)
}

// shadowStyle is upstream's shadow as a drop-shadow filter: the silhouette moved down 2 units and blurred by a Gaussian of deviation 2, whose blur radius is twice that, in a light tint of the accent at 21% opacity.
func shadowStyle(p paint, unit core.Points) core.Style {
	c := coreColor(parseHex(tint("#8AB6FF", p.c)), 0.21)
	return core.Style{Filters: []core.Filter{core.DropShadow(core.Point{Y: 2 * unit}, 4*unit, c)}}
}

// View shows the icon, o.Size points square, moving when the mouse is over it, when o.Hovered reports true or, for an icon a click toggles, when o.Active changes. The shadow and the room the motion takes reach past the square without taking space in the layout.
func (ic *Icon) View(o Options) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		size := o.Size
		if size <= 0 {
			size = 24
		}
		unit := size / canvas
		mouse := core.NewSignal(cx, false)
		hovered := func() bool {
			if o.Hovered != nil && o.Hovered() {
				return true
			}
			return !o.Still && mouse.Get()
		}
		active := func() bool { return ic.tap && o.Active != nil && o.Active() }

		// The pose shown: hover and toggle progress, at rest or with live layer markup, and whether the hover is on its way out.
		type shown struct {
			markup string
			v, a   float64
			out    bool
		}
		pose := core.NewSignal(cx, shown{a: b2f(core.Untracked(cx, active))})
		var motionPlayer playback
		var stop func()
		var step func(at time.Time)
		step = func(at time.Time) {
			var markup string
			if motionPlayer.running {
				markup = motionPlayer.frame(at)
			}
			stop = nil
			if motionPlayer.running {
				pose.Set(shown{markup: markup})
				stop = cx.RequestAnimationFrame(step)
			} else {
				// Reuse the toolkit's canonical endpoint layers, including pointer identity.
				pose.Set(shown{v: b2f(motionPlayer.hover), a: b2f(motionPlayer.active), out: !motionPlayer.hover})
			}
		}
		cx.Effect(func() {
			h, act := hovered(), active()
			now := cx.Now()
			still := cx.Env().ReduceMotion()
			motionPlayer.input(ic, now, h, act, still)
			// A frame this effect asked for is cancelled when it runs again, so it asks again.
			if stop != nil {
				stop()
			}
			core.Untracked(cx, func() struct{} { step(now); return struct{}{} })
		})

		box := side * unit
		// The first pose is parsed before the view mounts: NSGo 0.6 mounts an icon with an SVGFunc as an empty view when no SVG has been parsed in the process yet.
		core.Untracked(cx, func() *core.SVG {
			s := pose.Get()
			return ic.layer(ic.paint(o), s.v, s.a, s.out, 0)
		})
		// The icon is drawn as a stack of its layers, each in a view of its own, so that the canvas casts each shadowed layer's shadow over the layers below it, as upstream casts the shadow of each part it marks.
		place := core.Style{Position: core.Absolute, Left: core.Pt(-pad * unit), Top: core.Pt(-pad * unit),
			Width: core.Pt(box), Height: core.Pt(box), PointerEvents: core.PointerEventsNone}
		// Resolve reactive colors once for all the layers of a frame.
		var last string
		var ink paint
		var parsed []*core.SVG
		motionLayer := func(markup string, p paint, i int) *core.SVG {
			if markup != last || p != ink {
				defs, parts := splitLayers(p.fill(markup))
				parsed = make([]*core.SVG, len(parts))
				for j, part := range parts {
					if part.body == "" {
						parsed[j] = empty()
					} else {
						parsed[j] = core.MustParseSVG(layerDocument(defs, part.body))
					}
				}
				last, ink = markup, p
			}
			if i >= len(parsed) {
				return empty()
			}
			return parsed[i]
		}
		layers := make([]core.Node, ic.layerCount())
		for i := range layers {
			v := core.SVGView{
				SVGFunc: func() *core.SVG {
					s := pose.Get()
					if s.markup != "" {
						return motionLayer(s.markup, ic.paint(o), i)
					}
					return ic.layer(ic.paint(o), s.v, s.a, s.out, i)
				},
				Style: place,
			}
			if i%2 == 1 {
				v.StyleFunc = func() core.Style {
					if o.NoShadow {
						return core.Style{}
					}
					return shadowStyle(ic.paint(o), unit)
				}
			}
			if i == 0 {
				v.Label = o.Label
			}
			layers[i] = v
		}
		return core.View{
			Style:        core.Style{Width: core.Pt(size), Height: core.Pt(size)},
			OnMouseEnter: func(core.MouseEvent) { mouse.Set(true) },
			OnMouseLeave: func(core.MouseEvent) { mouse.Set(false) },
			TestID:       o.TestID,
			Children:     layers,
		}
	})
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

func (m *playback) frame(at time.Time) string { return m.sample(at, Motion, nil) }
