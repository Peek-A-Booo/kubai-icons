package kubai

import (
	"bytes"
	"compress/flate"
	"encoding/base64"
	"encoding/json"
	"io"
	"strconv"
	"strings"
	"sync"
)

// The generated data. A family is a base icon and its badged and slashed composites, packed into one deflated, base64-encoded JSON blob (packages/go/generate.mjs): icon name to icon data.

// family decodes its blob the first time one of its icons is asked for. A family no icon function references is left out of the executable by the linker.
type family struct {
	once  sync.Once
	icons map[string]*Icon
}

func (f *family) icon(data, name string) *Icon {
	f.once.Do(func() { f.icons = decodeFamily(data) })
	return f.icons[name]
}

type iconData struct {
	Tone   string `json:"tone"`
	Tap    bool   `json:"tap"`
	Layout string `json:"layout"`
}

// decodeFamily panics on data in error: the data is generated and tested, so an error is a bug in this module, not in the program using it.
func decodeFamily(data string) map[string]*Icon {
	reader := flate.NewReaderDict(base64.NewDecoder(base64.StdEncoding, strings.NewReader(data)), []byte(layoutDictionary))
	defer reader.Close()
	raw, err := io.ReadAll(reader)
	if err != nil {
		panic("kubai: corrupt icon data: " + err.Error())
	}
	var m map[string]iconData
	if err := json.NewDecoder(bytes.NewReader(raw)).Decode(&m); err != nil {
		panic("kubai: corrupt icon data: " + err.Error())
	}
	out := make(map[string]*Icon, len(m))
	for name, d := range m {
		out[name] = &Icon{name: name, tone: d.Tone, tap: d.Tap, binding: motionBinding{layout: d.Layout}}
	}
	return out
}

// The markup of a pose is its definitions, then its layers in drawing order, each introduced by one of these markers (packages/go/layers.mjs). Layers alternate, plain first: every other layer holds a part that casts the drop shadow.
const (
	layerPlain  = '\x1e'
	layerShadow = '\x1f'
)

// A layer is a run of the icon's elements: a part that casts the drop shadow when shadow is set, or what lies between such parts.
type layer struct {
	body   string
	shadow bool
}

// splitLayers returns the definitions of a pose's markup and its layers.
func splitLayers(m string) (defs string, ls []layer) {
	i := strings.IndexAny(m, string([]rune{layerPlain, layerShadow}))
	if i < 0 {
		return "", []layer{{body: m}}
	}
	defs = m[:i]
	for rest := m[i:]; rest != ""; {
		shadow := rest[0] == layerShadow
		rest = rest[1:]
		j := strings.IndexAny(rest, string([]rune{layerPlain, layerShadow}))
		if j < 0 {
			j = len(rest)
		}
		ls = append(ls, layer{body: rest[:j], shadow: shadow})
		rest = rest[j:]
	}
	return defs, ls
}

// layerDocument keeps only the gradients, masks and clips referenced by this
// layer. Generated definitions are flat and independent. Preserve the complete
// document for unfamiliar syntax or references between definitions.
func layerDocument(defs, body string) []byte {
	full := func() []byte { return []byte(svgHead + defs + body + "</svg>") }
	if !strings.HasPrefix(defs, "<defs>") || strings.Contains(defs, "url(") || strings.Contains(defs, "href=") || strings.Contains(body, "href=") {
		return full()
	}
	if !strings.Contains(body, "url(") {
		return []byte(svgHead + body + "</svg>")
	}
	buf := make([]byte, 0, len(svgHead)+len(defs)+len(body)+6)
	buf = append(buf, svgHead+"<defs>"...)
	for rest := defs[len("<defs>"):]; rest != "</defs>"; {
		tag, attrs, ok := strings.Cut(rest, " ")
		switch tag {
		case "<linearGradient", "<mask", "<clipPath":
		default:
			return full()
		}
		if !ok || !strings.HasPrefix(attrs, `id="`) {
			return full()
		}
		id, _, closed := strings.Cut(attrs[4:], `"`)
		end := "</" + tag[1:] + ">"
		i := strings.Index(rest, end)
		if !closed || i < 0 {
			return full()
		}
		n := i + len(end)
		if strings.Contains(body, "url(#"+id+")") {
			buf = append(buf, rest[:n]...)
		}
		rest = rest[n:]
	}
	buf = append(buf, "</defs>"...)
	buf = append(buf, body...)
	return append(buf, "</svg>"...)
}

// whole returns a pose's markup as one drawing: the layers one after another.
func whole(m string) string {
	var out strings.Builder
	out.Grow(len(m))
	for {
		i := strings.IndexAny(m, "\x1e\x1f")
		if i < 0 {
			out.WriteString(m)
			return out.String()
		}
		out.WriteString(m[:i])
		m = m[i+1:]
	}
}

// layerCount returns the most layers a pose of the icon has.
func (ic *Icon) layerCount() int {
	n := 1
	for _, layout := range strings.Split(ic.binding.layout, "|") {
		n = max(n, strings.Count(layout, string(layerPlain))+strings.Count(layout, string(layerShadow)))
	}
	return n
}

// fmtNum writes n with at most three decimals, as upstream rounds its geometry.
func fmtNum(b []byte, n float64) []byte {
	b = strconv.AppendFloat(b, float64(int64(n*1000+copysignHalf(n)))/1000, 'f', -1, 64)
	return b
}

func copysignHalf(n float64) float64 {
	if n < 0 {
		return -0.5
	}
	return 0.5
}
