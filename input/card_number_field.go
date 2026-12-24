package input

import (
	"strconv"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CardNumberFieldOptions tune a CardNumberField.
type CardNumberFieldOptions struct {
	// Label is caller copy.
	Label string
}

// CardNumberField groups card digits and swaps its brand icon.
func CardNumberField(value *ui.Signal[string], o CardNumberFieldOptions) ui.Element {
	if value == nil {
		panic("input: CardNumberField needs a value")
	}
	def(&o.Label, "Card number")
	root := stack(4)
	return root.Children(func() {
		name := caption(o.Label)
		frame().Children(func() {
			in := bare(value, o.Label, fieldPad)
			in.LabelledBy(name)
			forwardIf(root, in.Element, shaped(in, value, groupCardDigits))
			glyph(func() *ui.SVG { return icon.Must(cardBrandIcon(value.Get())) }).
				Style(s.TextColor(s.Palette.TextMuted)).ContentTransition(ui.ContentTransition{})
		})
	})
}

// groupCardDigits formats card digits in fours.
func groupCardDigits(s string) string {
	d := asciiDigits(s)
	if len(d) > 19 {
		d = d[:19]
	}
	var parts []string
	for len(d) > 4 {
		parts = append(parts, d[:4])
		d = d[4:]
	}
	if d != "" {
		parts = append(parts, d)
	}
	return strings.Join(parts, " ")
}

// cardBrandIcon picks an icon from a card prefix.
func cardBrandIcon(s string) string {
	digits := asciiDigits(s)
	if strings.HasPrefix(digits, "4") {
		return "credit-card-check"
	}
	if strings.HasPrefix(digits, "34") || strings.HasPrefix(digits, "37") {
		return "landmark"
	}
	if strings.HasPrefix(digits, "5") {
		return "wallet-cards"
	}
	if len(digits) >= 4 {
		if n, err := strconv.Atoi(digits[:4]); err == nil && n >= 2221 && n <= 2720 {
			return "wallet-cards"
		}
	}
	return "credit-card"
}
