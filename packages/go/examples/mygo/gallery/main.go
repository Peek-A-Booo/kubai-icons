// Command gallery compares shared icons across all three styles.
package main

import (
	"log"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/kubai087/kubai-icons/packages/go/catalog"
)

type tile struct {
	icon    *catalog.Icon
	idle    *ui.SVG
	start   time.Time
	hovered bool
}

func (t *tile) draw(c *ui.Context, name string) {
	b := ui.ButtonBase(c).Size(85, 84).Center().Label(name).Cursor(ui.CursorPointer)
	hover := b.Hovered()
	if b.Clicked() || hover && !t.hovered {
		t.start = c.Now()
	}
	t.hovered = hover
	img := t.idle
	elapsed := c.Now().Sub(t.start)
	if !c.Preferences().ReduceMotion && elapsed < t.icon.Duration() {
		frame, err := t.icon.FrameAt(elapsed)
		if err != nil {
			log.Print(err)
		} else {
			img = ui.MustParseSVG([]byte(frame))
		}
		c.AnimationFrame()
	}
	b.Children(func() {
		ui.Image(c, img).Size(36, 36).Fit(ui.Contain).AccessHidden(true)
	})
}

var names = []string{"folder", "copy", "camera", "heart", "bell", "search"}
var styles = []catalog.Style{catalog.Line, catalog.Duotone, catalog.Layered}

func main() {
	rows := make([][]*tile, len(styles))
	for row, style := range styles {
		for _, name := range names {
			opts := catalog.Options{Color: "#4879ED", Size: 36}
			icon, err := catalog.New(style, name, opts)
			if err != nil {
				log.Fatal(err)
			}
			rows[row] = append(rows[row], &tile{icon: icon, idle: ui.MustParseSVG([]byte(icon.SVG()))})
		}
	}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Kubai Icons · Go", Width: 670, Height: 340, Content: ui.View(func(c *ui.Context) {
			ui.Column(c).Fill().Center().Children(func() {
				ui.Row(c).Center().Children(func() {
					ui.Box(c).Width(92)
					for _, name := range names {
						ui.Box(c).Width(85).Center().Children(func() { ui.Text(c, name).FontSize(12) })
					}
				})
				for row, style := range styles {
					ui.Row(c).Center().Children(func() {
						ui.Text(c, string(style)).Width(92).FontSize(14)
						for col, t := range rows[row] {
							t.draw(c, string(style)+" "+names[col])
						}
					})
				}
			})
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
