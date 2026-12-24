package schedule

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WaitlistOptions word the card; Total is the line's length.
type WaitlistOptions struct {
	Label, Place, Of, Ahead, Next string
	// Total follows; nil or zero shows none.
	Total func() int
}

// Waitlist shows a position with rolling digits.
func Waitlist[V ui.FloatValue](position V, o WaitlistOptions) ui.Element {
	read := whole(position)
	total := func() int {
		if o.Total == nil {
			return 0
		}
		return o.Total()
	}
	at := ui.NewMemo(func() int {
		n, all := read(), total()
		if n < 1 || all < 0 || (all > 0 && n > all) {
			panic(fmt.Sprintf("schedule: Waitlist position %d of %d is invalid", n, all))
		}
		return n
	})
	def(&o.Label, "Your place in line")
	def(&o.Place, "#%d")
	def(&o.Of, "of %d")
	def(&o.Ahead, "%d ahead of you")
	def(&o.Next, "You're next")
	return card(s.Gap(12), s.Padding(16)).Children(func() {
		ui.Row().Style(filled, s.Gap(kit.Space(3))).Children(func() {
			tile("users", always(s.Palette.Accent))
			ui.Text(o.Label).Style(rem(0.85), bold, flexible)
		})
		ui.Row().Style(s.Gap(kit.Space(2)), s.Align(s.End)).Children(func() {
			kit.Numeric(func() string { return fmt.Sprintf(o.Place, at.Get()) }).Style(rem(2.4), bold, s.TextColor(s.Palette.Accent))
			ui.Show(func() bool { return total() > 0 }, func() {
				kit.Muted(func() string { return fmt.Sprintf(o.Of, total()) }).BaseStyle(s.Padding(0, 0, 6, 0)).Style(rem(0.9))
			})
		})
		ui.Row().Style(filled, s.Gap(kit.Space(1))).Children(func() {
			places(func() int { return min(at.Get()-1, 9) }, func(i int) {
				dot := ui.Box().BaseStyle(s.Size(20)).Style(round, s.Background(s.Palette.TextMuted.Alpha(0.25)))
				kit.Arrive(dot, kit.From{Scale: 0.4, Fade: 1}, time.Duration(i)*30*time.Millisecond)
			})
			ui.Box().BaseStyle(s.Size(28)).Style(round, s.Background(s.Palette.Accent), s.BorderWidth(kit.Space(0.75)), s.BorderColor(s.Palette.Accent.Alpha(0.3)))
		})
		kit.Muted(func() string {
			if n := at.Get() - 1; n > 0 {
				return fmt.Sprintf(o.Ahead, n)
			}
			return o.Next
		}).ContentTransition(ui.ContentTransition{}).Style(rem(0.8))
	})
}
