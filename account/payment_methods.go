package account

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Card is one saved payment card.
type Card struct {
	ID, Brand, Last4, Expiry string
}

// PaymentMethodsOptions word the card; Ending, Expires and Label are formats.
type PaymentMethodsOptions struct{ Title, Ending, Expires, Default, Label string }

// chosenTint fills a checked card in the accent.
var chosenTint = s.Checked(s.Background(s.Palette.Accent.Alpha(0.06)))

// PaymentMethods picks the default card; cue Select.
func PaymentMethods[V ui.ListValue[Card]](cards V, chosen *ui.Signal[string], o PaymentMethodsOptions) ui.Element {
	const bad = "account: PaymentMethods needs cards and a choice"
	read := kit.List[Card](cards)
	if read == nil || chosen == nil {
		panic(bad)
	}
	all := listed("PaymentMethods", read, func(it Card) string { return it.ID }, func(list []Card) {
		if len(list) == 0 {
			panic(bad)
		}
		for _, it := range list {
			if it.Brand == "" || len(it.Last4) != 4 || it.Expiry == "" {
				panic(fmt.Sprintf("account: PaymentMethods %q needs a brand, four last digits and expiry", it.ID))
			}
		}
	})
	def(&o.Title, "Payment methods")
	def(&o.Ending, "•••• %s")
	def(&o.Expires, "Expires %s")
	def(&o.Default, "Default")
	def(&o.Label, "%s ending %s")
	inks := []s.Color{s.Palette.Accent, s.Palette.Warning, s.Palette.Success, s.Palette.Danger}
	root := card().Role(ui.RoleRadioGroup).Label(o.Title)
	return root.Children(func() {
		kit.CardHead("credit-card", o.Title, nil)
		ui.Column().BaseStyle(s.Gap(8), s.Padding(12)).Style(filled).Children(func() {
			stagger := kit.Stagger()
			all.each(func(id string, item func() Card) {
				on := func() bool { return chosen.Get() == id }
				ink := func() s.Color { return inks[max(0, all.at(id))%len(inks)] }
				b := kit.Press(ui.ButtonBase().BaseStyle(row, s.Gap(12), s.Padding(10, 12)).Role(ui.RoleRadio).Checked(on).
					Label(func() string { return fmt.Sprintf(o.Label, item().Brand, item().Last4) }).
					Style(filled, rounded(1), plain, edged, chosenTint))
				choose(root, b, chosen, id, sound.Select, func() { kit.Log("PaymentMethods", "default", "index", all.index(id)) })
				stagger(b).Children(func() {
					ui.Column().BaseStyle(s.Size(64, 40), s.Padding(4)).Style(kept, rounded(0.75), s.TextColor(ink),
						s.Background(func() s.Color { return ink().Alpha(0.16) })).Children(func() {
						ui.Text(func() string { return item().Brand }).Style(size(0.6), bold, filled, single)
					})
					lines(func() {
						headline(func() string { return fmt.Sprintf(o.Ending, item().Last4) }).Style(mono)
						meta(func() string { return fmt.Sprintf(o.Expires, item().Expiry) }).Style(filled)
					})
					ui.Show(on, func() { kit.Arrive(kit.Chip(o.Default, s.Palette.Accent), kit.From{Scale: 0.6, Fade: 1}, 0) })
				})
			})
		})
	})
}
