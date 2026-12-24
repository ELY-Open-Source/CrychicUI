package input

import (
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CurrencyFieldOptions tune a CurrencyField.
type CurrencyFieldOptions struct {
	// Currency is the visible symbol or code.
	Currency string
}

// CurrencyField prefixes currency and rounds to cents on blur.
func CurrencyField(label string, value *ui.Signal[float64], o CurrencyFieldOptions) ui.Element {
	if value == nil {
		panic("input: CurrencyField needs a finite value")
	}
	needFinite(value, "input: CurrencyField needs a finite value")
	def(&o.Currency, "$")
	root := stack(4)
	return root.Children(func() {
		name := caption(label)
		frame().Children(func() {
			kit.Muted(o.Currency).BaseStyle(s.Padding(8, 0, 8, 12))
			// NumberInput rounds what it is given: not the caller's value.
			whole := rounded(value, 0.01)
			shown := part(whole)
			in := ui.NumberInput(shown, 0, 1000000000, 0.01).LabelledBy(name)
			in.Style(flexible, s.PaddingY(kit.Space(2)), s.PaddingRight(kit.Space(3)), s.PaddingLeft(kit.Space(1)))
			in.OnFocusLeave(func() { value.Set(cents(value.Peek())) })
			forwardPart(root, in, shown, whole, func() { value.Set(shown.Peek()) })
		})
	})
}

// cents rounds to two decimals.
func cents(v float64) float64 { return math.Round(v*100) / 100 }
