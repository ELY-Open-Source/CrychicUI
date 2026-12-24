package finance

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BalanceOptions word the card; Change sits under the amount.
type BalanceOptions struct{ Label, Show, Hide, Mask, Change string }

// Balance shows rolling digits with a hide toggle; cue Toggle.
func Balance[V ui.FloatValue](amount V, currency string, hidden *ui.Signal[bool], o BalanceOptions) ui.Element {
	read := num(amount)
	value := checked(func() float64 {
		v := read()
		if hidden == nil || !finite(v) || currency == "" {
			panic(fmt.Sprintf("finance: Balance needs a finite amount, a currency and bound state, got %v", v))
		}
		return v
	})
	def(&o.Label, "Available balance")
	def(&o.Show, "Show balance")
	def(&o.Hide, "Hide balance")
	def(&o.Mask, "••••••")
	root := card(8, stackBase)
	return root.Children(func() {
		row(10, func() {
			tile("wallet", always(s.Palette.Accent), 10)
			line(o.Label, 0.85).Style(muted, rest)
			roundButton(pick(hidden.Get, o.Show, o.Hide), pick(hidden.Get, "eye", "eye-off"), 36, 16).Style(muted).OnClick(func() {
				hidden.Set(!hidden.Peek())
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("Balance", "visibility", "hidden", hidden.Peek())
			})
		})
		from := kit.From{Scale: 0.9, Fade: 1}
		ui.Show(hidden, func() {
			kit.Arrive(ui.Text(o.Mask).Style(bold, rem(2)), from, 0)
		}, func() {
			kit.Arrive(money(value.Get, currency, 2).
				Style(bold, s.When(func() bool { return value.Get() < 0 }, s.TextColor(s.Palette.Danger))), from, 0)
		})
		if o.Change != "" {
			ui.Text(o.Change).Style(rem(0.8), muted, filled)
		}
	})
}
