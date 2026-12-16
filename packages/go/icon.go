// Package kubai renders animated Kubai Line icons as standalone SVG frames.
// The caller owns the clock, interaction state and reduced-motion policy.
package kubai

import (
	"math"
	"strconv"
	"strings"
	"time"
)

//go:generate node generate.mjs

// Icon is immutable and safe to share between goroutines.
type Icon struct {
	body   string
	ms     int
	tracks []track
}

// Duration is the length of one play.
func (i Icon) Duration() time.Duration { return time.Duration(i.ms) * time.Millisecond }

// SVG returns the resting icon. The stroke follows currentColor.
func (i Icon) SVG() string { return i.FrameAt(-1) }

// FrameAt renders one play, returning to rest outside [0, Duration()).
// A draw effect can start invisible, so use SVG for reduced motion.
func (i Icon) FrameAt(elapsed time.Duration) string {
	var b strings.Builder
	b.Grow(len(i.body) + 128)
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" fill="none">`)
	body := i.body
	active := elapsed >= 0 && elapsed < i.Duration()
	for {
		start, end, ok := strings.Cut(body, "@")
		b.WriteString(start)
		if !ok {
			break
		}
		var index string
		index, body, _ = strings.Cut(end, "@")
		if active {
			n, _ := strconv.Atoi(index)
			b.WriteString(i.tracks[n].attributes(float64(elapsed) / float64(time.Millisecond)))
		}
	}
	b.WriteString("</svg>")
	return b.String()
}

type track struct {
	kind                                 string
	ox, oy, out, degrees, radius, length float64
	x, y, r, s, sx, sy                   []float64
}

func number(x float64) string {
	if math.Abs(x) < 0.0005 {
		return "0"
	}
	return strings.TrimRight(strings.TrimRight(strconv.FormatFloat(x, 'f', 3, 64), "0"), ".")
}

func (p track) attributes(ms float64) string {
	var x, y, r float64
	sx, sy := 1.0, 1.0
	switch p.kind {
	case "keys":
		x = key(p.x, 0, ms, p.out)
		y = key(p.y, 0, ms, p.out)
		r = key(p.r, 0, ms, p.out)
		s := key(p.s, 1, ms, p.out)
		sx = s * key(p.sx, 1, ms, p.out)
		sy = s * key(p.sy, 1, ms, p.out)
	case "rotate":
		hz, z := 1.9, 0.5
		if math.Abs(p.degrees) >= 180 {
			hz, z = 1.25, 0.62
		}
		r = p.degrees * (1 - settle(ms/1000, hz, z))
	case "orbit":
		angle := 2 * math.Pi * inOut(ms/700)
		x = p.radius * math.Sin(angle)
		y = p.radius * (math.Cos(angle) - 1) * 0.9
	case "draw":
		w := easeOut(ms / 380)
		if w < 0.01 {
			return `stroke-opacity="0"`
		}
		return `stroke-dasharray="` + number(w*p.length) + ` 64"`
	}
	return `transform="translate(` + number(x+p.ox) + " " + number(y+p.oy) + ") rotate(" + number(r) + ") scale(" + number(sx) + " " + number(sy) + ") translate(" + strconv.FormatFloat(-p.ox, 'f', -1, 64) + " " + strconv.FormatFloat(-p.oy, 'f', -1, 64) + `)"`
}

// These curves follow packages/core/src/line-motion.js, including the spring home.
func settle(t, hz, z float64) float64 {
	w := 2 * math.Pi * hz
	wd := w * math.Sqrt(1-z*z)
	return math.Exp(-z*w*t) * (math.Cos(wd*t) + z*w/wd*math.Sin(wd*t))
}
func easeOut(t float64) float64 { return 1 - math.Pow(1-min(1, t), 3) }
func inOut(t float64) float64 {
	if t < 0.5 {
		return 4 * t * t * t
	}
	return 1 - math.Pow(2-2*t, 3)/2
}
func key(values []float64, rest, ms, out float64) float64 {
	n := len(values)
	if n == 0 || ms <= 0 {
		return rest
	}
	if ms >= out {
		return rest + (values[n-1]-rest)*settle((ms-out)/1000, 2.2, 0.55)
	}
	point := func(i int) float64 {
		if i == 0 {
			return rest
		}
		return values[i-1]
	}
	step := out / float64(n)
	a := min(n-1, int(ms/step))
	b := a + 1
	// Keep moving through adjacent keys until a hold or change of direction.
	d := point(b) - point(a)
	for a > 0 && d*(point(a)-point(a-1)) > 0 {
		a--
	}
	for b < n && d*(point(b+1)-point(b)) > 0 {
		b++
	}
	t := (ms - float64(a)*step) / (float64(b-a) * step)
	if a == 0 {
		t = easeOut(t)
	} else {
		t = inOut(t)
	}
	return point(a) + float64((point(b)-point(a))*t)
}
