# Kubai Icons for NSGo

[![CI](https://github.com/kubai087/kubai-icons/actions/workflows/ci.yml/badge.svg)](https://github.com/kubai087/kubai-icons/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/kubai087/kubai-icons/packages/nsgo/kubai.svg)](https://pkg.go.dev/github.com/kubai087/kubai-icons/packages/nsgo/kubai)

English · [简体中文](README.zh-CN.md)

The icons of [Kubai Icons](https://icons.kubai.design/) in all three styles, 3,100+ layered, 1,450 line and 814 two-tone, for [NSGo](https://github.com/nsgo-dev/nsgo) native UI, moving on hover as they do on the web: a folder opens, an envelope unseals, a calendar turns to the next day. The platform draws them through NSGo, with no web view, on every target NSGo builds for.

It shares its generator and the core of its runtime with [Kubai Icons for MyGo](../mygo), written by [@houko](https://github.com/houko). The line and two-tone packages were written by [@Peek-A-Booo](https://github.com/Peek-A-Booo) (Ethan), who ported the library's motion code to Go ([#243](https://github.com/kubai087/kubai-icons/pull/243)).

## Install

```sh
go get github.com/kubai087/kubai-icons/packages/nsgo/kubai@latest
```

Requires Go 1.27.5 and NSGo v0.6.0 or later. The module's versions are those of the npm packages (tags `packages/nsgo/vX.Y.Z`), so a version holds the icons of the same Kubai Icons release.

## Use

Each icon is a function returning a shared `*kubai.Icon`. `View` returns a node that shows it and plays its motion while the mouse is over it:

```go
import (
	"github.com/kubai087/kubai-icons/packages/nsgo/kubai"
	"github.com/nsgo-dev/nsgo/core"
)

func sidebarRow(cx *core.Scope) core.Node {
	return core.View{Class: "flex-row items-center gap-2", Children: []core.Node{
		kubai.Folder().View(kubai.Options{Size: 24}),
		core.Text{Content: "Documents"},
	}}
}
```

Names follow the icons' ids in MixedCaps: `folder-plus` is `FolderPlus`, `wifi-off` is `WifiOff`. Every base icon is followed by its badged composites (`FolderCheck`, `BellX`) and, where there is one, a slashed `-off` version.

### Options

| Field | Effect |
|---|---|
| `Size` | Side of the icon's canvas in points, 24 by default. The shadow reaches a little past it without taking space in the layout. |
| `Color`, `ColorFunc` | The accent every colour of the icon derives from, `kubai.DefaultColor` (#5393FF) by default. `ColorFunc` is followed as it changes, for a theme. |
| `Variant` | `kubai.Color`, or `kubai.Soft` for the clear look. |
| `BadgeColor`, `SemanticBadge` | Ink of a corner badge's disc, or each badge's own colour: green for add, red for remove. |
| `Hovered` | A function the motion follows as if hovered, so a parent can drive it, such as a button the mouse is over. |
| `Still` | Ignores the mouse. |
| `Active` | A function giving the toggled state of an icon a click toggles (`Icon.Tap()`), such as a saved bookmark. |
| `NoShadow` | Leaves out the drop shadow. |
| `Label` | Names the icon for assistive technology; without one it is a decoration. |
| `TestID` | Names the icon's view for `nsgotest`. |

The motion steps on the display's frames and jumps straight to its end when the system asks for less motion. For a canvas, a menu or a tray icon, `Icon.SVG(options, hovered)` returns a `*core.SVG` of the rest pose or the end of the hover, without the shadow.

Unused icons are left out of the executable. A base icon and its composites share one compressed blob, decoded the first time one of them is shown. Package `all` lists every icon by name for galleries and pickers; importing it keeps all of them.

## Line and two-tone icons

The `line` and `duotone` packages hold the 1,450 line icons and 814 two-tone icons. They work like `kubai`: each icon is a function named as on the website, and `View` plays its motion on hover.

```go
import (
    "github.com/kubai087/kubai-icons/packages/nsgo/duotone"
    "github.com/kubai087/kubai-icons/packages/nsgo/line"
)

outline := line.Camera().View(line.Options{Size: 24})
filled := line.Camera().View(line.Options{Size: 24, Variant: line.Fill})
tinted := line.Camera().View(line.Options{Size: 24, Variant: line.SolidTint, StrokeWidth: 1.5})
twoTone := duotone.Camera().View(duotone.Options{Size: 24})
```

Line icons come in the same four variants as on the web, `line.Outline` (the default), `line.LineDuo`, `line.Fill` and `line.SolidTint`, chosen with `Variant`, and at any stroke width above 0 with `StrokeWidth` (2 by default). `Color` sets the stroke color (black by default) or the two-tone accent (#5A76F2 by default); the light tones are mixed from it as on the web unless you set `Light` (a two-tone icon's body, a line-duo icon's light parts) or `FillColor` (a solid-tint icon's areas). `BadgeColor` sets the corner badge, which takes `Color` by default, and `SemanticBadge: true` inks a line icon's badge in its meaning's color, green for add and red for remove. `Still: true` turns off the motion on hover, and `SVG(options, false)` returns an icon at rest. A two-tone icon holds its hover pose until the pointer leaves; a line motion plays once, and looping ones repeat while the pointer stays.

## Gallery

```sh
go run github.com/kubai087/kubai-icons/packages/nsgo/examples/gallery@latest
```

Pick a category, an accent and the soft look, and move the mouse over an icon to play it. Its test, run on a platform with `nsgo test -target macos ./examples/gallery`, saves screenshots of each step.

## How it works

The [generator](../go/generate.mjs) uses [Movo v0.2.2](https://github.com/SoaringLabs/movo/releases/tag/v0.2.2) to compile individually linked Layered motion programs. It compresses native layer layouts by icon family. Each view owns its playback state and can reverse from its last pose. Static SVGs use the same programs.

The line and two-tone packages are generated by [`packages/go/flat.mjs`](../go/flat.mjs) in another way: they hold each icon's shapes and its motion as the library defines them, and work out every frame at run time with a Go port of the library's motion code ([`packages/go/flat`](../go/flat)), so springs, loops and parts that start one after another move as on the web. A test compares their poses with the library's own over time.

## Differences from the web

NSGo's SVG renderer draws no masks and no filters, so:

- In the layered icons, the masks the icons cut with, the outer half of an outline's stroke and the gap round a corner badge, are turned into clip paths by the generator ([`packages/go/masks.mjs`](../go/masks.mjs)). Compared pixel by pixel, the poses with masks draw the same, except that the UFO's beam ends at a hard edge instead of fading out.
- In the line and two-tone icons, the cutouts, such as the gap where one stroke crosses another, are clip paths that [`cut.go`](../go/flat/cut.go) works out for each frame, so they show whatever is behind the icon on any background. A cutout that fades does so in up to three steps of opacity, so a few icons differ a little from the web while they move.
- The layered icons are drawn as a stack of views: one for each part the library casts the drop shadow from, with a drop-shadow filter at the library's offset, blur and opacity, and one for each run of parts between them ([`packages/go/layers.mjs`](../go/layers.mjs)). So each part's shadow falls on the parts below it, as on the web.
- The faint inner highlight along the top edge of bodies is a band of white cut to the shape ([`packages/go/highlight.mjs`](../go/highlight.mjs)), with a hard edge where the library's fades out.

Text in icons stays text, drawn by the platform's text engine.

## Regenerate

From the repository's root:

```sh
node packages/go/generate.mjs --target nsgo
(cd packages/nsgo && go test ./...)
```

A pull request that changes icons need not commit the generated files: CI generates them afresh and tests them, and each release's version pull request commits them.

## License

MIT ([LICENSE](LICENSE)), for the icons and the code. The generator and the shared runtime come from Kubai Icons for MyGo by yldm-tech, also MIT.
