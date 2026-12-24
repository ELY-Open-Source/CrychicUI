package finance

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/input"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Payee is one saved payee; Detail is an account hint.
type Payee struct{ ID, Name, Detail string }

// PayeesOptions word the card.
type PayeesOptions struct{ Title, Placeholder, Empty string }

// Payees filters payees and picks an ID; cue Select.
func Payees[V ui.ListValue[Payee]](payees V, query, selected *ui.Signal[string], o PayeesOptions) ui.Element {
	const short = "finance: Payees needs payees, a query and a selection"
	if query == nil || selected == nil {
		panic(short)
	}
	def(&o.Title, "Payees")
	name := func(p Payee) string { return p.Name }
	list := listed(payees, func(p Payee) string { return p.ID }, fmt.Sprintf("finance: Payees %q", o.Title), func(all []Payee) {
		if len(all) == 0 {
			panic(short)
		}
		for i, p := range all {
			if p.ID == "" || p.Name == "" || twins(all, i, name) {
				panic(fmt.Sprintf("finance: Payees name %q must be unique and not empty", p.Name))
			}
		}
	})
	ui.Effect(func() {
		if at := selected.Get(); at != "" && !list.has(at) {
			panic(short)
		}
	})
	def(&o.Placeholder, "Search payees")
	def(&o.Empty, "No payees match")
	hits := ui.NewMemoFunc(func() []string {
		q := strings.TrimSpace(query.Get())
		var ids []string
		for _, p := range list.all.Get() {
			if lo, _ := kit.IndexFold(p.Name, q); q == "" || lo >= 0 {
				ids = append(ids, p.ID)
			}
		}
		return ids
	}, slices.Equal)
	root := card(8)
	return root.Children(func() {
		kit.CardHead("users", o.Title, func() {
			kit.Chip(func() string { return strconv.Itoa(list.count()) }, s.Palette.TextMuted)
		})
		ui.Row().BaseStyle(across, s.Padding(8, 8, 0, 8)).Style(filled).Children(func() {
			input.SearchInput(query, input.SearchInputOptions{Placeholder: o.Placeholder}).Style(s.Grow(1)).OnChange(func() {
				root.SetChanged()
				kit.Log("Payees", "query", "runes", utf8.RuneCountInString(query.Peek()))
			})
		})
		ui.Column().BaseStyle(s.Padding(6)).Style(filled).FocusGroup(ui.Vertical).Role(ui.RoleList).Label(o.Title).Children(func() {
			arrive := kit.Stagger()
			ui.For(hits, func(id string) string { return id }, func(id string) {
				payee, _ := list.follow(id)
				on := func() bool { return selected.Get() == id }
				b := kit.Press(ui.ButtonBase().BaseStyle(across, s.Gap(12), s.Padding(6, 8)).
					Style(filled, corners(), lit, s.Checked(s.Background(s.Palette.Accent.Alpha(0.12))))).
					Label(func() string { return payee().Name }).Checked(on).OnClick(func() {
					if selected.Peek() == id {
						return
					}
					selected.Set(id)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Payees", "selected", "index", list.index(id))
				})
				arrive(b).Children(func() { payeeRow(payee, query.Get, on) })
			})
			ui.Show(func() bool { return len(hits.Get()) == 0 }, func() {
				ui.Column().BaseStyle(s.Align(s.Center), s.Gap(6), s.Padding(16)).Style(filled, kit.Enter).Children(func() {
					glyph("search-x", 20).Style(muted)
					ui.Text(o.Empty).Style(muted, rem(0.85))
				})
			})
		})
	})
}

// payeeRow is a payee's face, marked name and check.
func payeeRow(payee func() Payee, query func() string, on func() bool) {
	display.Avatar(func() string { return payee().Name }, nil)
	stack(2, func() {
		ui.Spans(func() []ui.Span {
			lo, hi := kit.IndexFold(payee().Name, strings.TrimSpace(query()))
			return kit.Marked(payee().Name, lo, hi)
		}).Style(bold, rem(0.9), filled, s.MinWidth(0), s.SingleLine(true))
		optional(func() string { return payee().Detail }, 0.75)
	})
	glyph("circle-check", 18).Style(s.TextColor(s.Palette.Accent), eased,
		s.Opacity(func() float32 { return unit(on()) }))
}
