package content

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DocSection is a titled group of pages.
type DocSection struct {
	ID, Title, Icon string
	Pages           []Page
}

// docNode is a tree row: section or page.
type docNode struct {
	id   string
	page bool
}

var (
	sectionBase = s.Of(across, s.Gap(8), s.Padding(6, 8))
	pageRow     = s.Of(s.Padding(0, 0, 0, 8), s.Margin(0, 0, 0, 16))
	pageRowLook = s.Of(s.BorderWidth(0, 0, 0, 1), s.BorderColor(s.Palette.Border))
	pageBase    = s.Of(across, s.Padding(5, 8))
	pageText    = s.Of(restLine, snappy, muted)
)

// docTree is a DocSidebar's sections and what is current.
type docTree struct {
	root     ui.Element
	sections rows[DocSection]
	current  *ui.Signal[string]
}

// DocSidebar is a doc tree; folds report too; cue Select.
func DocSidebar[V ui.ListValue[DocSection]](sections V, current *ui.Signal[string]) ui.Element {
	const bad = "content: DocSidebar needs sections and a current page among them"
	read := kit.List[DocSection](sections)
	if read == nil || current == nil {
		panic(bad)
	}
	id := func(d DocSection) string { return d.ID }
	t := docTree{current: current}
	t.sections = listed(read, id, func(list []DocSection) {
		var pages []Page
		for _, d := range list {
			if d.Icon == "" || len(d.Pages) == 0 {
				panic(fmt.Sprintf("content: DocSidebar section %q needs an icon and pages", d.Title))
			}
			pages = append(pages, d.Pages...)
		}
		distinct("DocSidebar", list, func(d DocSection) string { return d.Title }, id)
		distinct("DocSidebar", pages, pageTitle, pageID)
	})
	if len(t.sections.all.Peek()) == 0 {
		panic(bad)
	}
	ui.Effect(func() {
		// A list may empty later, never lose the current page.
		if at := current.Get(); len(t.sections.all.Get()) > 0 && !slices.ContainsFunc(t.sections.all.Get(), func(d DocSection) bool { return holds(d, at) }) {
			panic(bad)
		}
	})
	var first []docNode
	for _, d := range t.sections.all.Peek() {
		if holds(d, current.Peek()) {
			first = append(first, docNode{id: d.ID})
		}
	}
	open := ui.NewSet(first...)
	t.root = kit.Arrive(ui.Column().Style(filled), sliding, 0)
	// Only the user folds, by pointer or keys.
	known := len(first)
	ui.Watch(open.Len, func(n, _ int) {
		if n == known {
			return
		}
		opened := n > known
		known = n
		t.root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("DocSidebar", "section", "open", opened)
	})
	return t.root.Children(func() {
		ui.TreeBase(func() []docNode { return t.nodes("") }, func(n docNode) docNode { return n }, func(n docNode) []docNode {
			if n.page {
				return nil
			}
			return t.nodes(n.id)
		}, func(n docNode, r ui.TreeRow) {
			if n.page {
				t.page(n.id, r)
			} else {
				t.section(n.id, r)
			}
		}).Expanded(open).RowLabel(t.title).MoveAnimation(ui.Snappy).Style(filled)
	})
}

func holds(d DocSection, page string) bool {
	return slices.ContainsFunc(d.Pages, func(p Page) bool { return p.ID == page })
}

// nodes lists the sections, or one section's pages.
func (t docTree) nodes(section string) []docNode {
	var out []docNode
	for _, d := range t.sections.all.Get() {
		if section == "" {
			out = append(out, docNode{id: d.ID})
		} else if d.ID == section {
			for _, p := range d.Pages {
				out = append(out, docNode{id: p.ID, page: true})
			}
		}
	}
	return out
}

// find is a page and its place: first, last.
func (t docTree) find(id string) (p Page, first, last bool) {
	for _, d := range t.sections.all.Get() {
		for i, p := range d.Pages {
			if p.ID == id {
				return p, i == 0, i == len(d.Pages)-1
			}
		}
	}
	return Page{}, false, false
}

func (t docTree) title(n docNode) string {
	if n.page {
		p, _, _ := t.find(n.id)
		return p.Title
	}
	return t.sections.at(n.id)().Title
}

// section is a fold's header.
func (t docTree) section(id string, r ui.TreeRow) {
	now, gap := t.sections.at(id), kit.Space(1)
	title := func() string { return now().Title }
	lead := func() float32 { return gap() * unit(t.sections.index(id) > 0) }
	ui.Column().Style(filled, s.PaddingTop(lead)).Children(func() {
		b := kit.Press(ui.ButtonBase().BaseStyle(sectionBase).Style(filled, rounded(1), hoverLook).Label(title).Expanded(r.Expanded))
		b.OnClick(r.Toggle).Children(func() {
			glyphOf(func() string { return now().Icon }, 16).Style(muted)
			say(title, 0.84, bold, restLine)
			glyph("chevron-right", 14).Style(muted, snappy, s.When(r.Expanded, s.Rotate(90)))
		})
	})
}

// page is a row beside its section's rule.
func (t docTree) page(id string, r ui.TreeRow) {
	var last Page
	title := func() string {
		if p, _, _ := t.find(id); p.ID != "" {
			last = p
		}
		return last.Title
	}
	on := func() bool { return t.current.Get() == id }
	place := func() int {
		for _, d := range t.sections.all.Get() {
			if holds(d, id) {
				return slices.Index(column(d.Pages, pageID), id)
			}
		}
		return -1
	}
	gap := kit.Space(0.5)
	lead := func() float32 { _, first, _ := t.find(id); return gap() * unit(first) }
	tail := func() float32 { _, _, end := t.find(id); return gap() * unit(end) }
	// Assistive technology reads the row, not the button in it.
	r.Element().Checked(on)
	ui.Column().BaseStyle(pageRow).Style(pageRowLook, s.PaddingTop(lead), s.PaddingBottom(tail)).Children(func() {
		b := ui.ButtonBase().BaseStyle(pageBase).Style(filled, rounded(1), snappy, either(on, pickedLook, hoverLook)).Label(title).Checked(on)
		b.OnClick(func() {
			if t.current.Peek() == id {
				return
			}
			t.current.Set(id)
			t.root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("DocSidebar", "page", "index", ui.Untrack(place))
		}).Children(func() { say(title, 0.8, pageText, s.When(on, accented, bold)) })
	})
}
