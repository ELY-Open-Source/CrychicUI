package gallery

import (
	"fmt"
	"image"
	"image/color"
	"sync"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// counter is a demo's count with add and remove buttons.
func counter(name string, start int, log func(string)) *ui.Signal[int] {
	n := ui.NewSignal(start)
	step := func(by int) func() {
		return func() {
			n.Set(n.Peek() + by)
			log(fmt.Sprintf("%s: %d", name, n.Peek()))
		}
	}
	ui.Row().Style(s.Gap(8)).Children(func() {
		ui.Button("Add").OnClick(step(1))
		ui.Button("Remove").Disabled(func() bool { return n.Get() == 0 }).OnClick(step(-1))
	})
	return n
}

// tile is a labeled block that fills a demo's slot.
func tile[V ui.StringValue](label V, h float32) {
	ui.Column().BaseStyle(s.Padding(8)).Style(s.Height(h), s.Radius(kit.Radius(1)), s.Background(s.Palette.Surface)).
		Children(func() { ui.Text(label) })
}

// hover logs the pointer entering and leaving content's box.
func hover(log func(string), in, out string, content func()) ui.Element {
	return ui.Box().OnHover(func(over bool) {
		if over {
			log(in)
		} else {
			log(out)
		}
	}).Children(content)
}

// trigger builds a button that bumps a run for move.
func trigger(log func(string), label string, move func(run *ui.Signal[uint64])) {
	run := ui.NewSignal(uint64(0))
	ui.Row().Style(s.Gap(16)).Children(func() {
		ui.Button(label).OnClick(func() {
			run.Set(run.Peek() + 1)
			log(fmt.Sprintf("run %d", run.Peek()))
		})
		move(run)
	})
}

// photos are three gradient pictures, made once.
var photos = sync.OnceValue(func() []*ui.Bitmap {
	var out []*ui.Bitmap
	for _, pair := range [][2]color.RGBA{{{246, 196, 120, 255}, {214, 120, 72, 255}}, {{120, 190, 230, 255}, {40, 90, 160, 255}}, {{150, 210, 140, 255}, {50, 120, 80, 255}}} {
		img := image.NewRGBA(image.Rect(0, 0, 96, 64))
		for y := range 64 {
			k := float64(y) / 63
			mix := func(a, b uint8) uint8 { return uint8(float64(a) + (float64(b)-float64(a))*k) }
			for x := range 96 {
				img.SetRGBA(x, y, color.RGBA{mix(pair[0].R, pair[1].R), mix(pair[0].G, pair[1].G), mix(pair[0].B, pair[1].B), 255})
			}
		}
		out = append(out, ui.NewBitmap(img))
	}
	return out
})
