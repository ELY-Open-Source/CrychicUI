package mail

import (
	"fmt"
	"maps"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MailLabel is one colored mail label.
type MailLabel struct {
	ID, Name string
	Color    s.Color
}

// MailLabels toggles colored labels; cue Toggle.
func MailLabels[V ui.ListValue[MailLabel]](labels V, selected *ui.Signal[map[string]bool]) ui.Element {
	const want = "mail: MailLabels needs labels and state"
	read, id := kit.List[MailLabel](labels), func(l MailLabel) string { return l.ID }
	if read == nil || selected == nil {
		panic(want)
	}
	list := listed(read, id, func(all []MailLabel) {
		if len(all) == 0 || selected.Get() == nil {
			panic(want)
		}
		for _, label := range all {
			if label.Name == "" {
				panic(fmt.Sprintf("mail: MailLabels label %q needs a name", label.ID))
			}
		}
		unique("MailLabels", column(all, id))
	})
	root := bar(s.Gap(6), s.Wrap(true)).Style(filled).Role(ui.RoleGroup)
	size, inset := root.Size(), kit.Space(10)
	// Padding, dot, check and gaps around the name.
	room := func() float32 { return max(0, size.Get().Width-inset()-14) }
	return root.Children(func() {
		stagger := kit.Stagger()
		list.each(func(id string, label func() MailLabel) {
			name, ink := func() string { return label().Name }, func() s.Color { return label().Color }
			on := func() bool { return selected.Get()[id] }
			chip := kit.Press(ui.ButtonBase().BaseStyle(chipBase).Style(chipLook, s.Dynamic(func() s.Attr {
				return s.Checked(s.Background(ink().Alpha(0.14)), s.BorderColor(ink()))
			})).Label(name).Checked(on))
			chip.OnClick(func() {
				next := maps.Clone(selected.Peek())
				next[id] = !next[id]
				selected.Set(next)
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("MailLabels", "toggled", "index", list.index(id), "on", next[id])
			})
			stagger(chip).Children(func() {
				bar(s.Gap(6)).Children(func() {
					ui.Box().BaseStyle(s.Size(8)).Style(kept, pill, s.Background(ink))
					text(name, 0.8, kept, cut, s.MaxWidth(room))
					ui.Show(on, func() { kit.Arrive(glyph("check", 12).Style(s.TextColor(ink)), kit.From{Scale: 0.4, Fade: 1}, 0) })
				})
			})
		})
	})
}
