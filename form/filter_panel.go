package form

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Facet is titled options with their result counts.
type Facet struct {
	ID, Title string
	Options   []string
	Counts    []int
}

// Filter is one chosen option; Facet is an ID.
type Filter struct{ Facet, Option string }

// FilterPanelOptions tune a FilterPanel.
type FilterPanelOptions struct {
	// Clear is the clear button's copy.
	Clear string
}

// FilterPanel checks facet options with counts and clears them.
func FilterPanel[V ui.ListValue[Facet]](facets V, selected *ui.Signal[[]Filter], o FilterPanelOptions) ui.Element {
	const bad = "form: FilterPanel needs facets and a selection"
	read := kit.List[Facet](facets)
	if read == nil || selected == nil {
		panic(bad)
	}
	id := func(f Facet) string { return f.ID }
	all := ui.NewMemoFunc(func() []Facet {
		now := read()
		if len(now) == 0 {
			panic(bad)
		}
		for _, f := range now {
			if f.Title == "" || len(f.Options) == 0 || len(f.Counts) != len(f.Options) {
				panic(fmt.Sprintf("form: FilterPanel facet %q needs options with counts", f.Title))
			}
			kit.Unique(f.Options, same, fmt.Sprintf("form: FilterPanel facet %q", f.Title))
		}
		kit.Unique(now, id, "form: FilterPanel")
		return now
	}, nil)
	def(&o.Clear, "Clear filters")
	root := stack(formBase)
	change := func(next []Filter) {
		selected.Set(next)
		root.SetChanged()
		kit.Log("FilterPanel", "filters", "count", len(next))
	}
	return root.Children(func() {
		ids := func() []string {
			var out []string
			for _, f := range all.Get() {
				out = append(out, f.ID)
			}
			return out
		}
		ui.For(ids, same, func(key string) {
			var last Facet
			facet := ui.NewMemoFunc(func() Facet {
				if i := slices.IndexFunc(all.Get(), func(f Facet) bool { return f.ID == key }); i >= 0 {
					last = all.Get()[i]
				}
				return last
			}, nil)
			kit.Arrive(stack(s.Gap(8)), kit.From{Fade: 1}, 0).Children(func() {
				ui.Text(func() string { return facet.Get().Title }).Style(s.FontWeight(600))
				ui.For(func() []string { return facet.Get().Options }, same, func(opt string) {
					option(Filter{key, opt}, facet.Get, selected, change)
				})
			})
		})
		ui.Show(func() bool { return len(selected.Get()) > 0 }, func() {
			clear := button.Ghost(o.Clear, func() {
				selected.Set(nil)
				root.SetChanged()
				kit.Log("FilterPanel", "cleared")
			}).Style(s.Exit(s.Opacity(0)))
			kit.Arrive(clear, kit.From{Fade: 1}, 0)
		})
	})
}

func same(v string) string { return v }

// option is a facet's check with its count.
func option(pick Filter, facet func() Facet, selected *ui.Signal[[]Filter], change func([]Filter)) {
	chosen := func() bool { return slices.Contains(selected.Get(), pick) }
	on, count := ui.NewSignal(ui.Untrack(chosen)), 0
	ui.Watch(chosen, func(v, _ bool) { on.Set(v) })
	ui.Box().BaseStyle(across).Style(filled).Children(func() {
		choice.Check(pick.Option, on).Style(s.Grow(1)).OnChange(func() {
			next := slices.DeleteFunc(slices.Clone(selected.Peek()), func(f Filter) bool { return f == pick })
			if on.Peek() {
				next = append(next, pick)
			}
			change(next)
			// The caller may have refused it.
			on.Set(ui.Untrack(chosen))
		})
		kit.Muted(func() string {
			f := facet()
			if i := slices.Index(f.Options, pick.Option); i >= 0 {
				count = f.Counts[i]
			}
			return fmt.Sprint(count)
		})
	})
}
