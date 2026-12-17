// Loaded into the toolkit package by audit.py via go test -overlay.
package kubai

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"testing"
)

var layerRef = regexp.MustCompile(`url\(#([^)]+)\)`)

type auditRow struct {
	Icon, Layout string
	Poses        []struct {
		Hover, Active bool
		U             float64
		Hash          string
	}
}

func auditIcon(row auditRow, icon *Icon) (reason string) {
	defer func() {
		if x := recover(); x != nil {
			reason = fmt.Sprintf("panic: %v", x)
		}
	}()
	pose := icon.binding.newPlayer()
	var hover, active bool
	for i, ref := range row.Poses {
		if ref.Hover != hover || ref.Active != active {
			hover, active = ref.Hover, ref.Active
			pose.Begin(hover, active)
		}
		pose.SampleEased(ref.U)
		markup := projectPose(icon.binding.layout, pose)
		if fmt.Sprintf("%x", sha256.Sum256([]byte(markup))) != ref.Hash {
			return fmt.Sprintf("markup mismatch frame=%d u=%g", i, ref.U)
		}
		// First and last frames of the opening sweep are the public SVG endpoints.
		if i == 0 || i == 4 {
			key := newFrameKey(icon.paint(Options{}), ref.U, 0, false)
			if icon.projected(key) != markup {
				return fmt.Sprintf("static mismatch frame=%d", i)
			}
		}
		painted := icon.paint(Options{}).fill(markup)
		defs, parts := splitLayers(painted)
		for _, part := range parts {
			document := string(layerDocument(defs, part.body))
			for _, match := range layerRef.FindAllStringSubmatch(part.body, -1) {
				id := `id="` + match[1] + `"`
				if strings.Contains(defs, id) && !strings.Contains(document, id) {
					return "lost layer definition " + id
				}
			}
		}
		auditParse(painted)
	}
	return ""
}

func TestMotionCatalog(t *testing.T) {
	f, err := os.Open(os.Getenv("AUDIT_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := json.NewDecoder(f)
	seen := map[string]bool{}
	for {
		var row auditRow
		if err := d.Decode(&row); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		if seen[row.Icon] || auditFactories[row.Icon] == nil {
			t.Fatal(row.Icon)
		}
		icon := auditFactories[row.Icon]()
		if icon.Name() != row.Icon || icon.binding.newPlayer == nil || icon.binding.layout != row.Layout {
			t.Fatal("unexpected binding", row.Icon)
		}
		for _, palette := range []paint{newPaint(ref, false, ""), newPaint(rgb{236, 72, 153}, true, "#22CC88")} {
			if palette.fill(row.Layout) != palette.referenceFill(row.Layout) {
				t.Fatal("paint mismatch", row.Icon)
			}
		}
		if len(row.Poses) != 14 {
			t.Fatal(row.Icon)
		}
		if reason := auditIcon(row, icon); reason != "" {
			t.Fatal(row.Icon, reason)
		}
		seen[row.Icon] = true
	}
	if len(seen) != len(auditFactories) {
		t.Fatal(len(seen))
	}
}

// Web updates an existing DOM, while the native layer is built from scratch.
// Compare only after exact comparison fails. Transform order within a tag
// is immaterial. A path without geometry or with zero opacity cannot paint.
var pathTag = regexp.MustCompile(`<path [^>]+/>`)
var transformAttr = regexp.MustCompile(` transform="[^"]*"`)

func canonicalPaths(markup string) string {
	return pathTag.ReplaceAllStringFunc(markup, func(tag string) string {
		transform := transformAttr.FindString(tag)
		if transform == "" {
			return tag
		}
		tag = strings.Replace(tag, transform, "", 1)
		if strings.Contains(tag, ` d=""`) || strings.Contains(tag, ` opacity="0"`) {
			return tag
		}
		return strings.TrimSuffix(tag, "/>") + transform + "/>"
	})
}

func TestCatalogWeb(t *testing.T) {
	icons := map[string]*Icon{}
	for _, name := range strings.Split(os.Getenv("AUDIT_IDS"), ",") {
		factory := auditFactories[name]
		if factory == nil {
			t.Fatal("unknown icon", name)
		}
		icon := factory()
		if icon.binding.newPlayer == nil {
			t.Fatal("missing binding", name)
		}
		icons[name] = icon
	}
	normalized := 0
	replayWeb(t, icons, func(got, want string) bool {
		if got == want {
			return true
		}
		normalized++
		return canonicalPaths(got) == canonicalPaths(want)
	})
	t.Logf("%d frames required path normalization", normalized)
}

var (
	tintToken = regexp.MustCompile(`\{t(#[0-9A-Fa-f]{6})(?:b(#[0-9A-Fa-f]{6})|([ce]))\}`)
	pureToken = regexp.MustCompile(`\{p(#[0-9A-Fa-f]{6})\}`)
)

// Keep the original regexp implementation as an independent catalog oracle.
func (p paint) referenceFill(s string) string {
	if !strings.Contains(s, "{") {
		return s
	}
	s = tintToken.ReplaceAllStringFunc(s, func(m string) string {
		g := tintToken.FindStringSubmatch(m)
		switch {
		case g[2] != "":
			ink := g[2]
			if p.badge != "" {
				ink = p.badge
			}
			return tint(g[1], parseHex(ink))
		case g[3] == "e":
			return tint(g[1], p.e)
		default:
			return tint(g[1], p.c)
		}
	})
	s = pureToken.ReplaceAllStringFunc(s, func(m string) string {
		base := m[2:9]
		if p.deep {
			return soften(parseHex(base), 0.72).hex()
		}
		return base
	})
	white := "#FFFFFF"
	if p.deep {
		white = tint("#2F6FE0", p.e)
	}
	s = strings.ReplaceAll(s, "{w}", white)
	return strings.ReplaceAll(s, "{S}", tint("#8AB6FF", p.c))
}
