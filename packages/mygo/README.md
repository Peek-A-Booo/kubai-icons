<p align="center"><img src="assets/logo.png" width="128" alt="" /></p>

# Kubai Icons for MyGo

[![CI](https://github.com/kubai087/kubai-icons/actions/workflows/ci.yml/badge.svg)](https://github.com/kubai087/kubai-icons/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/kubai087/kubai-icons/packages/mygo/kubai.svg)](https://pkg.go.dev/github.com/kubai087/kubai-icons/packages/mygo/kubai)

English · [简体中文](README.zh-CN.md)

The icons of [Kubai Icons](https://icons.kubai.design/) in all three styles, 3,100+ layered, 1,450 line and 814 two-tone, for [MyGo](https://github.com/egoist/mygo) native UI, moving on hover as they do on the web: a folder opens, an envelope unseals, a calendar turns to the next day. MyGo draws them itself, with no web view.

![Icons playing their hover motion, drawn by MyGo](assets/motion.gif)

Written by [@houko](https://github.com/houko) (小莫) as [yldm-tech/mygo-kubai-icons](https://github.com/yldm-tech/mygo-kubai-icons), the first Go port of the icons, and now part of the Kubai Icons repository, next to [Kubai Icons for NSGo](../nsgo). See [Credits](#credits).

## Install

```sh
go get github.com/kubai087/kubai-icons/packages/mygo/kubai@latest
```

Requires Go 1.27.3 and MyGo v0.8.3 or later, as MyGo does. The module's versions are those of the npm packages (tags `packages/mygo/vX.Y.Z`), so a version holds the icons of the same Kubai Icons release; `go get` the module `@latest` again to upgrade.

## Use

Each icon is a function returning a shared `*kubai.Icon`. `View` shows it and plays its motion while the pointer is over it:

```go
import (
	"github.com/egoist/mygo/ui"
	"github.com/kubai087/kubai-icons/packages/mygo/kubai"
)

func sidebar(c *ui.Context) {
	ui.Row(c).Gap(8).Children(func() {
		kubai.Folder().View(c, kubai.Options{Size: 24})
		ui.Text(c, "Documents")
	})
}
```

Names follow upstream's ids in MixedCaps: `folder-plus` is `FolderPlus`, `wifi-off` is `WifiOff`. Every base icon is followed by its badged composites (`FolderCheck`, `BellX`) and, where upstream has one, a slashed `-off` version.

### Options

| Field | Effect |
|---|---|
| `Size` | Side of the icon's canvas in DIPs, 24 by default. The shadow reaches a little past it. |
| `Color` | The accent every colour of the icon derives from, `kubai.DefaultColor` (#5393FF) by default. |
| `Variant` | `kubai.Color`, or `kubai.Soft` for the clear look. |
| `BadgeColor`, `SemanticBadge` | Ink of a corner badge's disc, or each badge's own colour: green for add, red for remove. |
| `Hovered` | Plays the motion as if hovered, so a parent can drive it: `Options{Hovered: row.Hovered()}`. |
| `Still` | Ignores the pointer. |
| `Active` | The toggled state of an icon a click toggles (`Icon.Tap()`), such as a saved bookmark. |
| `NoShadow` | Leaves out the drop shadow. |
| `Label` | Names the icon for assistive technology; without one it is a decoration. |

Motion follows MyGo's reduced-motion preference.

For places that take an SVG rather than an element, such as a menu or tray icon, `Icon.SVG(options, hovered)` returns a `*ui.SVG` of the rest pose or the end of the hover, without the shadow.

### Binary size

Unused icons are left out of the executable. A base icon and its composites share one compressed blob, 1.2 KB at the median and under 16 KB at most, decoded the first time one of them is shown. Package `all` lists every icon by name for galleries and pickers; importing it keeps all of them, which made a test program 3.3 MB larger.

## Line and two-tone icons

The `line` and `duotone` packages hold the 1,450 line icons and 814 two-tone icons. They work like `kubai`: each icon is a function named as on the website, and `View` plays its motion on hover.

```go
import (
    "github.com/kubai087/kubai-icons/packages/mygo/duotone"
    "github.com/kubai087/kubai-icons/packages/mygo/line"
)

outline := line.Camera().View(c, line.Options{Size: 24})
filled := line.Camera().View(c, line.Options{Size: 24, Variant: line.Fill})
tinted := line.Camera().View(c, line.Options{Size: 24, Variant: line.SolidTint, StrokeWidth: 1.5})
twoTone := duotone.Camera().View(c, duotone.Options{Size: 24})
```

Line icons come in the same four variants as on the web, `line.Outline` (the default), `line.LineDuo`, `line.Fill` and `line.SolidTint`, chosen with `Variant`, and at any stroke width above 0 with `StrokeWidth` (2 by default). `Color` sets the stroke color (black by default) or the two-tone accent (#5A76F2 by default); the light tones are mixed from it as on the web unless you set `Light` (a two-tone icon's body, a line-duo icon's light parts) or `FillColor` (a solid-tint icon's areas). `BadgeColor` sets the corner badge, which takes `Color` by default, and `SemanticBadge: true` inks a line icon's badge in its meaning's color, green for add and red for remove. `Still: true` turns off the motion on hover, and `SVG(options, false)` returns an icon at rest. A two-tone icon holds its hover pose until the pointer leaves; a line motion plays once, and looping ones repeat while the pointer stays.

## Gallery

Run the gallery example natively:

```sh
go run github.com/kubai087/kubai-icons/packages/mygo/examples/gallery@latest
```

It starts on the base icons, with each one's badged and slashed versions in its details; a search looks through every version, and the switch shows them all in the grid. Browse by category, search by name (Chinese names too, `all.Entry.Zh`), pick an accent, the soft look and a size, and hover an icon to play it. The icons in view also play on their own, one after another, and choosing one, with a click, a tap or the arrows, plays it once. Click one for a large preview that plays its motion on its own, its Go code with those settings and its badged and slashed versions. It speaks Chinese or English after the system or browser, and holds still where the system asks for less motion. It also builds for the browser (`GOOS=js GOARCH=wasm`), where a link can open an icon or a search: `?icon=folder-plus`, `?q=文件夹`, `?soft`, `?size=48`, `?all` for every version.

![The gallery example](assets/gallery.png)

## How it works

The [generator](../go/generate.mjs) uses [Movo v0.2.2](https://github.com/SoaringLabs/movo/releases/tag/v0.2.2) to compile individually linked Layered motion programs. It compresses native layer layouts by icon family. Each view owns its playback state and can reverse from its last pose. Static SVGs use the same programs.

The markup holds no filters, since MyGo draws none. Each part upstream casts the drop shadow from starts a layer of its own ([`packages/go/layers.mjs`](../go/layers.mjs)), and the package draws a pose's layers one by one into one bitmap, each such layer over its shadow, blurred at upstream's offset and opacity, so that a part's shadow falls on the parts drawn before it as on the web, and a screen of icons costs one texture each. The inner highlight along the top edge of bodies is a band of white cut to the shape by a mask ([`packages/go/highlight.mjs`](../go/highlight.mjs)).

During playback, `View` uses the duration and easing from `Motion` and requests repaints with `Painter.AnimationFrame`. If the shared drawing budget is exhausted, the view retains its last bitmap and retries on the next frame.

The line and two-tone packages are generated by [`packages/go/flat.mjs`](../go/flat.mjs) in another way: they hold each icon's shapes and its motion as the library defines them, and work out every frame at run time with a Go port of the library's motion code ([`packages/go/flat`](../go/flat)), so springs, loops and parts that start one after another move as on the web. A test compares their poses with the library's own over time.

## Differences from upstream

MyGo's SVG renderer draws no filters and no text, so:

- The faint inner highlight along the top edge of bodies has a hard edge where upstream's fades out.
- The text in a few dozen icons (such as `calendar`, `languages`, `quiz` and `ruby-text`, and their composites) is drawn as glyph outlines from Go Bold, which differs a little from the system font upstream uses; the CJK glyphs, 文 and 字, are drawn by hand in strokes of the same weight.
- Keyboard focus does not play the motion by itself; pass `Hovered` from the focused control.

To compare the two, `internal/compare/compare.sh` renders icons with upstream's code through `rsvg-convert` and with this port through MyGo, side by side.

## Layout

| Path | What it holds |
|---|---|
| `kubai/` | The package: the runtime (`kubai.go`, `shadow.go`, and `movo_gen.go`, `data_gen.go` and `color_gen.go`, copied from [`packages/go/shared`](../go/shared), which the NSGo package shares) and the generated icons (`icons_gen.go`). |
| `all/` | Every layered icon by name, for galleries and pickers. |
| `line/`, `duotone/` | The line and two-tone icons (`icons_gen.go`). |
| `internal/motiondata/` | Generated Layered motion programs. |
| `internal/flat/` | Their runtime, copied from [`packages/go/flat`](../go/flat), next to the MyGo view (`view.go`). |
| `examples/gallery/` | The native gallery. |
| `gen/glyphs/` | Writes the glyph table, [`packages/go/glyphs.json`](../go/glyphs.json). |
| `internal/compare/` | Scripts that render this port and upstream side by side, and the motion GIF. |
| `internal/brand/` | Draws the logo and the social preview with this package into `assets/`: `go run ./internal/brand`. |
| `licenses/` | Licences of the icons and the Go fonts. |

## Regenerate

From the repository's root:

```sh
node packages/go/generate.mjs --target mygo
(cd packages/mygo && go test ./...)
```

The icons are generated from the icons in this repository. A pull request that changes icons need not commit the generated files: CI generates them afresh and tests them, and each release's version pull request commits them. `go run ./gen/glyphs > ../go/glyphs.json` rebuilds the glyph table; a character an icon uses that the table lacks fails the generator.

## Release

The package is released with the npm packages: when a release is published, the repository's release workflow tags `packages/mygo/vX.Y.Z` at the npm version, which is all a Go module needs.

## License

MIT for this module's code ([LICENSE](LICENSE)). The icons are from Kubai Icons, MIT licensed by Kubai087 and the Kubai Icons contributors ([licenses/kubai-icons.txt](licenses/kubai-icons.txt)). The glyph outlines come from the Go fonts by Bigelow & Holmes ([licenses/go-fonts.txt](licenses/go-fonts.txt)).

## Credits

Kubai Icons for MyGo was written by [@houko](https://github.com/houko) (小莫, [@suzukaze_haduki](https://x.com/suzukaze_haduki)): the generator that renders every icon with the library's own code at keyframes along its motion, the runtime, the shadow, the glyph table and the gallery. Its history up to the move is kept in this repository. You can [sponsor houko](https://github.com/sponsors/houko) on GitHub.

The line and two-tone packages were written by [@Peek-A-Booo](https://github.com/Peek-A-Booo) (Ethan), who ported the library's motion code to Go ([#243](https://github.com/kubai087/kubai-icons/pull/243)).

## Related

- [Kubai Icons](https://icons.kubai.design/): the original icons, for React, Vue and SVG.
- [MyGo](https://mygo.run/): desktop apps in Go, with native UI or a web frontend.
- [Awesome MyGo](https://awesomemygo.dev/): apps, UI components, plugins and docs for MyGo.
- [AI Logo](https://ailogo.yldm.ai/): AI and service brand icons for React, Go and CDN.
