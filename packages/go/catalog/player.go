package catalog

import (
	"fmt"
	"time"

	"github.com/dop251/goja"
)

// Player drives a single hover or controlled animation. Use one per control.
// Call Update in event order from the owner of the control.
type Player struct {
	icon        *Icon
	last, start time.Duration
	on, playing bool
}

// NewPlayer creates independent playback state with the same options as New.
func NewPlayer(style Style, name string, opt Options) (*Player, error) {
	i, err := New(style, name, opt)
	if err != nil {
		return nil, err
	}
	return &Player{icon: i}, nil
}

// Update advances a monotonic clock relative to the caller's chosen epoch.
// The second result requests another frame. Call on every change to active,
// even if the previous frame did not request a redraw.
func (p *Player) Update(now time.Duration, active bool) (string, bool, error) {
	if now < p.last {
		return "", false, fmt.Errorf("playback clock went backwards")
	}
	p.last = now
	i := p.icon
	if i.back == 0 {
		// Line plays once per entry. A loop finishes its current cycle on leave.
		if active && !p.on && (!i.loops || !p.playing) {
			p.start = now
			p.playing = true
		}
		p.on = active
		t := now - p.start
		if t >= i.duration {
			if i.loops && active {
				p.start = now - t%i.duration
				t = now - p.start
			} else {
				p.playing = false
			}
		}
		if !p.playing {
			return i.rest, false, nil
		}
		s, err := i.FrameAt(t)
		return s, true, err
	}
	mu.Lock()
	defer mu.Unlock()
	vm, _ := runtimeOnce()
	v, err := i.update(goja.Undefined(), vm.ToValue(float64(now)/float64(time.Millisecond)), vm.ToValue(active), vm.ToValue(false))
	if err != nil {
		return "", false, err
	}
	obj := v.ToObject(vm)
	return obj.Get("svg").String(), obj.Get("running").ToBoolean(), nil
}
