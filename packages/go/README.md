# Kubai Line for Go

Render an icon at rest or at any point in one animation. The module uses only the Go standard library (Go 1.22+). No browser, JavaScript runtime or UI toolkit is required by applications.

```go
package main

import (
    "fmt"
    "time"

    "github.com/kubai087/kubai-icons/packages/go"
)

func main() {
    icon := kubai.Copy()
    fmt.Println(icon.SVG())
    fmt.Println(icon.FrameAt(120 * time.Millisecond))
}
```

For a local checkout, run these commands in a consuming module, replacing the path with your clone:

```sh
go mod edit -replace github.com/kubai087/kubai-icons/packages/go=/absolute/path/to/kubai-icons/packages/go
go get github.com/kubai087/kubai-icons/packages/go@v0.0.0
```

## Playback

Keep the icon and parsed resting SVG around. On hover entry or click, record the start time. While elapsed time is below `icon.Duration()`, render `icon.FrameAt(elapsed)` and request another frame. Use `icon.SVG()` at rest and for reduced motion. A check mark starts empty. Negative times and times at or beyond the duration return the resting SVG.

The output is a standalone 24 × 24 outline SVG with a 2-unit stroke. Set the display size and current color in your renderer. It must support masks, transforms and dashed strokes. Parse each SVG as its own document to keep mask IDs local.

## Included icons

ArrowUpRight, Camera, Check, Copy, Crop, Eraser, Eye, Highlighter, Pin, Pipette, Redo, Save, Scissors, Search, Settings, Sparkles, Trash, Undo, X and ZoomIn.

This initial subset covers keyframes, rotation, orbit and single-polyline drawing. Other Line effects, stroke weights, filled variants, Duotone and Layered are outside this version.

## Native desktop example

The [MyGo example](examples/mygo) has a separate module and uses Go 1.27.3. From this directory:

```sh
cd examples/mygo
go test ./...
go run .
```

Hover or click any button to play once. The example respects the OS reduced-motion setting. Its tests rasterize frames at 12, 13, 24 and 26 pixels with black and white foregrounds.

## Development

Run `go test ./...` for standalone checks. To regenerate the constructors and compare motion with the web controller, run `npm ci` at the repository root, then from this directory:

```sh
go generate ./...
KUBAI_REFERENCE=1 go test -count=1 ./...
```

Edit the selection in [generate.mjs](generate.mjs). The generator reads the shared Line definitions and calls the core markup builder. It rejects unsupported effects. Generated constructors keep unused icons out of the linked binary. The reference test samples layer transforms and normalized dash lengths every 17 ms using jsdom. It does not compare browser pixels.
