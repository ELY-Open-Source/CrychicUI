package health

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CaloriesOptions word the card's ring and stats.
type CaloriesOptions struct{ Title, Left, Over, Eaten, Burned, Goal, Unit string }

// energy is a day's kilocalories.
type energy struct{ eaten, burned, goal int }

func (e energy) left() int { return e.goal - e.eaten + e.burned }

// Calories rings what is left after eaten and burned.
func Calories[E, B, G ui.FloatValue](eaten E, burned B, goal G, o CaloriesOptions) ui.Element {
	def(&o.Title, "Calories")
	in, out, target := whole(eaten), whole(burned), whole(goal)
	now := ui.NewMemo(func() energy {
		e := energy{in(), out(), target()}
		if e.eaten < 0 || e.burned < 0 || e.goal < 1 || e.eaten > 1e6 || e.burned > 1e6 || e.goal > 1e6 {
			panic(fmt.Sprintf("health: Calories %q needs eaten and burned of 0 to 1,000,000 and a goal of 1 or more", o.Title))
		}
		return e
	})
	def(&o.Left, "%s left")
	def(&o.Over, "%s over")
	def(&o.Eaten, "Eaten")
	def(&o.Burned, "Burned")
	def(&o.Goal, "Goal")
	def(&o.Unit, "kcal")
	number := grouped()
	ink := func() s.Color {
		if now.Get().left() < 0 {
			return s.Palette.Danger
		}
		return s.Palette.Success
	}
	word := func() string {
		if left := now.Get().left(); left < 0 {
			return fmt.Sprintf(o.Over, number(-left))
		}
		return fmt.Sprintf(o.Left, number(now.Get().left()))
	}
	share := func() float64 { return 1 - float64(now.Get().left())/float64(now.Get().goal) }
	return card(across, s.Gap(16), s.Padding(16)).Role(ui.RoleGroup).Children(func() {
		dial(30, share, ink, func() {
			ui.Column().Style(s.Align(s.Center)).Children(func() {
				kit.Numeric(word).BaseStyle(s.MaxWidth(96)).Style(rem(0.95), bold, s.SingleLine(true), s.TextColor(ink))
				kit.Muted(o.Unit).Style(rem(0.66), kept)
			})
		}).Label(o.Title).Value(func() string { return word() + " " + o.Unit })
		ui.Column().BaseStyle(s.Gap(10)).Style(flexible).Children(func() {
			arrive := kit.Stagger()
			for _, stat := range []struct {
				name, mark string
				n          func() int
				ink        s.Color
			}{
				{o.Goal, "target", func() int { return now.Get().goal }, s.Palette.TextMuted},
				{o.Eaten, "utensils", func() int { return now.Get().eaten }, s.Palette.Warning},
				{o.Burned, "flame", func() int { return now.Get().burned }, s.Palette.Danger},
			} {
				arrive(ui.Box().BaseStyle(across, s.Gap(8)).Style(filled)).Children(func() {
					glyph(stat.mark, 16).Style(s.TextColor(stat.ink))
					kit.Muted(stat.name).Style(rem(0.76), restLine)
					kit.Numeric(func() string { return number(stat.n()) }).Style(rem(0.88), bold, kept)
				})
			}
		})
	})
}
