package project

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReleaseKind sorts a release note.
type ReleaseKind uint8

const (
	ReleaseAdded ReleaseKind = iota
	ReleaseFixed
	ReleaseChanged
)

// ReleaseItem is one release note.
type ReleaseItem struct {
	ID   string
	Kind ReleaseKind
	Text string
}

// ReleaseOptions word the card; Date is optional.
type ReleaseOptions struct{ Ship, Shipped, Draft, Date, Added, Fixed, Changed string }

// Release shows version notes and ship; cue Success.
func Release[V ui.ListValue[ReleaseItem]](version string, items V, shipped *ui.Signal[bool], o ReleaseOptions) ui.Element {
	bad := fmt.Sprintf("project: Release %q needs notes and state", version)
	read := kit.List[ReleaseItem](items)
	if version == "" || read == nil || shipped == nil {
		panic(bad)
	}
	id := func(item ReleaseItem) string { return item.ID }
	now := ui.NewMemoFunc(func() []ReleaseItem {
		all := read()
		if len(all) == 0 {
			panic(bad)
		}
		for i, item := range all {
			if item.Text == "" || item.Kind > ReleaseChanged {
				panic(fmt.Sprintf("project: Release %q note %d is invalid", version, i))
			}
		}
		kit.Unique(all, id, fmt.Sprintf("project: Release %q", version))
		return all
	}, nil)
	def(&o.Ship, "Ship")
	def(&o.Shipped, "Shipped")
	def(&o.Draft, "Draft")
	def(&o.Added, "Added")
	def(&o.Fixed, "Fixed")
	def(&o.Changed, "Changed")
	looks := [...]struct {
		name, glyph string
		ink         s.Color
	}{{o.Added, "circle-plus", s.Palette.Success}, {o.Fixed, "bug", s.Palette.Danger}, {o.Changed, "wrench", s.Palette.Accent}}
	root := card()
	return root.Children(func() {
		ui.Box().BaseStyle(across, s.Gap(10), s.Padding(12)).Style(filled, s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			tile("rocket", reachedInk(shipped.Get))
			ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
				ui.Text(version).Style(rem(1), bold, s.MinWidth(0), s.SingleLine(true))
				if o.Date != "" {
					kit.Muted(o.Date).Style(rem(0.72), s.SingleLine(true))
				}
			})
			ui.Show(shipped, func() {
				kit.Arrive(kit.Chip(o.Shipped, s.Palette.Success), kit.From{Scale: 0.7, Fade: 1}, 0)
			}, func() { kit.Chip(o.Draft, s.Palette.Warning) })
		})
		ui.Column().BaseStyle(s.Gap(8), s.Padding(12)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(now.Get, id, func(_ string, item func() ReleaseItem) {
				arrive(ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(8)).Style(filled)).Children(func() {
					ui.Box().BaseStyle(across, s.Width(72), s.Gap(4)).
						Style(kept, s.TextColor(func() s.Color { return looks[item().Kind].ink })).Children(func() {
						glyph(func() string { return looks[item().Kind].glyph }, 14)
						ui.Text(func() string { return looks[item().Kind].name }).Style(rem(0.7), bold, s.MinWidth(0), s.SingleLine(true))
					})
					ui.Text(func() string { return item().Text }).Style(rem(0.8), flexible)
				})
			})
		})
		ui.Box().BaseStyle(s.Padding(0, 12, 12, 12)).Style(filled).Children(func() {
			face := func(on bool) (string, string) {
				if on {
					return o.Shipped, "circle-check"
				}
				return o.Ship, "rocket"
			}
			kit.Press(ui.ButtonBase().BaseStyle(centered, s.Direction(s.Horizontal), s.Gap(8), s.Padding(8, 12)).
				Style(filled, s.Radius(kit.Radius(1)), s.TextColor(s.Palette.AccentText), s.Background(s.Palette.Accent),
					s.Hover(s.Background(s.Palette.AccentHover)), s.Disabled(s.Background(s.Palette.Success)))).
				Label(func() string { name, _ := face(shipped.Get()); return name }).Disabled(shipped).OnClick(func() {
				shipped.Set(true)
				root.SetChanged()
				sound.Play(sound.Success)
				kit.Log("Release", "shipped", "notes", len(now.Get()))
			}).Children(func() {
				ui.DynamicOn(shipped.Get, func(on bool) {
					name, mark := face(on)
					kit.Arrive(glyph(mark, 16), kit.From{Y: 4, Fade: 1}, 0)
					ui.Text(name).Style(rem(0.85), bold, kept)
				})
			})
		})
	})
}
