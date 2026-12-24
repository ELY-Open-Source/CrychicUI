package devtools

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LevelFilterOptions name Debug to Error.
type LevelFilterOptions struct{ Levels [4]string }

// LevelFilter toggles Debug to Error chips with counts; cue Toggle.
func LevelFilter(on *ui.Signal[[4]bool], counts func() [4]int, o LevelFilterOptions) ui.Element {
	if on == nil || counts == nil {
		panic("devtools: LevelFilter needs state")
	}
	now := checked(func() [4]int {
		all := counts()
		for i, n := range all {
			if n < 0 {
				panic(fmt.Sprintf("devtools: LevelFilter count %d for level %d is negative", n, i))
			}
		}
		return all
	})
	for i, name := range [...]string{"Debug", "Info", "Warn", "Error"} {
		def(&o.Levels[i], name)
	}
	root := ui.Box().BaseStyle(across, s.Gap(8)).Style(s.Wrap(true)).Role(ui.RoleGroup)
	return kit.Arrive(root, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
		arrive := kit.Stagger()
		for i, name := range o.Levels {
			ink := levelInk(Level(i))
			b := kit.Press(ui.ButtonBase().BaseStyle(across, s.Gap(6), s.Padding(5, 10)).Style(kept, round, snappy,
				s.BorderWidth(1), s.Background(s.Palette.Background), s.BorderColor(s.Palette.Border), muted,
				s.Hover(s.Background(s.Palette.SurfaceHover)),
				s.Checked(s.Background(ink.Alpha(0.14)), s.BorderColor(ink), s.TextColor(ink))))
			b.Label(name).Checked(func() bool { return on.Get()[i] }).OnClick(func() {
				all := on.Peek()
				all[i] = !all[i]
				on.Set(all)
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("LevelFilter", "toggled", "level", i, "on", all[i])
			})
			arrive(b).Children(func() {
				size := ui.AnimateTo(func() float32 { return 0.6 + 0.4*unit(on.Get()[i]) }, ui.Bouncy)
				light(always(ink), 2).Style(ui.LivePose(func() s.Transform { return s.Transform{Scale: size.Get()} }))
				ui.Text(name).Style(rem(0.8), bold, kept)
				kit.Numeric(func() string { return fmt.Sprint(now.Get()[i]) }).Style(rem(0.72), muted, kept)
			})
		}
	})
}
