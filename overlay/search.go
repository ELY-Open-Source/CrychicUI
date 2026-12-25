package overlay

import (
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// match is one line that a search can find.
type match struct{ id, text, group, glyph string }

func matchID(m match) string { return m.id }

// texts are matches that are their own IDs.
func texts(list []string, glyph string) []match {
	all := make([]match, len(list))
	for i, text := range list {
		all[i] = match{id: text, text: text, glyph: glyph}
	}
	return all
}

func commands(list []MenuItem, icons bool) []match {
	all := make([]match, len(list))
	for i, it := range list {
		all[i] = match{id: it.ID, text: it.Label}
		if icons {
			all[i].glyph = it.Icon
		}
	}
	return all
}

// finder filters matches by a query and keeps a highlight.
type finder struct {
	found *ui.Memo[[]match]
	// now is the highlighted ID; empty without a match.
	now *ui.Memo[string]
	hi  *ui.Signal[string]
	// jump counts the moves that reveal the highlight, else 0.
	jump  *ui.Signal[int]
	jumps int
}

// finding searches all; the highlight resets with query and open.
func finding(query func() string, open *ui.Signal[bool], all []match) *finder {
	f := &finder{hi: ui.NewSignal(""), jump: ui.NewSignal(0)}
	f.found = ui.NewMemoFunc(func() []match {
		q := strings.ToLower(strings.TrimSpace(query()))
		var hits []match
		for _, m := range all {
			if strings.Contains(strings.ToLower(m.text), q) {
				hits = append(hits, m)
			}
		}
		return hits
	}, nil)
	f.now = ui.NewMemo(func() string {
		hits := f.found.Get()
		if len(hits) == 0 {
			return ""
		}
		return hits[max(0, f.place(hits, f.hi.Get()))].id
	})
	type state struct {
		query string
		open  bool
	}
	ui.Watch(func() state { return state{query(), open.Get()} }, func(_, _ state) { f.move("") })
	return f
}

func (f *finder) place(hits []match, id string) int {
	for i, m := range hits {
		if m.id == id {
			return i
		}
	}
	return -1
}

// move highlights id and scrolls to it.
func (f *finder) move(id string) {
	f.jumps++
	f.hi.Set(id)
	f.jump.Set(f.jumps)
}

// point highlights id under the pointer, which sees it already.
func (f *finder) point(id string) {
	f.jump.Set(0)
	f.hi.Set(id)
}

// keys moves the highlight and chooses while live.
func (f *finder) keys(field ui.Element, live func() bool, choose func(id string)) {
	field.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || !live() {
			return false
		}
		hits := f.found.Peek()
		at := f.place(hits, f.now.Peek())
		switch k.Key {
		case ui.KeyDown:
			at = min(at+1, len(hits)-1)
		case ui.KeyUp:
			at = max(at-1, 0)
		case ui.KeyEnter:
			if len(hits) > 0 {
				choose(hits[at].id)
			}
			return true
		default:
			return false
		}
		if len(hits) > 0 {
			f.move(hits[at].id)
		}
		return true
	})
}

// results lists the matches, or empty without any.
func (f *finder) results(label, empty string, choose func(id string)) {
	first := ui.NewMemoFunc(func() map[string]bool {
		heads, last := map[string]bool{}, ""
		for _, m := range f.found.Get() {
			if m.group != last {
				heads[m.id], last = true, m.group
			}
		}
		return heads
	}, nil)
	ui.Show(func() bool { return len(f.found.Get()) == 0 }, func() {
		kit.Muted(empty).BaseStyle(s.Padding(12)).Style(kit.Enter)
	}, func() {
		list := ui.Column().BaseStyle(s.MaxHeight(360), s.Gap(2)).Style(filled, s.Overflow(s.Scroll))
		list.Role(ui.RoleList).Label(label).Children(func() {
			ui.For(f.found, matchID, func(m match) {
				ui.Column().BaseStyle(s.Gap(2), s.NoShrink(true)).Style(filled).Children(func() {
					if m.group != "" {
						kit.Muted(m.group).BaseStyle(s.Padding(8, 8, 4, 8)).Style(bold, s.FontSize(kit.Rem(0.75))).
							Hidden(func() bool { return !first.Get()[m.id] })
					}
					f.row(m, choose)
				})
			})
		})
	})
}

func (f *finder) row(m match, choose func(id string)) {
	row := kit.Press(ui.ButtonBase().BaseStyle(line, s.NoShrink(true), s.Gap(8), s.Padding(8, 12)).Label(m.text)).
		Role(ui.RoleListItem).Checked(func() bool { return f.now.Get() == m.id }).
		Style(filled, s.Radius(kit.Radius(1)), s.Background(s.Palette.Accent.Alpha(0)),
			s.When(func() bool { return f.now.Get() == m.id }, tinted))
	row.OnPointerMove(func(_, _ float32) { f.point(m.id) }).OnClick(func() { choose(m.id) }).Children(func() {
		if m.glyph != "" {
			glyph(m.glyph)
		}
		ui.Text(m.text).Style(growing, single)
	})
	ui.Watch(func() int {
		if f.now.Get() != m.id {
			return 0
		}
		return f.jump.Get()
	}, func(jump, _ int) {
		if jump > 0 {
			row.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
		}
	})
}

// cleared empties query as open turns off.
func cleared(open *ui.Signal[bool]) *ui.Signal[string] {
	query := ui.NewSignal("")
	ui.Watch(open.Get, func(on, _ bool) {
		if !on {
			query.Set("")
		}
	})
	return query
}

// suggest pops results under a focused caller field.
func (f *finder) suggest(field ui.Element, label, empty string, open *ui.Signal[bool], changed func(), choose func(id string)) {
	shut := closer(open, changed)
	f.keys(field, open.Peek, choose)
	field.OnKey(func(k ui.KeyEvent) bool {
		if k.Key != ui.KeyEscape || k.Mods != 0 || !open.Peek() {
			return false
		}
		shut()
		return true
	})
	ui.Show(open, func() {
		ui.AttachTo(field, below(4), func(panel ui.Element) {
			panel.BaseStyle(s.Width(256), s.Padding(4)).Style(popped, s.Radius(kit.Radius(1))).KeepFocus().OnPressOutside(shut)
			kit.Arrive(panel, kit.From{Y: -4, Fade: 1}, 0)
			f.results(label, empty, choose)
		})
	})
}
