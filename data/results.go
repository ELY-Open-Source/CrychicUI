package data

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Result is a search result's title and snippet.
type Result struct{ ID, Title, Snippet string }

// ResultsOptions tune Results.
type ResultsOptions struct {
	// Empty shows when there are no results.
	Empty string
}

// Results lists results with query words marked.
func Results[Q ui.StringValue, V ui.ListValue[Result]](label string, query Q, results V, chosen *ui.Signal[string], o ResultsOptions) ui.Element {
	name := who("Results", label)
	bad := name + " needs a choice or -1"
	q := str(query)
	if label == "" || chosen == nil || q == nil {
		panic(bad)
	}
	f := owned(name, bad, results, func(r Result) string { return r.ID }, func(all []Result) {
		for _, r := range all {
			if r.Title == "" {
				panic(name + " results need titles")
			}
		}
	})
	one(bad, f, chosen)
	def(&o.Empty, "No results")
	// A new query brings its results in anew.
	type found struct {
		query string
		Result
	}
	hits := func() []found {
		var out []found
		for _, r := range f.all() {
			out = append(out, found{q(), r})
		}
		return out
	}
	root := ui.Column().BaseStyle(s.Gap(4)).Style(filled).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		ui.Show(func() bool { return len(f.all()) == 0 }, func() {
			kit.Muted(o.Empty).Style(s.Padding(kit.Space(3)), kit.Enter)
		})
		ui.For(hits, func(h found) [2]string { return [2]string{h.query, h.ID} }, func(h found) {
			on := func() bool { return chosen.Get() == h.ID }
			b := kit.OnClick(ui.ButtonBase().BaseStyle(stackBase, s.Padding(8, 12)).Label(h.Title), sound.Tap, func() {
				if chosen.Peek() != h.ID {
					chosen.Set(h.ID)
					root.SetChanged()
				}
				kit.Log("Results", "chose", "index", f.index(h.ID))
			}).Style(filled, s.Align(s.Start), s.TextAlign(s.Start), tinting, rounded(1), s.When(on, selected))
			kit.Arrive(b, kit.From{Y: 8, Fade: 1}, f.after(h.ID, 40*time.Millisecond)).Children(func() {
				highlighted(h.Title, h.query).Style(bold, s.TextColor(s.Palette.Accent))
				if h.Snippet != "" {
					highlighted(h.Snippet, h.query).Style(muted, rem(0.9))
				}
			})
		})
	})
}
