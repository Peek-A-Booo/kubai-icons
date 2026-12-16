// Run with go run . Hover or click a button to play once.
package main

import (
	"log"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/kubai087/kubai-icons/packages/go"
)

type item struct {
	label   string
	icon    kubai.Icon
	idle    *ui.SVG
	hovered bool
	start   time.Time
}

func (i *item) draw(c *ui.Context) {
	button := ui.ButtonBase(c).Size(82, 84).Center().Label(i.label).Cursor(ui.CursorPointer)
	hover := button.Hovered()
	if hover && !i.hovered || button.Clicked() {
		i.start = c.Now()
	}
	i.hovered = hover
	frame := i.idle
	if elapsed := c.Now().Sub(i.start); !c.Preferences().ReduceMotion && elapsed < i.icon.Duration() {
		frame = ui.MustParseSVG([]byte(i.icon.FrameAt(elapsed)))
		c.AnimationFrame()
	}
	button.Children(func() {
		ui.Column(c).Center().Gap(10).Children(func() {
			ui.Icon(c, frame).Size(24, 24).AccessHidden(true)
			ui.Text(c, i.label).FontSize(12)
		})
	})
}

func main() {
	items := []item{
		{label: "Copy", icon: kubai.Copy()}, {label: "Save", icon: kubai.Save()},
		{label: "Pin", icon: kubai.Pin()}, {label: "Check", icon: kubai.Check()},
		{label: "Settings", icon: kubai.Settings()}, {label: "Camera", icon: kubai.Camera()},
		{label: "Sparkles", icon: kubai.Sparkles()}, {label: "Search", icon: kubai.Search()},
	}
	for i := range items {
		items[i].idle = ui.MustParseSVG([]byte(items[i].icon.SVG()))
	}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Kubai Line · Go", Width: 400, Height: 240, Content: ui.View(func(c *ui.Context) {
			ui.Column(c).Fill().Center().Gap(8).Children(func() {
				for row := 0; row < 2; row++ {
					ui.Row(c).Gap(6).Children(func() {
						for i := row * 4; i < row*4+4; i++ {
							items[i].draw(c)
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
