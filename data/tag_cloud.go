package data

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tag is a word and its weight, zero or more.
type Tag struct {
	ID, Text string
	Weight   float64
}

// TagCloud sizes words by weight.
func TagCloud[V ui.ListValue[Tag]](label string, tags V, chosen *ui.Signal[string]) ui.Element {
	name := who("TagCloud", label)
	bad := name + " needs tags and a choice or -1"
	if label == "" || chosen == nil {
		panic(bad)
	}
	f := some(name, bad, tags, func(t Tag) string { return t.ID }, func(all []Tag) {
		for _, t := range all {
			if !finite64(t.Weight) || t.Weight < 0 {
				panic(name + " weights must be finite and not negative")
			}
		}
		unique("TagCloud", label, all, func(t Tag) string { return t.Text })
	})
	one(bad, f, chosen)
	size := func(weight float64) float32 {
		lo, hi := weight, weight
		for _, t := range f.all() {
			lo, hi = min(lo, t.Weight), max(hi, t.Weight)
		}
		if hi == lo {
			return 0.5
		}
		return float32((weight - lo) / (hi - lo))
	}
	c := ui.Current()
	root := ui.Row().BaseStyle(across, s.Wrap(true), s.Gap(8)).Style(filled).Role(ui.RoleList).Label(label).FocusGroup(ui.Horizontal)
	return root.Children(func() {
		f.rows(func(t Tag) {
			on := func() bool { return chosen.Get() == t.ID }
			b := kit.OnClick(ui.ButtonBase().BaseStyle(across, s.Padding(2, 6)).Label(t.Text).Checked(on), sound.Tap, func() {
				if chosen.Peek() != t.ID {
					chosen.Set(t.ID)
					root.SetChanged()
				}
				kit.Log("TagCloud", "chose", "index", f.index(t.ID))
			}).Style(snappy, rounded(1), s.Pressed(s.Scale(0.97)), s.Hover(s.TextColor(s.Palette.Accent)),
				s.When(on, s.TextColor(s.Palette.Accent), s.Background(s.Palette.Accent.Alpha(0.12))))
			kit.Arrive(b, kit.From{Scale: 0.8, Fade: 1}, f.after(t.ID, 20*time.Millisecond)).Children(func() {
				ui.Text(t.Text).Style(bold, s.FontSize(func() float32 { return c.Theme().Rem(0.8 + size(t.Weight)) }))
			})
		})
	})
}
