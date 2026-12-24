package shop

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReturnsOptions word the reason heading.
type ReturnsOptions struct{ Reason string }

var returnBase = s.Of(row, s.Gap(12), s.Padding(8))

// Returns picks an item and a reason chip; cue Select.
func Returns[P ui.ListValue[Product], R ui.ListValue[string]](items P, currency string, reasons R, selected, reason *ui.Signal[string], o ReturnsOptions) ui.Element {
	const text = "shop: Returns needs items, a currency, reasons, an item or -1 and a reason"
	read, words := kit.List[Product](items), kit.List[string](reasons)
	if read == nil || currency == "" || words == nil || selected == nil || reason == nil {
		panic(text)
	}
	def(&o.Reason, "Reason for return")
	list := listed(read, productID, "shop: Returns", func(all []Product) {
		if len(all) == 0 || selected.Get() != "" && !subset([]string{selected.Get()}, column(all, productID)) {
			panic(text)
		}
		for i, p := range all {
			validProduct("Returns", p)
			if repeats(all, i, func(p Product) string { return p.Name }) {
				panic(fmt.Sprintf("shop: Returns item %q must be unique", p.Name))
			}
		}
	})
	same := func(r string) string { return r }
	why := listed(words, same, "shop: Returns", func(all []string) {
		if len(all) == 0 {
			panic(text)
		}
		for i, r := range all {
			if r == "" || slices.Index(all, r) != i {
				panic(fmt.Sprintf("shop: Returns reason %q must be unique text", r))
			}
		}
		if now := reason.Get(); now != "" && !slices.Contains(all, now) {
			panic(fmt.Sprintf("shop: Returns reason %q is not offered", now))
		}
	})
	root := ui.Column().BaseStyle(s.Gap(12)).Style(filled).Role(ui.RoleGroup)
	choose := func(v *ui.Signal[string], id, event string, at func(string) int) func() {
		return func() {
			if v.Peek() == id {
				return
			}
			v.Set(id)
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("Returns", event, "index", at(id))
		}
	}
	return root.Children(func() {
		ui.Column().BaseStyle(s.Gap(8)).Style(filled).FocusGroup(ui.Vertical).Children(func() {
			stagger := kit.Stagger()
			list.each(func(id string, p func() Product) {
				on := func() bool { return selected.Get() == id }
				name := func() string { return p().Name }
				b := kit.Press(ui.ButtonBase().BaseStyle(returnBase).Label(name).Checked(on).Style(filled, round(), option, picked))
				stagger(b.OnClick(choose(selected, id, "selected", list.at))).Children(func() {
					radio(on)
					thumb(func() *ui.Bitmap { return p().Image }, 11)
					ui.Column().BaseStyle(s.Gap(2)).Style(rest).Children(func() {
						ui.Text(name).Style(bold, size(0.85), line)
						money(func() float64 { return p().Price }, currency).Style(size(0.75), muted)
					})
				})
			})
		})
		ui.Text(o.Reason).Style(bold, size(0.85), kept)
		ui.Row().BaseStyle(row, s.Gap(6)).Style(filled, s.Wrap(true)).Children(func() {
			why.each(func(r string, _ func() string) {
				on := func() bool { return reason.Get() == r }
				b := kit.Press(ui.ButtonBase().BaseStyle(middle).Label(r).Checked(on).Style(pill, chip))
				b.OnClick(choose(reason, r, "reason", why.at)).Children(func() {
					ui.Row().BaseStyle(row, s.Gap(4), s.Padding(4, 10)).Children(func() {
						ui.Show(on, func() { kit.Arrive(glyph("check", 12), kit.From{Scale: 0.4, Fade: 1}, 0) })
						ui.Text(r).BaseStyle(s.MaxWidth(240)).Style(size(0.8), kept)
					})
				})
			})
		})
	})
}
