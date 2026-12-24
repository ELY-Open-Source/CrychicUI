package mail

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NotificationSetting is one event's channel settings.
type NotificationSetting struct {
	ID, Event   string
	Email, Push bool
}

// NotificationSettingsOptions word the card; Toggle joins event and channel.
type NotificationSettingsOptions struct{ Title, Email, Push, Toggle string }

var channelBase = s.Of(across, s.Justify(s.Center), s.Width(56))

// NotificationSettings toggles channels by event; cue Toggle.
func NotificationSettings(settings *ui.Signal[[]NotificationSetting], o NotificationSettingsOptions) ui.Element {
	const want = "mail: NotificationSettings needs settings"
	if settings == nil {
		panic(want)
	}
	def(&o.Title, "Notifications")
	def(&o.Email, "Email")
	def(&o.Push, "Push")
	def(&o.Toggle, "%s %s")
	id := func(v NotificationSetting) string { return v.ID }
	list := listed(settings.Get, id, func(all []NotificationSetting) {
		if len(all) == 0 {
			panic(want)
		}
		unique("NotificationSettings", column(all, func(v NotificationSetting) string { return v.Event }))
		kit.Unique(all, id, "mail: NotificationSettings")
	})
	channels := []struct {
		name, mark string
		at         func(*NotificationSetting) *bool
	}{
		{o.Email, "mail", func(v *NotificationSetting) *bool { return &v.Email }},
		{o.Push, "bell", func(v *NotificationSetting) *bool { return &v.Push }},
	}
	root := card()
	return root.Children(func() {
		kit.CardHead("bell-ring", o.Title, nil)
		bar(s.Padding(8, 12, 4, 12)).Style(filled).Children(func() {
			ui.Box().Style(s.Grow(1))
			for _, ch := range channels {
				ui.Box().BaseStyle(channelBase, s.Gap(4)).Style(kept, muted).Children(func() {
					glyph(ch.mark, 12)
					text(ch.name, 0.7, bold, kept)
				})
			}
		})
		ui.Column().BaseStyle(s.Padding(0, 0, 6, 0)).Style(filled).Children(func() {
			stagger := kit.Stagger()
			list.each(func(id string, setting func() NotificationSetting) {
				stagger(bar(s.Padding(8, 12)).Style(filled)).Children(func() {
					text(func() string { return setting().Event }, 0.85, rest)
					for j, ch := range channels {
						on := func() bool {
							v := setting()
							return *ch.at(&v)
						}
						ui.Box().BaseStyle(channelBase).Style(kept).Children(func() {
							toggle(func() string { return fmt.Sprintf(o.Toggle, setting().Event, ch.name) }, on, func() {
								i, all := list.index(id), slices.Clone(settings.Peek())
								value := ch.at(&all[i])
								*value = !*value
								settings.Set(all)
								root.SetChanged()
								sound.Play(sound.Toggle)
								kit.Log("NotificationSettings", "toggled", "event", i, "channel", j, "on", *value)
							})
						})
					}
				})
			})
		})
	})
}
