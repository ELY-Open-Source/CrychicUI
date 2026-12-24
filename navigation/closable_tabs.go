package navigation

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tab is an open tab's ID and name.
type Tab struct{ ID, Name string }

func tabID(t Tab) string { return t.ID }

// ClosableTabsOptions tune ClosableTabs.
type ClosableTabsOptions struct {
	// Add names the add button; Close and Untitled format names.
	Add, Close, Untitled string
}

var (
	closeTab  = s.Of(line, s.Gap(4), s.Padding(4, 4, 4, 12))
	closeBase = s.Of(center, s.Size(24, 24))
	closeLook = s.Of(s.Background(s.Palette.Surface.Alpha(0)), s.BorderWidth(1), s.BorderColor(s.Palette.Border.Alpha(0)), s.Hover(lit),
		s.Checked(s.Background(s.Palette.Surface), s.BorderColor(s.Palette.Border)),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Opacity: true, Pose: true, Position: true}),
		s.Enter(s.Scale(0.8)), s.Exit(s.Scale(0.8), s.Opacity(0)))
)

// ClosableTabs are tabs that close and add; none: no ID.
func ClosableTabs(label string, open *ui.Signal[[]Tab], active *ui.Signal[string], o ClosableTabsOptions) ui.Element {
	const bad = "navigation: ClosableTabs needs a label, tabs and an active index, -1 when empty"
	if label == "" || open == nil || active == nil {
		panic(bad)
	}
	def(&o.Add, "New tab")
	def(&o.Close, "Close %s")
	def(&o.Untitled, "Untitled %d")
	place := func(list []Tab, id string) int { return slices.IndexFunc(list, func(t Tab) bool { return t.ID == id }) }
	needs(func() bool {
		list, id := open.Get(), active.Get()
		kit.Unique(list, tabID, who("ClosableTabs", label))
		return len(list) == 0 && id == "" || place(list, id) >= 0
	}, bad)
	root, r := ui.Row().BaseStyle(across, s.Gap(4)), kit.Radius(1)
	at := ui.NewSignal(place(open.Peek(), active.Peek()))
	ui.Watch(func() int { return place(open.Get(), active.Get()) }, func(i, _ int) { at.Set(i) })
	put := func(list []Tab, id string) {
		open.Set(list)
		active.Set(id)
		at.Set(place(list, id))
		root.SetChanged()
	}
	shut := func(id string) {
		list, now := open.Peek(), active.Peek()
		i := place(list, id)
		if i < 0 {
			return
		}
		rest := slices.Delete(slices.Clone(list), i, i+1)
		if id == now {
			now = ""
			if len(rest) > 0 {
				now = rest[min(i, len(rest)-1)].ID
			}
		}
		put(rest, now)
		sound.Play(sound.Close)
		kit.Log("ClosableTabs", "closed", "tabs", len(rest))
	}
	return root.Children(func() {
		parts := ui.TabsBase(at)
		parts.List.OnChange(func() {
			active.Set(open.Peek()[at.Peek()].ID)
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("ClosableTabs", "picked", "index", at.Peek())
		})
		parts.List.Label(label).BaseStyle(tabsBase).Hidden(func() bool { return len(open.Get()) == 0 }).Children(func() {
			ui.For(open, tabID, func(t Tab) {
				parts.Tab().Label(t.Name).BaseStyle(closeTab).Style(closeLook, s.Radius(r)).Children(func() {
					ui.Text(t.Name).Style(single)
					x := ui.ButtonBase().Label(fmt.Sprintf(o.Close, t.Name)).BaseStyle(closeBase).Style(hovers, s.Radius(r))
					kit.Press(x).OnClick(func() { shut(t.ID) }).Children(func() { glyph("x") })
				})
			})
		})
		add := ui.ButtonBase().Label(o.Add).Tooltip(o.Add).BaseStyle(iconBox).Style(hovers, s.Radius(r))
		kit.Press(add).OnClick(func() {
			list := open.Peek()
			t := Tab{fresh(list), fmt.Sprintf(o.Untitled, len(list)+1)}
			put(append(slices.Clone(list), t), t.ID)
			sound.Play(sound.Pop)
			kit.Log("ClosableTabs", "added", "tabs", len(list)+1)
		}).Children(func() { glyph("plus") })
	})
}

// fresh is an ID no tab of list has.
func fresh(list []Tab) string {
	for n := len(list) + 1; ; n++ {
		id := fmt.Sprintf("untitled-%d", n)
		if !slices.ContainsFunc(list, func(t Tab) bool { return t.ID == id }) {
			return id
		}
	}
}
