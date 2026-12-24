package finance

import (
	"fmt"
	"reflect"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Charge is one invoice line.
type Charge struct {
	ID, Label string
	Amount    float64
}

// InvoiceOptions word the invoice; To and Date are caller meta.
type InvoiceOptions struct{ Subtotal, Tax, Total, To, Date string }

// str reads any text value; nil is empty.
func str[V ui.StringValue](v V) func() string {
	if kit.IsNil(v) {
		return always("")
	}
	switch x := any(v).(type) {
	case func() string:
		return x
	case ui.Reader[string]:
		return x.Get
	}
	return always(reflect.ValueOf(v).String())
}

// Invoice shows lines, subtotal, tax, total and a status chip.
func Invoice[S ui.StringValue, L ui.ListValue[Charge], X ui.FloatValue](number string, status S, lines L, tax X, currency string, o InvoiceOptions) ui.Element {
	state, readTax := str(status), num(tax)
	short := fmt.Sprintf("finance: Invoice %q needs a status, lines, tax of zero or more and a currency", number)
	list := listed(lines, func(l Charge) string { return l.ID }, fmt.Sprintf("finance: Invoice %q", number), func(all []Charge) {
		if v := readTax(); number == "" || state() == "" || len(all) == 0 || v < 0 || !finite(v) || currency == "" {
			panic(short)
		}
		for _, l := range all {
			if l.Label == "" || !finite(l.Amount) {
				panic(fmt.Sprintf("finance: Invoice %q line %q needs a finite amount", number, l.Label))
			}
		}
	})
	sub := func() float64 { return list.sum(func(l Charge) float64 { return l.Amount }) }
	sum := checked(func() float64 {
		v := sub() + readTax()
		if !finite(v) {
			panic(fmt.Sprintf("finance: Invoice %q total overflows", number))
		}
		return v
	})
	def(&o.Subtotal, "Subtotal")
	def(&o.Tax, "Tax")
	def(&o.Total, "Total")
	pair := func(label string, value func() float64) {
		row(8, func() {
			ui.Text(label).Style(muted, rem(0.85), rest)
			money(value, currency, 0.85).Style(kept)
		})
	}
	return card(8, stackBase).Children(func() {
		row(10, func() {
			tile("file-text", always(s.Palette.Accent), 10)
			stack(2, func() {
				ui.Text(number).Style(bold, filled, s.MinWidth(0), s.SingleLine(true))
				meta := o.To
				if o.Date != "" && meta != "" {
					meta += " · "
				}
				if meta += o.Date; meta != "" {
					line(meta, 0.75).Style(muted, filled)
				}
			})
			kit.Arrive(kit.Chip(state, s.Palette.Accent), popping, 150*time.Millisecond)
		})
		ui.Column().BaseStyle(s.Gap(8), s.Padding(12, 0)).
			Style(filled, s.BorderWidth(1, 0, 1, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			arrive := kit.Stagger()
			list.each(func(_ string, charge func() Charge, _ func() int) {
				arrive(ui.Row().BaseStyle(across, s.Gap(8)).Style(filled)).Children(func() {
					ui.Text(func() string { return charge().Label }).Style(rem(0.85), rest)
					money(func() float64 { return charge().Amount }, currency, 0.85).Style(kept)
				})
			})
		})
		ui.Column().BaseStyle(s.Gap(6)).Style(filled).Children(func() {
			pair(o.Subtotal, sub)
			pair(o.Tax, readTax)
		})
		row(8, func() {
			ui.Text(o.Total).Style(bold, rest)
			money(sum.Get, currency, 1.2).Style(bold, kept)
		})
	})
}
