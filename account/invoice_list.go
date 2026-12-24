package account

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Invoice is one downloadable billing invoice.
type Invoice struct {
	ID, Number, Date, Amount, URL string
	Paid                          bool
}

// InvoiceListOptions word the card; Label takes action and number.
type InvoiceListOptions struct{ Title, Download, Paid, Due, Label string }

// InvoiceList downloads invoices; cue Tap.
func InvoiceList[V ui.ListValue[Invoice]](invoices V, downloaded *ui.Signal[string], o InvoiceListOptions) ui.Element {
	const bad = "account: InvoiceList needs invoices and state"
	read := kit.List[Invoice](invoices)
	if read == nil || downloaded == nil {
		panic(bad)
	}
	all := listed("InvoiceList", read, func(v Invoice) string { return v.ID }, func(list []Invoice) {
		if len(list) == 0 {
			panic(bad)
		}
		for _, v := range list {
			if v.Number == "" || v.Date == "" || v.Amount == "" || v.URL == "" {
				panic(fmt.Sprintf("account: InvoiceList %q needs a number, date, amount and URL", v.ID))
			}
		}
	})
	def(&o.Title, "Invoices")
	def(&o.Download, "Download")
	def(&o.Paid, "Paid")
	def(&o.Due, "Due")
	def(&o.Label, "%s %s")
	c := ui.Current()
	root := card().Role(ui.RoleList)
	return root.Children(func() {
		counted("receipt", o.Title, all.size)
		ui.Column().BaseStyle(listBase).Style(filled).Children(func() {
			stagger := kit.Stagger()
			all.each(func(id string, item func() Invoice) {
				paid, done := func() bool { return item().Paid }, func() bool { return downloaded.Get() == id }
				stagger(listRow()).Children(func() {
					tile(always("file-text"), always(s.Palette.Accent), 9)
					lines(func() {
						headline(func() string { return item().Number })
						meta(func() string { return item().Date }).Style(filled)
					})
					ui.Column().BaseStyle(s.Gap(2), s.Align(s.End)).Style(kept).Children(func() {
						kit.Numeric(func() string { return item().Amount }).Style(size(0.85), bold, kept)
						kit.Chip(pick(paid, o.Paid, o.Due), pick(paid, s.Palette.Success, s.Palette.Warning))
					})
					label := func() string { return fmt.Sprintf(o.Label, o.Download, item().Number) }
					look := s.Dynamic(func() s.Attr {
						if done() {
							return s.Of(plain, s.TextColor(s.Palette.Success))
						}
						return s.Of(plain, muted, s.Hover(s.TextColor(s.Palette.Accent)))
					})
					b := roundButton(label, look, func() {
						swap(pick(done, "check", "download"), 16, kit.From{Y: -4, Fade: 1})
					}).Role(ui.RoleLink)
					kit.OnClick(b, sound.Tap, func() {
						c.OpenURL(ui.Untrack(item).URL)
						if downloaded.Peek() != id {
							downloaded.Set(id)
							root.SetChanged()
						}
						kit.Log("InvoiceList", "downloaded", "index", all.index(id))
					})
				})
			})
		})
	})
}
