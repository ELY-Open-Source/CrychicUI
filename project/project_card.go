package project

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProjectCardOptions word the card; Description and Due are optional.
type ProjectCardOptions struct{ Members, One, Icon, Description, Due string }

// ProjectCard shows name, members, and progress.
func ProjectCard[M ui.ListValue[Person], V ui.FloatValue](name string, members M, value V, o ProjectCardOptions) ui.Element {
	bad := fmt.Sprintf("project: ProjectCard %q needs members and progress in [0,1]", name)
	read, level := kit.List[Person](members), num(value)
	if name == "" || read == nil {
		panic(bad)
	}
	now := ui.NewMemoFunc(func() []Person {
		all := read()
		if len(all) == 0 {
			panic(bad)
		}
		people("ProjectCard", all)
		return all
	}, nil)
	share := ui.NewMemo(func() float64 {
		v := level()
		if v < 0 || v > 1 || !finite(v) {
			panic(bad)
		}
		return v
	})
	def(&o.Members, "%d members")
	def(&o.One, "1 member")
	def(&o.Icon, "folder-kanban")
	ink := reachedInk(func() bool { return share.Get() == 1 })
	return kit.Lift(card(s.Gap(12), s.Padding(12))).Children(func() {
		ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(10)).Style(filled).Children(func() {
			tile(o.Icon, always(s.Palette.Accent))
			ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
				ui.Text(name).Style(rem(0.9), bold, filled)
				if o.Description != "" {
					kit.Muted(o.Description).Style(rem(0.75), filled)
				}
			})
			kit.Chip(func() string { return fmt.Sprintf("%d%%", percent(share.Get())) }, ink)
		})
		progress(name, share.Get, ink)
		ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			display.AvatarGroup(func() []display.AvatarGroupItem { return avatars(now.Get()) }, display.AvatarGroupOptions{Max: 4})
			kit.Muted(func() string {
				if n := len(now.Get()); n > 1 {
					return fmt.Sprintf(o.Members, n)
				}
				return o.One
			}).Style(rem(0.7), restLine)
			due(func() string { return o.Due })
		})
	})
}
