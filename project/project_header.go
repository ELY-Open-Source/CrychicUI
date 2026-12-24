package project

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProjectTab is one tab of a project.
type ProjectTab struct{ ID, Label string }

// ProjectHeaderOptions set the icon; Subtitle is optional.
type ProjectHeaderOptions struct{ Icon, Subtitle string }

// ProjectHeader shows icon, name, and tabs by ID; cue Select.
func ProjectHeader[V ui.ListValue[ProjectTab]](name string, tab *ui.Signal[string], tabs V, o ProjectHeaderOptions) ui.Element {
	bad := fmt.Sprintf("project: ProjectHeader %q needs tabs and state", name)
	read := kit.List[ProjectTab](tabs)
	if name == "" || tab == nil || read == nil {
		panic(bad)
	}
	id := func(item ProjectTab) string { return item.ID }
	now := ui.NewMemoFunc(func() []ProjectTab {
		all, at := read(), tab.Get()
		if len(all) == 0 {
			panic(bad)
		}
		labels := make([]string, len(all))
		for i, item := range all {
			labels[i] = item.Label
		}
		unique("ProjectHeader", labels)
		kit.Unique(all, id, fmt.Sprintf("project: ProjectHeader %q", name))
		if !slices.ContainsFunc(all, func(item ProjectTab) bool { return item.ID == at }) {
			panic(fmt.Sprintf("project: ProjectHeader %q has no tab %q", name, at))
		}
		return all
	}, nil)
	def(&o.Icon, "folder-kanban")
	root := card()
	return root.Children(func() {
		ui.Box().BaseStyle(across, s.Gap(12), s.Padding(12, 12, 8, 12)).Style(filled).Children(func() {
			tile(o.Icon, always(s.Palette.Accent))
			ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
				ui.Text(name).Style(rem(1.05), bold, filled)
				if o.Subtitle != "" {
					kit.Muted(o.Subtitle).Style(rem(0.75), filled)
				}
			})
		})
		ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), filled, s.BorderWidth(1, 0, 0, 0),
			s.BorderColor(s.Palette.Border)).Label(name).Children(func() {
			ui.Box().BaseStyle(across, s.Padding(0, 6)).Children(func() {
				rows(now.Get, id, func(k string, item func() ProjectTab) {
					label, on := func() string { return item().Label }, func() bool { return tab.Get() == k }
					kit.Press(ui.ButtonBase().BaseStyle(s.Direction(s.Vertical), s.Align(s.Stretch)).Style(kept, muted,
						s.Hover(s.TextColor(s.Palette.Text)), s.Checked(s.TextColor(s.Palette.Accent)))).
						Label(label).Checked(on).OnClick(func() {
						if tab.Peek() == k {
							return
						}
						tab.Set(k)
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("ProjectHeader", "tab", "tab", k)
					}).Children(func() {
						ui.Text(label).BaseStyle(s.Padding(8, 10)).Style(rem(0.8), bold, kept)
						ui.Box().BaseStyle(s.Height(2)).Style(filled, s.Radius(999), eased, s.Background(s.Palette.Accent.Alpha(0)),
							s.When(on, s.Background(s.Palette.Accent)))
					})
				})
			})
		})
	})
}
