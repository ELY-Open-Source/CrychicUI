package overlay

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Result is one line a SpotlightSearch finds.
type Result struct{ ID, Text string }

// ResultGroup is a titled group of search results.
type ResultGroup struct {
	Title   string
	Results []Result
}

// SpotlightSearchOptions tune a SpotlightSearch.
type SpotlightSearchOptions struct {
	// Empty shows when nothing matches.
	Empty string
	// OnAction runs with the ID of the result chosen.
	OnAction func(id string)
	// OnClose runs as the user closes it without choosing.
	OnClose func()
}

// SpotlightSearch is a large centered search with grouped results.
func SpotlightSearch(label string, groups []ResultGroup, chosen *ui.Signal[string], open *ui.Signal[bool], o SpotlightSearchOptions) {
	name := fmt.Sprintf("overlay: SpotlightSearch %q", label)
	if label == "" || len(groups) == 0 || chosen == nil || open == nil {
		panic(name + " needs groups, a choice and open")
	}
	var all []match
	for _, g := range groups {
		if g.Title == "" {
			panic(name + " groups need titles")
		}
		for _, r := range g.Results {
			all = append(all, match{id: r.ID, text: r.Text, group: g.Title})
		}
	}
	identified(name, idsOf(all, matchID))
	def(&o.Empty, "No results")
	query := cleared(open)
	f := finding(query.Get, open, all)
	choose := func(id string) {
		chosen.Set(id)
		open.Set(false)
		sound.Play(sound.Select)
		kit.Log("SpotlightSearch", "chose", "index", f.place(all, id))
		tell(o.OnAction, id)
	}
	moved(open.Get, "SpotlightSearch")
	dialog(open, o.OnClose, label, 600, func() {
		field := ui.SearchField(query).Label(label).Style(filled, s.FontSize(kit.Rem(1.3))).AutoFocus()
		f.keys(field, open.Peek, choose)
		ignoreHeld(field)
		f.results(label, o.Empty, choose)
	})
}
