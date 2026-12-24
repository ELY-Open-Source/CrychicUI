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

// ScheduleSendOptions are the send-later labels.
type ScheduleSendOptions struct{ Label, DateFormat string }

var (
	sendBase = s.Of(across, s.Gap(12), s.Padding(6, 8))
	sendLook = s.Of(filled, s.Background(s.Palette.SurfaceHover.Alpha(0)), s.Hover(s.Background(s.Palette.SurfaceHover.Alpha(0.7))),
		s.Checked(s.Background(s.Palette.Accent.Alpha(0.12))))
)

// ScheduleSend selects send-later choices; cue Select.
func ScheduleSend[V ui.ListValue[time.Time]](choice *ui.Signal[time.Time], options V, o ScheduleSendOptions) ui.Element {
	read := kit.List[time.Time](options)
	if choice == nil || read == nil {
		panic("schedule: ScheduleSend needs choices")
	}
	all := ui.NewMemoFunc(func() []time.Time {
		list := read()
		if len(list) == 0 {
			panic("schedule: ScheduleSend needs choices")
		}
		for i, option := range list {
			if option.IsZero() {
				panic("schedule: ScheduleSend option must not be zero")
			}
			if slices.ContainsFunc(list[:i], option.Equal) {
				panic(fmt.Sprintf("schedule: ScheduleSend option %v repeats", option))
			}
		}
		return list
	}, nil)
	def(&o.Label, "Schedule send")
	def(&o.DateFormat, "Jan 02 15:04")
	root := card()
	return root.Children(func() {
		kit.CardHead("send", o.Label, nil)
		ui.Column().BaseStyle(s.Gap(4), s.Padding(8)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(all.Get, instant, func(_ [2]int64, option func() time.Time) {
				on := func() bool { return choice.Get().Equal(option()) }
				text := func() string { return option().Format(o.DateFormat) }
				b := kit.Press(ui.ButtonBase().BaseStyle(sendBase).Label(text).Checked(on)).Style(sendLook, s.Radius(kit.Radius(1)))
				b.OnClick(func() {
					at := option()
					if choice.Peek().Equal(at) {
						return
					}
					choice.Set(at)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("ScheduleSend", "selected", "index", slices.IndexFunc(all.Peek(), at.Equal))
				})
				arrive(b).Children(func() {
					tile(func() string {
						switch h := option().Hour(); {
						case h < 12:
							return "sunrise"
						case h < 18:
							return "sun"
						}
						return "moon"
					}, pick(func() bool { return option().Hour() < 18 }, s.Palette.Warning, s.Palette.Accent))
					ui.Text(text).Style(rem(0.85), bold, restLine)
					check(on, "circle-check", 16, s.TextColor(s.Palette.Accent))
				})
			})
		})
	})
}
