// Package catalog renders all three Kubai styles as SVG with the original
// motion controllers embedded in a Go JavaScript interpreter. No browser or
// system JavaScript installation is required.
package catalog

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"sync"
	"time"

	"github.com/dop251/goja"
)

//go:generate node ../../../tools/build.mjs --only go

// Style identifies an independent icon namespace.
type Style string

const (
	Layered Style = "layered"
	Duotone Style = "duotone"
	Line    Style = "line"
)

// Options uses #RRGGBB colors. Badge also accepts "semantic". Zero values
// select the style defaults. Active selects the on state of a Layered toggle.
type Options struct {
	Size       int     `json:"size"`
	Color      string  `json:"color"`
	Light      string  `json:"light"`
	Background string  `json:"background"`
	Badge      string  `json:"badge"`
	Variant    string  `json:"variant"`
	Stroke     float64 `json:"stroke"`
	Active     bool    `json:"active"`
}

//go:embed data.json.gz
var data []byte

//go:embed engine.js.gz
var engine []byte

//go:embed layered.js.gz
var layered []byte

func unpack(src []byte) []byte {
	r, err := gzip.NewReader(bytes.NewReader(src))
	if err != nil {
		panic(err)
	}
	defer r.Close()
	b, err := io.ReadAll(r)
	if err != nil {
		panic(err)
	}
	return b
}

type definitions struct {
	Version                string
	Layered, Duotone, Line map[string]json.RawMessage
}

var load = sync.OnceValue(func() *definitions {
	var d definitions
	if err := json.Unmarshal(unpack(data), &d); err != nil {
		panic(err)
	}
	return &d
})

func entries(style Style) map[string]json.RawMessage {
	switch style {
	case Layered:
		return load().Layered
	case Duotone:
		return load().Duotone
	case Line:
		return load().Line
	}
	return nil
}

// Version reports the upstream core version used at generation time.
func Version() string { return load().Version }

// Names returns an independent sorted list of all names in one style.
func Names(style Style) []string {
	defs := entries(style)
	names := make([]string, 0, len(defs))
	for name := range defs {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func (o *Options) defaults(style Style) error {
	if o.Size == 0 {
		o.Size = 24
	}
	if o.Stroke == 0 {
		o.Stroke = 2
	}
	if o.Size < 0 || o.Stroke < 0 || math.IsNaN(o.Stroke) || math.IsInf(o.Stroke, 0) {
		return fmt.Errorf("invalid size or stroke")
	}
	if o.Background == "" {
		o.Background = "#FFFFFF"
	}
	if o.Color == "" {
		o.Color = map[Style]string{Layered: "#5393FF", Duotone: "#5A76F2", Line: "#000000"}[style]
	}
	if !hexColor.MatchString(o.Color) || !hexColor.MatchString(o.Background) || o.Light != "" && !hexColor.MatchString(o.Light) || o.Badge != "" && o.Badge != "semantic" && !hexColor.MatchString(o.Badge) {
		return fmt.Errorf("invalid icon color")
	}
	if o.Variant == "" {
		o.Variant = map[Style]string{Layered: "color", Line: "outline"}[style]
	}
	switch style {
	case Layered:
		if o.Variant == "color" || o.Variant == "soft" {
			return nil
		}
	case Line:
		if o.Variant == "outline" || o.Variant == "line-duo" || o.Variant == "fill" || o.Variant == "solid-tint" {
			return nil
		}
	case Duotone:
		if o.Variant == "" {
			return nil
		}
	}
	return fmt.Errorf("invalid %s variant %q", style, o.Variant)
}

// A frame is evaluated synchronously. Serializing entry keeps the runtime and
// virtual clock isolated from concurrent callers without one VM per icon.
var mu sync.Mutex
var runtimeOnce = sync.OnceValues(func() (*goja.Runtime, error) {
	vm := goja.New()
	_, err := vm.RunString(`
 const clock={now:0, tick(t){const f=this.pending;this.pending=null;if(f)f(t)}};
 const performance={now:()=>clock.now};
 globalThis.requestAnimationFrame=f=>{clock.pending=f;return 1};
 globalThis.cancelAnimationFrame=()=>{clock.pending=null};
 `)
	if err != nil {
		return nil, err
	}
	_, err = vm.RunString(string(unpack(engine)))
	return vm, err
})
var loadLayered = sync.OnceValue(func() error {
	vm, err := runtimeOnce()
	if err != nil {
		return err
	}
	_, err = vm.RunString(string(unpack(layered)))
	return err
})

// Icon holds a prepared drawing. Reuse it across frames. All methods are safe
// for concurrent use.
type Icon struct {
	rest           string
	duration, back time.Duration
	loops, toggle  bool
	render, update goja.Callable
}

// New prepares the exact named icon or returns an error for unknown input.
func New(style Style, name string, opt Options) (*Icon, error) {
	def, ok := entries(style)[name]
	if !ok {
		return nil, fmt.Errorf("unknown %s icon %q", style, name)
	}
	if err := opt.defaults(style); err != nil {
		return nil, err
	}
	options, err := json.Marshal(opt)
	if err != nil {
		return nil, err
	}
	mu.Lock()
	defer mu.Unlock()
	vm, err := runtimeOnce()
	if err != nil {
		return nil, err
	}
	if style == Layered {
		if err := loadLayered(); err != nil {
			return nil, err
		}
	}
	create, _ := goja.AssertFunction(vm.Get("createIcon"))
	v, err := create(goja.Undefined(), vm.ToValue(string(style)), vm.ToValue(name), vm.ToValue(string(def)), vm.ToValue(string(options)))
	if err != nil {
		return nil, fmt.Errorf("%s/%s: %w", style, name, err)
	}
	obj := v.ToObject(vm)
	frame, _ := goja.AssertFunction(obj.Get("frame"))
	update, _ := goja.AssertFunction(obj.Get("update"))
	return &Icon{
		rest:     obj.Get("rest").String(),
		duration: time.Duration(obj.Get("duration").ToInteger()) * time.Millisecond,
		back:     time.Duration(obj.Get("back").ToInteger()) * time.Millisecond,
		loops:    obj.Get("loops").ToBoolean(),
		toggle:   obj.Get("toggle").ToBoolean(),
		render:   frame, update: update,
	}, nil
}

// SVG returns the resting frame, including the chosen toggle state.
func (i *Icon) SVG() string { return i.rest }

// Duration includes the return to rest, or one cycle for looping icons.
func (i *Icon) Duration() time.Duration { return i.duration + i.back }

// EnterDuration is the time to reach the held pose for Layered and Duotone.
func (i *Icon) EnterDuration() time.Duration { return i.duration }

// Loops reports whether to repeat while hovered.
func (i *Icon) Loops() bool { return i.loops }

// Toggle reports whether the Layered icon has a tap state.
func (i *Icon) Toggle() bool { return i.toggle }

// FrameAt samples a trigger animation. Negative times and completed plays
// return to rest. For loops use elapsed % icon.Duration() while active.
func (i *Icon) FrameAt(t time.Duration) (string, error) {
	if t < 0 || t >= i.Duration() {
		return i.rest, nil
	}
	return i.sample(float64(t)/float64(time.Millisecond), "play")
}

// Progress samples the inbound motion at a fraction in [0,1]. For Layered
// the fraction interpolates the geometry directly, as in SwiftUI.
func (i *Icon) Progress(fraction float64) (string, error) {
	if math.IsNaN(fraction) || fraction < 0 || fraction > 1 {
		return "", fmt.Errorf("progress must be in [0,1]")
	}
	return i.sample(fraction, "progress")
}

// ToggleAt samples the transition from Options.Active to its opposite.
// Keep the returned end frame or construct the next icon with Active inverted.
func (i *Icon) ToggleAt(elapsed time.Duration) (string, error) {
	if !i.toggle {
		return "", fmt.Errorf("icon has no toggle state")
	}
	if elapsed <= 0 {
		return i.rest, nil
	}
	return i.sample(float64(min(elapsed, i.duration))/float64(time.Millisecond), "toggle")
}

func (i *Icon) sample(t float64, mode string) (string, error) {
	mu.Lock()
	defer mu.Unlock()
	vm, _ := runtimeOnce()
	v, err := i.render(goja.Undefined(), vm.ToValue(t), vm.ToValue(mode))
	if err != nil {
		return "", err
	}
	return v.String(), nil
}
