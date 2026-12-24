package game

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// XPBarOptions word the bar; XP takes earned and needed.
type XPBarOptions struct{ Level, XP, Up string }

// XPBar shows level progress; a new level plays Success.
func XPBar[L, X, N ui.FloatValue](level L, xp X, need N, o XPBarOptions) ui.Element {
	def(&o.Level, "Level %d")
	type progress struct{ level, xp, need int }
	readLevel, readXP, readNeed := whole(level), whole(xp), whole(need)
	now := ui.NewMemo(func() progress {
		v := progress{readLevel(), readXP(), readNeed()}
		if v.level < 1 || v.need <= 0 || v.xp < 0 || v.xp >= v.need {
			panic(fmt.Sprintf("game: XPBar %q needs a level of 1 or more and 0 <= xp < need", fmt.Sprintf(o.Level, v.level)))
		}
		return v
	})
	def(&o.XP, "%s / %s XP")
	def(&o.Up, "Level up!")
	at := func() int { return now.Get().level }
	share := func() float64 { return float64(now.Get().xp) / float64(now.Get().need) }
	name := func() string { return fmt.Sprintf(o.Level, at()) }
	fresh, later := ui.NewSignal(false), timer()
	ui.Watch(at, func(n, last int) {
		if last == 0 || n <= last {
			return
		}
		fresh.Set(true)
		later(2*time.Second, func() { fresh.Set(false) })
		sound.Play(sound.Success)
		kit.Log("XPBar", "levelled", "level", n)
	})
	number := grouped()
	root := card(across, s.Gap(12), s.Padding(12, 16)).Role(ui.RoleMeter).Label(name).Range(0, 1, share)
	return root.Children(func() {
		ink := blend(s.Palette.Warning, s.Palette.Text, 0.3)
		ui.DynamicOn(at, func(n int) {
			badge := ui.Box().BaseStyle(centered, s.Size(44)).Style(kept, pill, s.Background(s.Palette.Warning.Alpha(0.15)),
				s.BorderWidth(kit.Space(0.5)), s.BorderColor(s.Palette.Warning), s.TextColor(ink))
			turnIn(badge, 0.5, -30, 0).Children(func() {
				kit.Numeric(fmt.Sprint(n)).BaseStyle(s.MaxWidth(36)).Style(bold, s.SingleLine(true))
			})
		})
		ui.Column().BaseStyle(s.Gap(6)).Style(flexible).Children(func() {
			ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
				ui.Text(name).BaseStyle(s.MaxWidth(96)).Style(rem(0.82), bold, kept, s.SingleLine(true))
				shown(kit.Chip(o.Up, s.Palette.Warning), fresh.Get)
				kit.Muted(func() string { return fmt.Sprintf(o.XP, number(now.Get().xp), number(now.Get().need)) }).
					Style(mono, rem(0.7), restLine, s.TextAlign(s.End))
			})
			// Each level gets a fresh bar that grows from empty.
			ui.DynamicOn(at, func(int) { bar(share, steady(s.Palette.Warning), 2.5) })
		})
	})
}
