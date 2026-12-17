package kubai

import (
	"strconv"
	"strings"
	"sync"
	"time"

	movo "github.com/SoaringLabs/movo/kubai/motion"
)

// Each generated constructor references only its own Movo programs. The
// shared icon owns immutable wiring, never a mutable player's clock or pose.
type motionBinding struct {
	once      sync.Once
	newPlayer func() *movo.Pose
	layout    string
}

func (ic *Icon) bindMotion(makePlayer func() *movo.Pose) *Icon {
	ic.binding.once.Do(func() { ic.binding.newPlayer = makePlayer })
	return ic
}

// Static SVG calls and settled layers use the same program as live views.
func (ic *Icon) projected(k frameKey) string {
	player := ic.binding.newPlayer()
	if k.v == 0 && k.a == 0 {
		return projectPose(ic.binding.layout, player)
	}
	active := ic.tap && k.a >= 512
	if active {
		player.Begin(false, true)
		player.SampleEased(1)
	}
	player.Begin(true, active)
	v := float64(k.v) / 1024
	if k.out {
		player.SampleEased(1)
		player.Begin(false, active)
		v = 1 - v
	}
	player.SampleEased(v)
	return projectPose(ic.binding.layout, player)
}

type playback struct {
	icon                   *Icon
	player                 *movo.Pose
	changed                time.Time
	hover, active, running bool
	markup                 string
}

func (m *playback) input(ic *Icon, now time.Time, h, a, still bool) {
	a = ic.tap && a
	if m.icon != ic {
		*m = playback{icon: ic}
		still = true
	}
	if m.hover == h && m.active == a && (!still || !m.running) {
		return
	}
	m.hover, m.active, m.changed, m.running = h, a, now, true
	if m.player == nil {
		m.player = ic.binding.newPlayer()
	}
	m.player.Begin(h, a)
	if still {
		m.player.SampleEased(1)
		m.running = false
		m.markup = ""
	}
}

func (m *playback) sample(at time.Time, duration time.Duration, ease func(float32) float32) string {
	if m.running && (duration <= 0 || at.After(m.changed)) {
		u := 1.
		if duration > 0 {
			u = min(1, float64(at.Sub(m.changed))/float64(duration))
		}
		if ease == nil || u >= 1 {
			m.player.Sample(u)
		} else {
			m.player.SampleEased(float64(ease(float32(u))))
		}
		m.running = u < 1
		m.markup = ""
	}
	if m.markup == "" {
		if m.player == nil {
			m.markup = m.icon.projected(frameKey{})
		} else {
			m.markup = projectPose(m.icon.binding.layout, m.player)
			if !m.running && !m.hover && !m.icon.tap {
				m.player = nil
			}
		}
	}
	return m.markup
}

func projectPose(layout string, p *movo.Pose) string {
	if strings.HasPrefix(layout, "?") {
		key, branches, _ := strings.Cut(layout[1:], "|")
		name, attr, _ := strings.Cut(key, ".")
		off, on, ok := strings.Cut(branches, "|")
		value, found := p.Attr(name, attr)
		if !ok || !found {
			panic("invalid conditional layout")
		}
		layout = off
		if value != "" {
			layout = on
		}
	}
	var out strings.Builder
	out.Grow(len(layout) + 128)
	for {
		literal, rest, found := strings.Cut(layout, "@")
		out.WriteString(literal)
		if !found {
			return out.String()
		}
		key, tail, ok := strings.Cut(rest, "@")
		name, attr, split := strings.Cut(key, ".")
		if !ok || !split {
			panic("invalid motion template")
		}
		layout = tail

		switch attr {
		case "left", "right":
			cx, ok := p.Number(name, "cx")
			r, valid := p.Number(name, "r")
			if !ok || !valid {
				panic("invalid badge " + key)
			}
			if attr == "left" {
				r = -r
			}
			out.Write(fmtNum(nil, cx+r))
		default:
			field, delta, shift := strings.Cut(attr, ":")
			v, ok := p.Attr(name, field)
			if delta == "optional" {
				if ok {
					out.WriteString(` transform="`)
					out.WriteString(v)
					out.WriteByte('"')
				}
				continue
			}
			if !ok {
				panic("missing motion attribute " + key)
			}
			if shift {
				offset, clip, normalized := strings.Cut(delta, ":")
				if offset == "glyph" {
					y, valid := p.Number(name, field)
					delta, err := strconv.ParseFloat(clip, 64)
					if !valid || err != nil {
						panic("invalid glyph baseline")
					}
					// Round the exact binary sum to three decimal places. Multiplying
					// by 1000 first can move a value onto a rounding boundary.
					text := strconv.FormatFloat(y+delta, 'f', 3, 64)
					out.WriteString(strings.TrimSuffix(strings.TrimRight(text, "0"), "."))
					continue
				}
				dy, err := strconv.ParseFloat(offset, 64)
				if err != nil {
					panic(err)
				}
				if normalized {
					writeClip(&out, v, dy, clip)
				} else {
					writeShifted(&out, v, dy)
				}
			} else {
				out.WriteString(v)
			}
		}
	}
}

// Mirrors highlight.mjs for canonical absolute paths. Arc radii and flags
// stay unchanged. Only the endpoint of an arc moves down.
func writeShifted(out *strings.Builder, d string, dy float64) {
	var buf [32]byte
	var cmd byte
	var x string
	var yShifted float64
	var i int
	for len(d) > 0 {
		switch d[0] {
		case 'H', 'V':
			cmd, i = d[0], 0
			out.WriteByte('L')
			if cmd == 'V' {
				out.WriteString(x)
				out.WriteByte(' ')
			}
			d = d[1:]
		case 'M', 'L', 'Q', 'C', 'A', 'Z':
			cmd, i = d[0], 0
			out.WriteByte(cmd)
			d = d[1:]
		case ' ':
			out.WriteByte(' ')
			d = d[1:]
		default:
			n := strings.IndexAny(d, " MLHVQCAZ")
			if n < 0 {
				n = len(d)
			}
			if cmd == 'V' || cmd == 'A' && i == 6 || cmd != 'A' && i%2 == 1 {
				y, err := strconv.ParseFloat(d[:n], 64)
				if err != nil {
					panic(err)
				}
				yShifted = y + dy
				out.Write(fmtNum(buf[:0], yShifted))
			} else {
				x = d[:n]
				out.WriteString(x)
				if cmd == 'H' {
					out.WriteByte(' ')
					out.Write(fmtNum(buf[:0], yShifted))
				}
			}
			i++
			d = d[n:]
		}
	}
}

// A native clip can select a single subpath and reverse its bounding
// rectangle as a flap turns over. Normalize H/V even at zero offset.
func writeClip(out *strings.Builder, d string, dy float64, spec string) {
	index, region, _ := strings.Cut(spec, ":")
	part, err := strconv.Atoi(index)
	if err != nil || part < 0 {
		panic("invalid clip index")
	}
	if region == "icon" && d == "" {
		out.WriteString("M0 -3H31V28H0Z")
		return
	}
	for i := 0; i < part; i++ {
		next := strings.IndexByte(d[1:], 'M')
		if next < 0 {
			panic("missing subpath")
		}
		d = d[next+1:]
	}
	if next := strings.IndexByte(d[1:], 'M'); next >= 0 {
		d = d[:next+1]
	}
	var path strings.Builder
	writeShifted(&path, d, dy)
	switch region {
	case "band":
		if negativeWinding(path.String()) {
			out.WriteString("M-40 -40H71V69H-40Z")
		} else {
			out.WriteString("M-40 -40V69H71V-40Z")
		}
	case "icon":
		out.WriteString("M0 -3V28H31V-3Z")
	case "":
	default:
		panic("invalid clip region")
	}
	out.WriteString(path.String())
}

// Match masks.mjs area sampling for the moving clips in this catalog.
// Arc-only clips are circles made from two equal half arcs.
func negativeWinding(d string) bool {
	var x, y, sx, sy, sum float64
	add := func(a, b float64) { sum += x*b - a*y; x, y = a, b }
	for len(d) > 0 {
		cmd := d[0]
		d = d[1:]
		end := strings.IndexAny(d, "MLQAZ")
		if end < 0 {
			end = len(d)
		}
		var args [7]float64
		for i, token := range strings.Fields(d[:end]) {
			v, err := strconv.ParseFloat(token, 64)
			if err != nil {
				panic(err)
			}
			args[i] = v
		}
		d = d[end:]
		switch cmd {
		case 'M':
			x, y = args[0], args[1]
			sx, sy = x, y
		case 'L':
			add(args[0], args[1])
		case 'Q':
			ax, ay := x, y
			for i := 1; i <= 8; i++ {
				t := float64(i) / 8
				quad := func(a, b, c float64) float64 { u := a + (b-a)*t; return u + (b+(c-b)*t-u)*t }
				add(quad(ax, args[0], args[2]), quad(ay, args[1], args[3]))
			}
		case 'A':
			return args[0] > 0 && args[1] > 0 && args[4] == 0 && (args[5] != x || args[6] != y)
		case 'Z':
		default:
			panic("unsupported moving clip")
		}
	}
	return sum+(x*sy-sx*y) < 0
}
