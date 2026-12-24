package content

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DocPage is a searchable page in a section.
type DocPage struct{ ID, Section, Title, Text string }

// DocSearchOptions word the search.
type DocSearchOptions struct{ Placeholder, Empty string }

var (
	searchBase = s.Of(across, s.Gap(8), s.Padding(8, 12))
	searchLook = s.Of(filled, pill, edged, snappy, s.Background(s.Palette.Background), s.FocusWithin(s.BorderColor(s.Palette.Accent)))
	hitBase    = s.Of(across, s.Gap(10), s.Padding(8))
)

// DocSearch filters pages by query, grouped by section; cue Select.
func DocSearch[V ui.ListValue[DocPage]](query *ui.Signal[string], pages V, picked *ui.Signal[string], o DocSearchOptions) ui.Element {
	def(&o.Placeholder, "Search docs")
	def(&o.Empty, "No pages match")
	read := kit.List[DocPage](pages)
	if read == nil {
		panic("content: DocSearch requires non-nil pages")
	}
	if query == nil || picked == nil {
		panic("content: DocSearch needs a query and a picked page")
	}
	id := func(p DocPage) string { return p.ID }
	all := listed(read, id, func(list []DocPage) {
		for _, p := range list {
			if blank(p.Section) {
				panic(fmt.Sprintf("content: DocSearch page %q needs a section", p.Title))
			}
		}
		distinct("DocSearch", list, func(p DocPage) string { return p.Title }, id)
	})
	wanted := ui.NewMemo(func() string { return strings.TrimSpace(query.Get()) })
	hits := ui.NewMemoFunc(func() []DocPage { return matching(all.all.Get(), wanted.Get()) }, nil)
	root := card(s.Gap(12), s.Padding(16)).Role(ui.RoleGroup)
	pick := func(id string) {
		if picked.Peek() == id {
			return
		}
		picked.Set(id)
		root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("DocSearch", "picked")
	}
	return root.Children(func() {
		ui.Box().BaseStyle(searchBase).Style(searchLook).Children(func() {
			glyph("search", 16).Style(muted)
			ui.TextInputBase(query).Placeholder(o.Placeholder).Label(o.Placeholder).Style(rem(0.86), flexible).OnChange(func() {
				root.SetChanged()
				kit.Log("DocSearch", "query", "runes", utf8.RuneCountInString(query.Peek()))
			})
		})
		ui.Show(func() bool { return len(hits.Get()) == 0 }, func() {
			ui.Column().BaseStyle(s.Gap(8), s.Padding(24, 0), s.Align(s.Center)).Style(filled).Children(func() {
				kit.Arrive(glyph("search-x", 24).Style(muted), kit.From{Scale: 0.7, Fade: 1}, 0)
				mute(o.Empty, 0.84, filled, middle)
			})
		}, func() {
			ui.Column().BaseStyle(s.Gap(12)).Style(filled).Role(ui.RoleList).Children(func() {
				ui.For(func() []string { return sectionsOf(hits.Get()) }, same, func(section string) {
					within := func() []string {
						return column(slices.DeleteFunc(slices.Clone(hits.Get()), func(p DocPage) bool { return p.Section != section }), id)
					}
					ui.Column().BaseStyle(s.Gap(2)).Style(filled).Children(func() {
						mute(section, 0.7, bold, fullLine).BaseStyle(s.Padding(0, 8))
						ui.For(within, same, func(id string) {
							hitRow(all.at(id), wanted.Get, func() bool { return picked.Get() == id }, func() { pick(id) })
						})
					})
				})
			})
		})
	})
}

// matching keeps the pages whose title or text holds q.
func matching(pages []DocPage, q string) []DocPage {
	var hits []DocPage
	for _, p := range pages {
		title, _ := kit.IndexFold(p.Title, q)
		text, _ := kit.IndexFold(p.Text, q)
		if q == "" || title >= 0 || text >= 0 {
			hits = append(hits, p)
		}
	}
	return hits
}

// sectionsOf lists sections in the order they first come.
func sectionsOf(pages []DocPage) []string {
	var names []string
	for _, p := range pages {
		if !slices.Contains(names, p.Section) {
			names = append(names, p.Section)
		}
	}
	return names
}

// hitRow is a page's button, its match marked.
func hitRow(page func() DocPage, wanted func() string, on func() bool, pick func()) {
	title, text := func() string { return page().Title }, func() string { return page().Text }
	b := kit.Press(ui.ButtonBase().BaseStyle(hitBase).Style(filled, rounded(1), either(on, pickedLook, hoverLook)).Label(title).Checked(on).Group())
	b.OnClick(pick).Children(func() {
		glyph("file-text", 16).Style(muted, s.When(on, accented))
		ui.Column().BaseStyle(s.Gap(1)).Style(flexible).Children(func() {
			markedLine(title, wanted).Style(rem(0.84), bold)
			ui.Show(func() bool { return text() != "" }, func() { markedLine(text, wanted).Style(rem(0.74), muted) })
		})
		glyph("corner-down-left", 14).Style(muted, s.Opacity(0), s.GroupHover(s.Opacity(1)), s.When(on, s.Opacity(1)))
	})
}

func markedLine(text, wanted func() string) ui.Element {
	return ui.Spans(func() []ui.Span {
		lo, hi := kit.IndexFold(text(), wanted())
		return kit.Marked(text(), lo, hi)
	}).Style(fullLine)
}
