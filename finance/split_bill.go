package finance

import (
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SplitBillOptions word the card.
type SplitBillOptions struct{ Title, People, Each, Decrease, Increase string }

var (
	faceMove = s.Of(ui.Animate(&ui.Transition{Animation: ui.Bouncy, Opacity: true, Pose: true, Position: true}),
		s.Enter(s.Scale(0.4), s.Opacity(0)), s.Exit(s.Scale(0.4), s.Opacity(0)))
	personBase = s.Of(centered, s.Size(32))
	personLook = s.Of(kept, pill, s.BorderWidth(2), s.BorderColor(s.Palette.Background))
)

// SplitBill splits a total among people; cue Tick.
func SplitBill[V ui.FloatValue](total V, people *ui.Signal[int], currency string, o SplitBillOptions) ui.Element {
	const bad = "finance: SplitBill has invalid data"
	if people == nil || currency == "" {
		panic(bad)
	}
	read := num(total)
	bill := checked(func() float64 {
		v, n := read(), people.Get()
		if v < 0 || !finite(v) || n < 1 || n > 100 {
			panic(bad)
		}
		return v
	})
	def(&o.Title, "Split the bill")
	def(&o.People, "People")
	def(&o.Each, "Per person")
	def(&o.Decrease, "Decrease")
	def(&o.Increase, "Increase")
	root := card(8)
	can := func(by int) bool { n := people.Get() + by; return n >= 1 && n <= 100 }
	return root.Children(func() {
		kit.CardHead("receipt", o.Title, func() { money(bill.Get, currency, 1).Style(bold, kept) })
		ui.Column().BaseStyle(bodyBase).Style(filled).Children(func() {
			row(8, func() {
				stack(6, func() {
					word(o.People, 0.8).Style(muted)
					faces(people.Get)
				})
				ui.Row().BaseStyle(across, s.Gap(4), s.Padding(2)).Style(kept, pill, outlined).Role(ui.RoleGroup).Label(o.People).Children(func() {
					counter(people.Get, 24, o.Decrease, o.Increase, can, func(by int) {
						people.Set(people.Peek() + by)
						root.SetChanged()
						sound.Play(sound.Tick)
						kit.Log("SplitBill", "people", "value", people.Peek())
					})
				})
			})
			ui.Row().BaseStyle(footBase).Style(filled, corners(), s.Background(s.Palette.Accent.Alpha(0.08))).Children(func() {
				ui.Text(o.Each).Style(bold, rest, s.SingleLine(true))
				money(func() float64 { return bill.Get() / float64(people.Get()) }, currency, 1.4).
					Style(bold, kept, s.TextColor(s.Palette.Accent))
			})
		})
	})
}

// faces shows up to six people and counts the others.
func faces(people func() int) {
	const most = 6
	c := ui.Current()
	ui.Row().Children(func() {
		ui.For(func() []int {
			seats := make([]int, min(people(), most))
			for i := range seats {
				seats[i] = i
			}
			return seats
		}, func(i int) int { return i }, func(i int) {
			ink := hue(always(i))
			face := ui.Box().BaseStyle(personBase).Style(personLook, faceMove, s.TextColor(ink),
				s.Background(func() s.Color { return ink().Mix(c.Theme().Resolve(s.Palette.Background), 0.8) }))
			if i > 0 {
				face.Style(s.MarginStart(kit.Space(-2)))
			}
			face.Children(func() { glyph("user", 14) })
		})
		ui.Show(func() bool { return people() > most }, func() {
			ui.Box().BaseStyle(personBase).Style(personLook, s.MarginStart(kit.Space(-2)), s.Background(s.Palette.SurfaceHover)).
				Children(func() { figure(func() string { return "+" + strconv.Itoa(max(1, people()-most)) }, 0.7).Style(bold) })
		})
	})
}
