package finance

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Bill is one due bill; Icon is a Lucide name.
type Bill struct {
	ID, Name, Due string
	Amount        float64
	Icon          string
	Overdue       bool
}

// BillsOptions word the card; PayFor names each pay button.
type BillsOptions struct{ Title, Pay, PayFor, Paid, AllPaid string }

var payLook = s.Of(kept, pill, s.TextColor(s.Palette.AccentText), s.Background(s.Palette.Accent),
	s.Hover(s.Background(s.Palette.AccentHover)))

// Bills lists bills; paid holds paid IDs; cue Success.
func Bills[V ui.ListValue[Bill]](bills V, paid *ui.Signal[[]string], currency string, o BillsOptions) ui.Element {
	def(&o.Title, "Upcoming bills")
	const short = "finance: Bills needs bills, one paid flag each and a currency"
	if paid == nil {
		panic(short)
	}
	done := func(id string) bool { return slices.Contains(paid.Get(), id) }
	name := func(b Bill) string { return b.Name }
	list := listed(bills, func(b Bill) string { return b.ID }, fmt.Sprintf("finance: Bills %q", o.Title), func(all []Bill) {
		if len(all) == 0 || currency == "" {
			panic(short)
		}
		for i, b := range all {
			if b.Name == "" || b.Due == "" || b.Amount <= 0 || !finite(b.Amount) || twins(all, i, name) {
				panic(fmt.Sprintf("finance: Bills bill %q needs a unique name, a due date and a positive amount", b.Name))
			}
		}
	})
	due := checked(func() float64 {
		for _, id := range paid.Get() {
			if !list.has(id) {
				panic(short)
			}
		}
		sum := list.sum(func(b Bill) float64 {
			if done(b.ID) {
				return 0
			}
			return b.Amount
		})
		if !finite(sum) {
			panic("finance: Bills total overflows")
		}
		return sum
	})
	def(&o.Pay, "Pay")
	def(&o.PayFor, "Pay %s")
	def(&o.Paid, "Paid")
	def(&o.AllPaid, "All bills paid")
	root := card(8)
	pay := func(id string) {
		if slices.Contains(paid.Peek(), id) {
			return
		}
		paid.Set(append(slices.Clone(paid.Peek()), id))
		root.SetChanged()
		sound.Play(sound.Success)
		kit.Log("Bills", "paid", "index", list.index(id))
	}
	return root.Children(func() {
		kit.CardHead("calendar", o.Title, func() { money(due.Get, currency, 1).Style(bold, kept) })
		ui.Show(func() bool { return due.Get() == 0 }, func() {
			banner := ui.Row().BaseStyle(noteBase, s.Margin(8, 12, 0, 12)).Style(noteLook, corners())
			// The margin stands outside the width.
			banner.Style(s.Width(s.Auto), s.AlignSelf(s.Stretch))
			kit.Arrive(banner, kit.From{Scale: 0.95, Fade: 1}, 0).Children(func() {
				glyph("circle-check", 16)
				word(o.AllPaid, 0.85).Style(bold)
			})
		})
		ui.Column().BaseStyle(listBase).Style(filled).Children(func() {
			arrive := kit.Stagger()
			list.each(func(id string, bill func() Bill, at func() int) {
				settled := func() bool { return done(id) }
				late := func() bool { return bill().Overdue && !settled() }
				tint := hue(at)
				arrive(entry(list.notLast(at))).Children(func() {
					tile(func() string {
						if mark := bill().Icon; mark != "" {
							return mark
						}
						return "receipt"
					}, func() s.Color {
						if late() {
							return s.Palette.Danger
						}
						return tint()
					}, 10)
					stack(2, func() {
						line(func() string { return bill().Name }, 0.9).Style(bold, filled)
						line(func() string { return bill().Due }, 0.75).
							Style(filled, s.TextColor(pick(late, s.Palette.Danger, s.Palette.TextMuted)))
					})
					money(func() float64 { return bill().Amount }, currency, 0.85).Style(bold, kept,
						s.When(settled, s.TextColor(s.Palette.TextMuted), s.Strikethrough(true)))
					ui.Show(settled, func() {
						kit.Arrive(kit.Chip(o.Paid, s.Palette.Success), popping, 0)
					}, func() {
						kit.Press(ui.ButtonBase().BaseStyle(across, centered, s.Padding(4, 12)).Style(payLook)).
							Label(func() string { return fmt.Sprintf(o.PayFor, bill().Name) }).
							OnClick(func() { pay(id) }).Children(func() { word(o.Pay, 0.8).Style(bold) })
					})
				})
			})
		})
	})
}
