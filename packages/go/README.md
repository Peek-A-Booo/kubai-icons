# Kubai Icons for Go

The Go 1.22+ module offers a complete animated catalog and a separate lightweight Line subset. Both produce standalone SVG documents.

For a local checkout, run these commands in a consuming module, replacing the path with your clone:

```sh
go mod edit -replace github.com/kubai087/kubai-icons/packages/go=/absolute/path/to/kubai-icons/packages/go
go get github.com/kubai087/kubai-icons/packages/go@v0.0.0
```

## Full catalog

```go
package main

import (
    "fmt"
    "log"
    "time"

    "github.com/kubai087/kubai-icons/packages/go/catalog"
)

func main() {
    for _, style := range []catalog.Style{catalog.Line, catalog.Duotone, catalog.Layered} {
        icon, err := catalog.New(style, "folder", catalog.Options{Color: "#4879ED", Size: 32})
        if err != nil { log.Fatal(err) }
        frame, err := icon.FrameAt(120 * time.Millisecond)
        if err != nil { log.Fatal(err) }
        fmt.Println(frame)
    }
}
```

Use `catalog.Names(style)` to list the exact names available for a style. The catalog ships the same icon sets as Swift. Names vary across styles. Unknown names and invalid options return errors. `catalog.Version()` identifies the upstream core release used for generation.

| Style | Options |
| --- | --- |
| `catalog.Line` | `Variant` accepts `outline`, `line-duo`, `fill` or `solid-tint`. `Stroke` defaults to 2. Set `Background` or `Light` for the secondary color. |
| `catalog.Duotone` | Set `Light` explicitly or mix the primary color at 40% over `Background`. |
| `catalog.Layered` | Choose `color` or `soft`. For icons with `Toggle()`, select the initial state with `Active` and sample a change with `ToggleAt(elapsed)`. |

Colors use `#RRGGBB`. `Badge` also accepts `semantic`. Default size is 24. Render each SVG as a standalone document so mask IDs stay local. Display fidelity depends on the SVG renderer. Layered uses filters for shadows and highlights. MyGo 0.11.1 omits filters and does not normalize stroke dashes using `pathLength`. Use a renderer with full SVG support when these details are essential.

### Playback

- Cache prepared icons and their resting `SVG()`. For reduced motion use the resting image or the desired final toggle state.
- For a trigger, sample `FrameAt(elapsed)` until `Duration()`. Layered and Duotone include the return trip. For a still pose, use `Progress(fraction)` from 0 to 1.
- For hover or a controlled state, call `catalog.NewPlayer(style, name, options)` once per control. Call `svg, more, err := player.Update(time.Since(epoch), hovered)` on pointer changes and each requested frame. Schedule another redraw while `more` is true. Keep the epoch fixed. Line loops complete the current cycle on exit. Other styles support reversal mid-animation.
- The full catalog embeds compressed definitions and the upstream controllers, interpreted by [goja](https://github.com/dop251/goja). No system JavaScript runtime, WebView, network or Node installation is needed at runtime. Initialization is lazy. Prepare icons before latency-sensitive interactions. Calls share a serialized interpreter. Cache frames for dense galleries.

## Lightweight Line constructors

Import `github.com/kubai087/kubai-icons/packages/go` as `kubai` for a small standard-library-only path. For example, `kubai.Copy().FrameAt(120 * time.Millisecond)` returns a string directly. Applications that only import this package do not link the catalog or goja.

### Playback

Keep the icon and parsed resting SVG around. On hover entry or click, record the start time. While elapsed time is below `icon.Duration()`, render `icon.FrameAt(elapsed)` and request another frame. Use `icon.SVG()` at rest and for reduced motion. A check mark starts empty. Negative times and times at or beyond the duration return the resting SVG.

The output is a standalone 24 × 24 outline SVG with a 2-unit stroke. Set the display size and current color in your renderer. It must support masks, transforms and dashed strokes. Parse each SVG as its own document to keep mask IDs local.

### Included constructors

ArrowUpRight, Camera, Check, Copy, Crop, Eraser, Eye, Highlighter, Pin, Pipette, Redo, Save, Scissors, Search, Settings, Sparkles, Trash, Undo, X and ZoomIn.

This initial subset covers keyframes, rotation, orbit and single-polyline drawing. Use the catalog for additional effects, stroke weights, filled variants, Duotone and Layered.

## Native desktop example

The [MyGo example](examples/mygo) has a separate module and uses Go 1.27.3. From this directory:

```sh
cd examples/mygo
go test ./...
go run .         # lightweight Line controls
go run ./gallery # all three styles
```

Hover or click any button to play once. Both examples respect the OS reduced-motion setting. The lightweight tests rasterize frames at 12, 13, 24 and 26 pixels with black and white foregrounds.

## Development

Run `go test ./...` for standalone checks. To regenerate the constructors and compare motion with the web controller, run `npm ci` and `npm run build` at the repository root, then from this directory:

```sh
go generate ./...
KUBAI_REFERENCE=1 go test -count=1 ./...
```

The main build or `node tools/build.mjs --only go` regenerates the full catalog from the shared registry. Commit the compressed resources so Go consumers can build directly. The all-icon test inspects multiple frames of every icon, with additional samples for brief motions. Sampled jsdom checks cover transformations, opacity and stroke reveals.

For the lightweight package, edit the selection in [generate.mjs](generate.mjs). The generator reads the shared Line definitions and calls the core markup builder. It rejects unsupported effects. Generated constructors keep unused icons out of the linked binary. The reference test samples layer transforms and normalized dash lengths every 17 ms using jsdom. It does not compare browser pixels.
