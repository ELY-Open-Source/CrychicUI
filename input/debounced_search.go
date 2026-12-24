package input

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DebouncedSearchOptions tune a DebouncedSearch.
type DebouncedSearchOptions struct {
	// Placeholder and Searching are copy; Delay defaults to 300 ms.
	Placeholder, Searching string
	Delay                  time.Duration
}

// DebouncedSearch reports a query after a pause.
func DebouncedSearch(label string, query, reported *ui.Signal[string], o DebouncedSearchOptions) ui.Element {
	if query == nil || reported == nil {
		panic("input: DebouncedSearch needs query and reported values")
	}
	def(&o.Placeholder, "Search")
	def(&o.Searching, "Searching")
	if o.Delay == 0 {
		o.Delay = 300 * time.Millisecond
	}
	if o.Delay < 0 {
		panic("input: DebouncedSearch delay must be positive")
	}
	c := ui.Current()
	pending := ui.NewSignal(false)
	cancel := func() {}
	ui.OnCleanup(func() { cancel() })
	root := stack(4)
	return root.Children(func() {
		name := caption(label)
		in := themed(query, o.Placeholder)
		in.LabelledBy(name)
		forward(root, in.Element)
		in.OnChange(func() {
			pending.Set(true)
			cancel()
			cancel = c.After(o.Delay, func() {
				pending.Set(false)
				if reported.Peek() == query.Peek() {
					return
				}
				reported.Set(query.Peek())
				root.SetChanged()
				kit.Log("DebouncedSearch", "reported", "count", len([]rune(reported.Peek())))
			})
		})
		ui.Show(pending, func() { kit.Muted(o.Searching).Style(s.FontSize(kit.Rem(0.85))) })
	})
}
