package navigation

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/ui"
)

// SegmentNav is a segmented header pushing r's pages.
func SegmentNav(label string, r *ui.Router, pages []Page) ui.Element {
	at := func() int { return routed("SegmentNav", label, r, pages) }
	names := make([]string, len(pages))
	for i, p := range pages {
		names[i] = p.Name
	}
	shown := ui.NewSignal(names[ui.Untrack(at)])
	ui.Watch(at, func(i, _ int) { shown.Set(names[i]) })
	return choice.Segments(label, names, shown).OnChange(func() {
		i := slices.Index(names, shown.Peek())
		r.Push(pages[i].Path)
		kit.Log("SegmentNav", "pushed", "index", i)
	})
}
