package input

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SearchHistoryOptions tune a SearchHistory.
type SearchHistoryOptions struct {
	// Placeholder and Empty are caller copy.
	Placeholder, Empty string
}

// SearchHistory keeps recent searches below its input.
func SearchHistory(query *ui.Signal[string], history *ui.Signal[[]string], o SearchHistoryOptions) ui.Element {
	if query == nil || history == nil {
		panic("input: SearchHistory needs query and history")
	}
	def(&o.Placeholder, "Search")
	def(&o.Empty, "No recent searches")
	root := stack(8)
	row := func(i int) {
		text := func() string { return item(history, i) }
		line := ui.Box().BaseStyle(across, s.Gap(8)).Style(filled)
		kit.Arrive(line, kit.From{Fade: 1}, 0).Children(func() {
			use := ui.ButtonBase().Label(func() string { return "Use " + text() }).
				BaseStyle(across, s.Padding(4, 8)).Style(flexible, s.TextColor(s.Palette.Text))
			kit.OnClick(use, sound.Select, func() {
				if query.Peek() != text() {
					query.Set(text())
					root.SetChanged()
				}
				kit.Log("SearchHistory", "selected", "index", i)
			}).Children(func() { ui.Text(text) })
			remove := ui.ButtonBase().Label(func() string { return "Remove " + text() }).
				BaseStyle(buttonBase, s.Padding(4)).Style(s.TextColor(s.Palette.TextMuted))
			kit.OnClick(remove, sound.Delete, func() {
				drop(history, i)
				root.SetChanged()
				kit.Log("SearchHistory", "removed", "count", len(history.Peek()))
			}).Children(func() { glyph(icon.Must("x")) })
		})
	}
	return root.Children(func() {
		in := themed(query, o.Placeholder)
		in.Label(o.Placeholder)
		in.OnTextKey(func(k ui.TextKey) bool {
			q := k.Text()
			if k.Key != ui.KeyEnter || q == "" {
				return false
			}
			others := slices.DeleteFunc(slices.Clone(history.Peek()), func(s string) bool { return s == q })
			if next := append([]string{q}, others...); !slices.Equal(next, history.Peek()) {
				history.Set(next)
				root.SetChanged()
			}
			sound.Play(sound.Pop)
			kit.Log("SearchHistory", "saved", "count", len(history.Peek()))
			return true
		})
		forward(root, in.Element)
		ui.Show(has(history), func() {
			ui.Column().BaseStyle(s.Gap(4)).Style(filled).Children(func() { each(history, row) })
		}, func() { kit.Muted(o.Empty).Style(s.FontSize(kit.Rem(0.85))) })
	})
}
