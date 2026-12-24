package account

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Topic is one notification topic with its channels.
type Topic struct {
	ID, Name, Detail string
	Email, Push, SMS bool
}

// NotifyPrefsOptions word the card; Label takes channel and topic.
type NotifyPrefsOptions struct{ Title, Email, Push, SMS, Label string }

// NotifyPrefs toggles email, push, and SMS by topic; cue Toggle.
func NotifyPrefs(topics *ui.Signal[[]Topic], o NotifyPrefsOptions) ui.Element {
	const bad = "account: NotifyPrefs needs topics"
	if topics == nil {
		panic(bad)
	}
	all := listed("NotifyPrefs", topics.Get, func(tp Topic) string { return tp.ID }, func(list []Topic) {
		if len(list) == 0 {
			panic(bad)
		}
		for _, tp := range list {
			if tp.Name == "" {
				panic(fmt.Sprintf("account: NotifyPrefs %q needs a name", tp.ID))
			}
		}
	})
	def(&o.Title, "Notifications")
	def(&o.Email, "Email")
	def(&o.Push, "Push")
	def(&o.SMS, "SMS")
	def(&o.Label, "%s %s")
	channels := []struct {
		name, mark string
		of         func(*Topic) *bool
	}{
		{o.Email, "mail", func(tp *Topic) *bool { return &tp.Email }},
		{o.Push, "bell", func(tp *Topic) *bool { return &tp.Push }},
		{o.SMS, "message-square", func(tp *Topic) *bool { return &tp.SMS }},
	}
	root := card().Role(ui.RoleGroup)
	return root.Children(func() {
		kit.CardHead("bell-ring", o.Title, nil)
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(8), s.Padding(8, 14)).
			Style(filled, s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			ui.Box().Style(s.Grow(1))
			for _, ch := range channels {
				ui.Column().BaseStyle(s.Width(56), s.Gap(2), s.Align(s.Center)).Style(kept, muted).Children(func() {
					glyph(ch.mark, 14)
					ui.Text(ch.name).Style(size(0.7), bold, kept)
				})
			}
		})
		ui.Column().BaseStyle(s.Padding(6)).Style(filled).Children(func() {
			stagger := kit.Stagger()
			all.each(func(id string, item func() Topic) {
				stagger(listRow().BaseStyle(row, s.Gap(8), s.Padding(8))).Children(func() {
					lines(func() {
						ui.Text(func() string { return item().Name }).Style(size(0.85), bold, filled)
						kit.Muted(func() string { return item().Detail }).Style(size(0.75), filled).
							Hidden(func() bool { return item().Detail == "" })
					})
					for k, ch := range channels {
						on := func() bool {
							tp := item()
							return *ch.of(&tp)
						}
						b := kit.Press(ui.ButtonBase().BaseStyle(middle, s.Width(56), s.Padding(4, 0)).Style(kept, rounded(1)).
							Role(ui.RoleCheckBox).Label(func() string { return fmt.Sprintf(o.Label, ch.name, item().Name) }).Checked(on).Group())
						b.Children(func() { tick(on) }).OnClick(func() {
							i := all.index(id)
							change(topics, i, func(tp *Topic) { *ch.of(tp) = !*ch.of(tp) })
							root.SetChanged()
							sound.Play(sound.Toggle)
							kit.Log("NotifyPrefs", "toggled", "topic", i, "channel", k, "on", ui.Untrack(on))
						})
					}
				})
			})
		})
	})
}
