package schedule

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReminderOptions are the reminder labels.
type ReminderOptions struct{ Label string }

var (
	remindBase = s.Of(across, s.Gap(12), s.Padding(12))
	chipsBase  = s.Of(across, s.Gap(6), s.Wrap(true))
)

// Reminder selects remind-me options; cue Select.
func Reminder[V ui.ListValue[string]](choice *ui.Signal[string], options V, o ReminderOptions) ui.Element {
	read := kit.List[string](options)
	if choice == nil || read == nil {
		panic("schedule: Reminder needs options")
	}
	all := ui.NewMemoFunc(func() []string {
		list := read()
		if len(list) == 0 {
			panic("schedule: Reminder needs options")
		}
		for i, option := range list {
			if option == "" || slices.Contains(list[:i], option) {
				panic(fmt.Sprintf("schedule: Reminder option %q is empty or repeated", option))
			}
		}
		return list
	}, nil)
	def(&o.Label, "Remind me")
	set := func() bool { return slices.Contains(all.Get(), choice.Get()) }
	root := card(remindBase)
	return root.Children(func() {
		bell := ui.Box().BaseStyle(centered, s.Size(32)).Style(kept, eased, s.Radius(kit.Radius(1)),
			s.Background(pick(set, s.Palette.Warning.Alpha(0.14), s.Palette.TextMuted.Alpha(0.1))))
		bell.Children(func() {
			ui.DynamicOn(pick(set, "bell-ring", "bell"), func(name string) {
				swing := ui.Keyframes([]ui.Keyframe{{Value: -30}, {At: 200 * time.Millisecond, Ease: ui.EaseOut}})
				kit.Arrive(glyph(name, 16), kit.From{Fade: 1}, 0).Style(ui.LivePose(ui.AnimatedPose{Rotate: swing}),
					s.TextColor(pick(set, s.Palette.Warning, s.Palette.TextMuted)))
			})
		})
		ui.Column().BaseStyle(s.Gap(6)).Style(flexible).Children(func() {
			ui.Text(o.Label).Style(rem(0.8), bold)
			ui.Box().BaseStyle(chipsBase).Style(filled).Children(func() {
				ui.For(all, func(v string) string { return v }, func(option string) {
					pill(option, func() bool { return choice.Get() == option }, s.Palette.Warning, func() {
						ui.Text(option).Style(rem(0.75), bold, kept)
					}).OnClick(func() {
						if choice.Peek() == option {
							return
						}
						choice.Set(option)
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("Reminder", "selected", "option", option)
					})
				})
			})
		})
	})
}
