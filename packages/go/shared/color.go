package kubai

import (
	"math"
	"strconv"
	"strings"
)

// Every colour in an icon is written against the reference blue #5393FF and moved to the chosen accent by its relative lightness, as upstream's color.js does.

var ref = [3]float64{83, 147, 255}

// defaultHex is the accent icons take when Options.Color is unset; each package's DefaultColor holds it in its UI toolkit's colour type.
const defaultHex = "#5393FF"

type rgb [3]float64

func parseHex(h string) rgb {
	var c rgb
	for i := range 3 {
		v, _ := strconv.ParseUint(h[1+2*i:3+2*i], 16, 8)
		c[i] = float64(v)
	}
	return c
}

func (c rgb) hex() string {
	const digits = "0123456789ABCDEF"
	b := [7]byte{'#'}
	for i, v := range c {
		n := uint8(math.Max(0, math.Min(255, math.Round(v))))
		b[1+2*i], b[2+2*i] = digits[n>>4], digits[n&15]
	}
	return string(b[:])
}

// tint moves the reference colour src to the accent sel.
func tint(src string, sel rgb) string {
	s := parseHex(src)
	var out rgb
	for i := range 3 {
		var amt float64
		if i == 2 {
			amt = (s[0] - ref[0]) / (255 - ref[0])
		} else {
			amt = (s[i] - ref[i]) / (255 - ref[i])
		}
		if amt >= 0 {
			out[i] = sel[i] + (255-sel[i])*amt
		} else {
			out[i] = sel[i] * (1 + amt)
		}
	}
	return out.hex()
}

// soften lifts a colour toward white by k.
func soften(c rgb, k float64) rgb {
	for i, v := range c {
		c[i] = v + (255-v)*k
	}
	return c
}

// paint is the resolved colours of one accent, variant and badge ink.
type paint struct {
	c, e  rgb
	deep  bool
	badge string // a hex ink for every badge, or "" for each badge's own default
}

// newPaint resolves the colours of accent a, in the soft look when soft, with every badge inked in badge (a hex colour) or, when "", in each badge's own default.
func newPaint(a rgb, soft bool, badge string) paint {
	if soft {
		var e rgb
		for i, x := range a {
			e[i] = x * 0.84
		}
		return paint{c: soften(a, 0.1), e: e, deep: true, badge: badge}
	}
	return paint{c: a, e: a, badge: badge}
}

// fill resolves the colour tokens of generated markup, as upstream's fillTemplate does: {t<src>c} and {t<src>e} tint a reference colour to the fill or the edge accent, {t<src>b<ink>} to a badge's ink, {p<base>} is the light top of a pure gradient, {w} the white of marks and {S} the shadow.
func (p paint) fill(s string) string {
	if !strings.Contains(s, "{") {
		return s
	}
	// All tokens are emitted by the trusted renderer. Scan once and
	// write directly into the final buffer, including repeated colors.
	var out strings.Builder
	out.Grow(len(s))
	for {
		before, rest, ok := strings.Cut(s, "{")
		out.WriteString(before)
		if !ok {
			return out.String()
		}
		token, tail, closed := strings.Cut(rest, "}")
		if !closed {
			panic("unterminated paint token")
		}
		s = tail
		switch {
		case token == "w":
			if p.deep {
				out.WriteString(tint("#2F6FE0", p.e))
			} else {
				out.WriteString("#FFFFFF")
			}
		case token == "S":
			out.WriteString(tint("#8AB6FF", p.c))
		case len(token) == 11 && strings.HasPrefix(token, "p{t") && strings.HasPrefix(s, "}"):
			ink := p.c
			if token[10] == 'e' {
				ink = p.e
			}
			base := tint(token[3:10], ink)
			if p.deep {
				base = soften(parseHex(base), 0.72).hex()
			}
			out.WriteString(base)
			s = s[1:]
		case len(token) == 8 && token[0] == 'p':
			if p.deep {
				out.WriteString(soften(parseHex(token[1:]), 0.72).hex())
			} else {
				out.WriteString(token[1:])
			}
		case len(token) == 9 && token[0] == 't':
			ink := p.c
			if token[8] == 'e' {
				ink = p.e
			}
			out.WriteString(tint(token[1:8], ink))
		case len(token) == 16 && token[0] == 't' && token[8] == 'b':
			ink := p.badge
			if ink == "" {
				ink = token[9:]
			}
			out.WriteString(tint(token[1:8], parseHex(ink)))
		default:
			panic("invalid paint token: " + token)
		}
	}
}
