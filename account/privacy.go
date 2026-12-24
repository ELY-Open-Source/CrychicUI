package account

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Setting is one on/off preference; Icon is optional.
type Setting struct {
	ID, Title, Detail, Icon string
	On                      bool
}

// PrivacyOptions word the card.
type PrivacyOptions struct{ Title string }

// Privacy toggles privacy settings; cue Toggle.
func Privacy(settings *ui.Signal[[]Setting], o PrivacyOptions) ui.Element {
	const bad = "account: Privacy needs settings"
	if settings == nil {
		panic(bad)
	}
	all := listed("Privacy", settings.Get, func(it Setting) string { return it.ID }, func(list []Setting) {
		if len(list) == 0 {
			panic(bad)
		}
		for _, it := range list {
			if it.Title == "" || it.Detail == "" {
				panic(fmt.Sprintf("account: Privacy %q needs a title and detail", it.ID))
			}
		}
	})
	def(&o.Title, "Privacy")
	root := card().Role(ui.RoleGroup)
	return root.Children(func() {
		kit.CardHead("shield", o.Title, nil)
		ui.Column().BaseStyle(s.Padding(6)).Style(filled).Children(func() {
			stagger := kit.Stagger()
			all.each(func(id string, item func() Setting) {
				on := func() bool { return item().On }
				b := switchRow(func() string { return item().Title }, func() string { return item().Detail }, func() string {
					mark := item().Icon
					def(&mark, "eye")
					return mark
				}, on, s.Padding(10, 8))
				stagger(b.Style(plain)).OnClick(func() {
					i := all.index(id)
					change(settings, i, func(it *Setting) { it.On = !it.On })
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("Privacy", "toggled", "index", i, "on", ui.Untrack(on))
				})
			})
		})
	})
}

// switchRow is a switch with icon, title and note.
func switchRow(title, detail, mark func() string, on func() bool, pad s.Attr) ui.Element {
	b := kit.Press(ui.ButtonBase().BaseStyle(row, s.Gap(12), pad).Role(ui.RoleSwitch).Label(title).Checked(on).Group().
		Style(filled, rounded(1)))
	return b.Children(func() {
		tile(mark, pick(on, s.Palette.Accent, s.Palette.TextMuted), 9)
		lines(func() {
			ui.Text(title).Style(size(0.85), bold, filled)
			kit.Muted(detail).Style(size(0.75), filled)
		})
		track(on)
	})
}
