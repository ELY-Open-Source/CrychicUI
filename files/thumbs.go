package files

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ThumbsOptions name the zoom slider.
type ThumbsOptions struct{ Zoom string }

// Thumbs shows tiles sized by a zoom slider; cue Tick.
func Thumbs[V ui.ListValue[FileItem]](label string, list V, zoom *ui.Signal[float64], selected *ui.Signal[string], o ThumbsOptions) ui.Element {
	all := filed("Thumbs", label, list)
	bad := fmt.Sprintf("files: Thumbs %q needs zoom in [0.5,2] and a selection or -1", label)
	if zoom == nil {
		panic(bad)
	}
	needs(func() bool { return zoom.Get() >= 0.5 && zoom.Get() <= 2 }, bad)
	oneOf(all, selected, bad)
	def(&o.Zoom, "Zoom")
	root, stagger, space := card().Role(ui.RoleGroup).Label(label), kit.Stagger(), kit.Space(24)
	side := ui.AnimateTo(func() float32 { return space() * float32(zoom.Get()) }, ui.Snappy)
	return root.Children(func() {
		kit.CardHead("images", label, func() {
			ui.Box().BaseStyle(line, s.Gap(6), s.Width(160)).Children(func() {
				mark("zoom-out", 14, s.TextColor(s.Palette.TextMuted))
				kit.OnChange(ui.Slider(zoom, 0.5, 2).Label(o.Zoom).Style(s.Grow(1)), sound.Tick).OnChange(func() {
					root.SetChanged()
					kit.Log("Thumbs", "zoom", "value", zoom.Peek())
				})
				mark("zoom-in", 14, s.TextColor(s.Palette.TextMuted))
			})
		})
		ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(8), s.Padding(12)).Style(filled).Children(func() {
			rows(all, func(id string, now *ui.Memo[FileItem]) {
				name := func() string { return now.Get().Name }
				tile := ui.ButtonBase().Label(name).Checked(is(selected, id)).BaseStyle(middle, whole, s.Gap(6), s.Padding(8)).
					Style(boxLook, s.Width(side.Get), s.Radius(kit.Radius(1)))
				pick(root, tile, selected, id, sound.Select, func() { kit.Log("Thumbs", "selected", "index", all.Peek().place(id)) })
				stagger(kit.Press(tile)).Children(func() {
					fileTile(now.Get, func() float32 { return side.Get() * 0.55 })
					text(name, 0.75, bold, filled, single, s.TextAlign(s.Center))
				})
			})
		})
	})
}
