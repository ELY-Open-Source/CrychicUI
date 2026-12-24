package project

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Label is one label to pick, colored by its name.
type Label struct{ ID, Name string }

// Labels toggles colored labels, one mark each; cue Toggle.
func Labels[V ui.ListValue[Label]](labels V, selected *ui.Signal[[]bool]) ui.Element {
	const bad = "project: Labels needs labels and selection"
	read := kit.List[Label](labels)
	if read == nil || selected == nil {
		panic(bad)
	}
	id := func(l Label) string { return l.ID }
	now := ui.NewMemoFunc(func() []Label {
		all := read()
		if len(all) == 0 || len(selected.Get()) != len(all) {
			panic(bad)
		}
		names := make([]string, len(all))
		for i, l := range all {
			names[i] = l.Name
		}
		unique("Labels", names)
		kit.Unique(all, id, "project: Labels")
		return all
	}, nil)
	place := func(k string) int { return slices.IndexFunc(now.Get(), func(l Label) bool { return l.ID == k }) }
	root := ui.Box().BaseStyle(across, s.Wrap(true), s.Gap(6)).Role(ui.RoleGroup)
	toggle := func(k string) {
		i := place(k)
		marks := slices.Clone(selected.Peek())
		marks[i] = !marks[i]
		selected.Set(marks)
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("Labels", "toggled", "index", i, "selected", marks[i])
	}
	return root.Children(func() {
		arrive := kit.Stagger()
		rows(now.Get, id, func(k string, label func() Label) {
			name := func() string { return label().Name }
			ink := func() s.Color { return labelInk(name()) }
			on := func() bool {
				i := place(k)
				return i >= 0 && selected.Get()[i]
			}
			arrive(pill(name, on, ink, func() { toggle(k) }, func() {
				ui.Box().BaseStyle(s.Size(8)).Style(kept, s.Radius(999), s.Background(ink))
				ui.Text(name).BaseStyle(s.MaxWidth(160)).Style(rem(0.75), bold, kept, s.SingleLine(true))
				ui.Show(on, func() { kit.Arrive(glyph("check", 12), kit.From{Scale: 0.4, Fade: 1}, 0) })
			}))
		})
	})
}
