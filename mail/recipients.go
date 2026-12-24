package mail

import (
	"fmt"
	"net/mail"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RecipientsOptions word the groups; Remove formats each chip's label.
type RecipientsOptions struct{ To, Cc, Bcc, Remove string }

var addressLook = s.Of(kept, pill, s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text),
	s.Hover(s.Background(s.Palette.Danger.Alpha(0.14)), s.TextColor(s.Palette.Danger)))

// Recipients edits To, Cc, and Bcc chips; cue Pop.
func Recipients(to, cc, bcc *ui.Signal[[]string], o RecipientsOptions) ui.Element {
	if to == nil || cc == nil || bcc == nil {
		panic("mail: Recipients needs all groups")
	}
	def(&o.To, "To")
	def(&o.Cc, "Cc")
	def(&o.Bcc, "Bcc")
	def(&o.Remove, "Remove %s")
	root := card()
	return root.Children(func() {
		for i, group := range []struct {
			label  string
			people *ui.Signal[[]string]
		}{{o.To, to}, {o.Cc, cc}, {o.Bcc, bcc}} {
			list := listed(group.people.Get, same, func(all []string) {
				for _, address := range all {
					if _, err := mail.ParseAddress(address); err != nil {
						panic(fmt.Sprintf("mail: Recipients %s has an invalid address %q", group.label, address))
					}
				}
				unique("Recipients", all)
			})
			bar(s.Gap(8), s.Padding(8, 12)).Style(filled, s.When(i < 2, below)).Children(func() {
				quiet(group.label, 0.8, kept).BaseStyle(s.Width(40))
				addressChips(list, o.Remove, func(address string) {
					people := group.people.Peek()
					j := slices.Index(people, address)
					if j < 0 {
						return
					}
					group.people.Set(slices.Delete(slices.Clone(people), j, j+1))
					root.SetChanged()
					sound.Play(sound.Pop)
					kit.Log("Recipients", "removed", "group", i, "count", len(people)-1)
				})
			})
		}
	})
}

// addressChips shows a group's addresses; a click removes one.
func addressChips(list rows[string], label string, remove func(address string)) {
	chips := bar(s.Gap(6), s.Wrap(true)).Style(rest)
	size, widest, inset := chips.Size(), kit.Space(52), kit.Space(10)
	// Avatar, cross, padding and gaps around the address.
	room := func() float32 { return min(widest(), max(0, size.Get().Width-inset()-12)) }
	chips.Children(func() {
		list.each(func(address string, _ func() string) {
			chip := kit.Press(ui.ButtonBase().BaseStyle(s.Padding(2, 6, 2, 2)).Style(addressLook).Label(fmt.Sprintf(label, address)))
			chip.OnClick(func() { remove(address) })
			kit.Arrive(chip, kit.From{Scale: 0.8, Fade: 1}, 0).Children(func() {
				bar(s.Gap(6)).Children(func() {
					avatar(address, 5)
					text(address, 0.78, kept, cut, s.MaxWidth(room))
					glyph("x", 12)
				})
			})
		})
	})
}
