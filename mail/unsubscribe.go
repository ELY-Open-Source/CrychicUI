package mail

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UnsubscribeOptions word the form and the done note.
type UnsubscribeOptions struct{ Title, Confirm, Done string }

var (
	radioBase = s.Of(middle, s.Size(18))
	radioLook = s.Of(kept, pill, eased, s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	radioDot  = s.Of(pill, s.Background(s.Palette.Accent), s.Scale(0), ui.Animate(&ui.Transition{Animation: ui.Bouncy}))
	doneBase  = s.Of(across, s.Gap(8), s.Padding(8, 10))
	doneLook  = s.Of(filled, s.Background(s.Palette.Success.Alpha(0.12)), s.TextColor(s.Palette.Success))
)

// Unsubscribe confirms a selected reason; cue Success.
func Unsubscribe[V ui.ListValue[string]](reasons V, reason *ui.Signal[string], confirmed *ui.Signal[bool], o UnsubscribeOptions) ui.Element {
	const want = "mail: Unsubscribe needs reasons and state"
	read := kit.List[string](reasons)
	if read == nil || reason == nil || confirmed == nil {
		panic(want)
	}
	def(&o.Title, "Why are you leaving?")
	def(&o.Confirm, "Unsubscribe")
	def(&o.Done, "You are unsubscribed")
	list := listed(read, same, func(all []string) {
		if len(all) == 0 {
			panic(want)
		}
		unique("Unsubscribe", all)
	})
	ready := ui.NewMemo(func() bool { return slices.Contains(list.all.Get(), reason.Get()) && !confirmed.Get() })
	root := card()
	return root.Children(func() {
		bar(s.Gap(10), s.Padding(12, 12, 4, 12)).Style(filled).Children(func() {
			tile("mail-x", always(s.Palette.Danger))
			text(o.Title, 0.9, bold, rest)
		})
		ui.Column().BaseStyle(s.Gap(2), s.Padding(6)).Style(filled).Children(func() {
			stagger := kit.Stagger()
			list.each(func(item string, _ func() string) {
				on := func() bool { return reason.Get() == item }
				pickIt := choose(root, reason, item, func() { kit.Log("Unsubscribe", "reason", "index", list.index(item)) })
				b := row(item, on, func() {
					if !confirmed.Peek() {
						pickIt()
					}
				}).Disabled(confirmed)
				stagger(b).Children(func() {
					bar(s.Gap(10)).Style(filled).Children(func() {
						ui.Box().BaseStyle(radioBase).Style(radioLook, s.When(on, s.BorderColor(s.Palette.Accent))).Children(func() {
							ui.Box().BaseStyle(s.Size(10)).Style(radioDot, s.When(on, s.Scale(1)))
						})
						text(item, 0.85, rest)
					})
				})
			})
		})
		ui.Column().BaseStyle(s.Padding(4, 12, 12, 12)).Style(filled).Children(func() {
			ui.Show(confirmed, func() {
				note := ui.Box().BaseStyle(doneBase).Style(doneLook, s.Radius(kit.Radius(1)))
				kit.Arrive(note, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
					glyph("circle-check", 16)
					text(o.Done, 0.85, bold, rest)
				})
			})
			confirm := kit.Press(ui.ButtonBase().BaseStyle(middle, s.Padding(8, 12)).Style(filled, s.Radius(kit.Radius(1)),
				s.TextColor(s.Palette.AccentText), shade(s.Hover, always(s.Palette.Danger), s.Palette.Text, 0.12)).Label(o.Confirm))
			confirm.Disabled(func() bool { return !ready.Get() }).OnClick(func() {
				if !ready.Peek() {
					return
				}
				confirmed.Set(true)
				root.SetChanged()
				sound.Play(sound.Success)
				kit.Log("Unsubscribe", "confirmed")
			}).Children(func() { text(o.Confirm, 0.85, bold) })
		})
	})
}
