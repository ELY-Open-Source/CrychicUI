package project

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AssigneeOptions word the picker.
type AssigneeOptions struct{ Title, None string }

// Assignee selects a person's ID, "" for none; cue Select.
func Assignee[V ui.ListValue[Person]](team V, selected *ui.Signal[string], o AssigneeOptions) ui.Element {
	const bad = "project: Assignee needs people and selection"
	read := kit.List[Person](team)
	if read == nil || selected == nil {
		panic(bad)
	}
	def(&o.Title, "Assignee")
	def(&o.None, "Unassigned")
	find := func(all []Person, id string) int {
		return slices.IndexFunc(all, func(p Person) bool { return p.ID == id })
	}
	now := ui.NewMemoFunc(func() []Person {
		all, id := read(), selected.Get()
		if len(all) == 0 || id != "" && find(all, id) < 0 {
			panic(bad)
		}
		people("Assignee", all)
		return all
	}, nil)
	root := card()
	return root.Children(func() {
		kit.CardHead("user-round", o.Title, func() {
			kit.Chip(func() string {
				if i := find(now.Get(), selected.Get()); i >= 0 {
					return now.Get()[i].Name
				}
				return o.None
			}, s.Palette.Accent)
		})
		ui.Column().BaseStyle(s.Padding(4)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(now.Get, personID, func(id string, person func() Person) {
				name, on := func() string { return person().Name }, func() bool { return selected.Get() == id }
				b := kit.Press(ui.ButtonBase().BaseStyle(across, s.Gap(10), s.Padding(6, 8)).
					Style(filled, s.Radius(kit.Radius(1)), s.Background(s.Palette.SurfaceHover.Alpha(0)),
						s.Hover(s.Background(s.Palette.SurfaceHover.Alpha(0.7))), s.Checked(s.Background(s.Palette.Accent.Alpha(0.1))))).
					Label(name).Checked(on).OnClick(func() {
					if selected.Peek() == id {
						return
					}
					selected.Set(id)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Assignee", "selected", "id", id)
				})
				arrive(b).Children(func() {
					face(name, 7, 0.65)
					ui.Text(name).Style(rem(0.85), restLine, eased, s.TextColor(s.Palette.Text), s.When(on, s.TextColor(s.Palette.Accent)))
					ui.Show(on, func() {
						kit.Arrive(glyph("check", 14).Style(s.TextColor(s.Palette.Accent)), kit.From{Scale: 0.4, Fade: 1}, 0)
					})
				})
			})
		})
	})
}
