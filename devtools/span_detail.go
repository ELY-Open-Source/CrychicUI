package devtools

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Attr is one span attribute.
type Attr struct {
	Key, Value string
}

// SpanDetailOptions word the card.
type SpanDetailOptions struct{ Ok, Failed, Attributes, Empty string }

// SpanDetail shows a span's timing and attributes.
func SpanDetail[V ui.ListValue[Attr]](span func() Span, attrs V, o SpanDetailOptions) ui.Element {
	read, list, key := orZero(span), listed[Attr](attrs), func(a Attr) string { return a.Key }
	now := checked(func() Span {
		v := read()
		if v.Name == "" || v.Service == "" || v.Duration < 0 {
			panic(fmt.Sprintf("devtools: SpanDetail %q needs a name, service and duration", v.ID))
		}
		return v
	})
	all := checked(func() []Attr {
		unique("SpanDetail", column(list(), key))
		return list()
	})
	def(&o.Ok, "OK")
	def(&o.Failed, "Error")
	def(&o.Attributes, "Attributes")
	def(&o.Empty, "No attributes")
	return card(ui.RoleGroup).Children(func() {
		spanHead(now.Get, o)
		ui.Column().BaseStyle(wordBase, s.Padding(8, 16, 16, 16)).Style(filled).Children(func() {
			kit.Muted(o.Attributes).BaseStyle(s.Padding(0, 0, 4, 0)).Style(rem(0.72), bold)
			ui.Show(func() bool { return len(all.Get()) == 0 }, func() { empty("tags", o.Empty) })
			arrive := kit.Stagger()
			rows(all.Get, key, func(k string, a func() Attr) {
				arrive(hoverRow(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(12), s.Padding(5, 6))).Children(func() {
					kit.Muted(k).BaseStyle(s.Width(144)).Style(mono, rem(0.72), kept)
					ui.Text(func() string { return a().Value }).Style(mono, rem(0.75), flexible)
				})
			})
		})
	})
}

// spanHead is a span's name, outcome, service and time.
func spanHead(now func() Span, o SpanDetailOptions) {
	ui.Column().BaseStyle(s.Gap(8), s.Padding(16)).Style(underRule).Children(func() {
		ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			ui.Text(func() string { return now().Name }).Style(mono, rem(0.95), bold, flexible)
			kit.Chip(func() string {
				if now().Error {
					return o.Failed
				}
				return o.Ok
			}, func() s.Color {
				if now().Error {
					return s.Palette.Danger
				}
				return s.Palette.Success
			})
		})
		ui.Box().BaseStyle(across, s.Gap(12)).Style(filled).Children(func() {
			ui.Box().BaseStyle(across, s.Gap(4)).Style(muted).Children(func() {
				glyph("server", 14)
				ui.Text(func() string { return now().Service }).Style(rem(0.78), kept)
			})
			ui.Box().BaseStyle(across, s.Gap(4)).Style(muted).Children(func() {
				glyph("timer", 14)
				kit.Numeric(func() string { return took(now().Duration) }).Style(rem(0.78), kept)
			})
		})
	})
}
