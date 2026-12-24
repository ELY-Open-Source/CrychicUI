package project

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Link is one dependency: an issue key, title and status.
type Link struct {
	Key, Title string
	Status     TaskStatus
}

// DependenciesOptions word the card; Open counts unfinished blockers.
type DependenciesOptions struct{ Title, BlockedBy, Blocks, None, Open, Clear string }

// Dependencies shows blocked-by and blocks links; cue Open.
func Dependencies[A, B ui.ListValue[Link]](blockedBy A, blocks B, opened *ui.Signal[string], o DependenciesOptions) ui.Element {
	if opened == nil {
		panic("project: Dependencies needs opened state")
	}
	def(&o.Title, "Dependencies")
	def(&o.BlockedBy, "Blocked by")
	def(&o.Blocks, "Blocks")
	def(&o.None, "None")
	def(&o.Open, "%d blocking")
	def(&o.Clear, "Unblocked")
	checked := func(read func() []Link) func() []Link {
		if read == nil {
			panic(fmt.Sprintf("project: Dependencies %q requires non-nil links", o.Title))
		}
		return ui.NewMemoFunc(func() []Link {
			all := read()
			keys := make([]string, len(all))
			for i, link := range all {
				if link.Title == "" || link.Status > Done {
					panic(fmt.Sprintf("project: Dependencies %q has an invalid link %q", o.Title, link.Key))
				}
				keys[i] = link.Key
			}
			unique("Dependencies", keys)
			return all
		}, nil).Get
	}
	before, after := checked(kit.List[Link](blockedBy)), checked(kit.List[Link](blocks))
	open := func() (n int) {
		for _, link := range before() {
			if link.Status != Done {
				n++
			}
		}
		return n
	}
	root := card()
	visit := func(key string) {
		// Every click opens, also the same link again.
		opened.Set(key)
		root.SetChanged()
		sound.Play(sound.Open)
		kit.Log("Dependencies", "opened")
	}
	return root.Children(func() {
		kit.CardHead("git-branch", o.Title, func() {
			kit.Chip(func() string {
				if n := open(); n > 0 {
					return fmt.Sprintf(o.Open, n)
				}
				return o.Clear
			}, func() s.Color {
				if open() > 0 {
					return s.Palette.Danger
				}
				return s.Palette.Success
			})
		})
		ui.Column().BaseStyle(s.Gap(12), s.Padding(10, 8, 12, 8)).Style(filled).Children(func() {
			linkGroup("octagon-x", o.BlockedBy, o.None, s.Palette.Danger, before, visit)
			linkGroup("arrow-right", o.Blocks, o.None, s.Palette.Accent, after, visit)
		})
	})
}

// linkGroup is a counted heading above its links.
func linkGroup(mark, name, none string, ink s.Color, links func() []Link, visit func(key string)) {
	ui.Column().BaseStyle(s.Gap(2)).Style(filled).Children(func() {
		ui.Box().BaseStyle(across, s.Gap(6), s.Padding(0, 4)).Style(s.TextColor(ink)).Children(func() {
			glyph(mark, 14)
			ui.Text(name).Style(rem(0.75), bold, kept)
			kit.Muted(func() string { return fmt.Sprint(len(links())) }).Style(rem(0.7))
		})
		ui.Show(func() bool { return len(links()) == 0 }, func() {
			kit.Muted(none).BaseStyle(s.Padding(4)).Style(rem(0.8))
		})
		ui.Column().Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(links, func(link Link) string { return link.Key }, func(key string, link func() Link) {
				b := kit.Press(ui.ButtonBase().BaseStyle(across, s.Gap(8), s.Padding(6, 4)).Style(filled, s.Radius(kit.Radius(1)),
					s.Background(s.Palette.Background), s.Hover(s.Background(s.Palette.SurfaceHover)))).
					Label(key).Role(ui.RoleLink).Group().OnClick(func() { visit(key) })
				arrive(b).Children(func() {
					glyph(func() string { mark, _ := statusLook(link().Status); return mark }, 14).
						Style(s.TextColor(func() s.Color { _, ink := statusLook(link().Status); return ink }))
					kit.Muted(key).Style(rem(0.7), bold, kept)
					ui.Text(func() string { return link().Title }).Style(rem(0.8), restLine, s.When(func() bool { return link().Status == Done }, struck))
					glyph("chevron-right", 14).Style(muted, eased, s.GroupHover(s.X(3)))
				})
			})
		})
	})
}
