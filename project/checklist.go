package project

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChecklistItem is one editable checklist item; ID is unique.
type ChecklistItem struct {
	ID, Title string
	Done      bool
}

// ChecklistOptions word the card; Toggle formats each box's label.
type ChecklistOptions struct{ Title, Count, Add, NewItem, Toggle, Empty string }

var boxLook = s.Of(kept, s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	s.Hover(s.Background(s.Palette.SurfaceHover)), s.Checked(s.Background(s.Palette.Success), s.BorderColor(s.Palette.Success)))

// Checklist edits a checklist; cue Toggle, Pop.
func Checklist(items *ui.Signal[[]ChecklistItem], o ChecklistOptions) ui.Element {
	if items == nil {
		panic("project: Checklist needs items")
	}
	def(&o.Title, "Checklist")
	def(&o.Count, "%d of %d")
	def(&o.Add, "Add item")
	def(&o.NewItem, "New item")
	def(&o.Toggle, "Toggle %s")
	def(&o.Empty, "No items yet")
	now := ui.NewMemoFunc(func() []ChecklistItem {
		all := items.Get()
		ids := make([]string, len(all))
		for i, item := range all {
			if item.Title == "" {
				panic(fmt.Sprintf("project: Checklist %q item %q is empty", o.Title, item.ID))
			}
			ids[i] = item.ID
		}
		unique("Checklist", ids)
		return all
	}, nil)
	total := func() int { return len(now.Get()) }
	done := func() (n int) {
		for _, item := range now.Get() {
			if item.Done {
				n++
			}
		}
		return n
	}
	ink := reachedInk(func() bool { return total() > 0 && done() == total() })
	root := card()
	// change edits item k, then tells the caller.
	change := func(k string, cue sound.Cue, edit func(item *ChecklistItem)) {
		all := slices.Clone(items.Peek())
		i := slices.IndexFunc(all, func(item ChecklistItem) bool { return item.ID == k })
		edit(&all[i])
		items.Set(all)
		root.SetChanged()
		sound.Play(cue)
		kit.Log("Checklist", "edited", "index", i, "done", all[i].Done)
	}
	made := 0
	add := func() {
		all, id := items.Peek(), ""
		for id == "" || slices.ContainsFunc(all, func(item ChecklistItem) bool { return item.ID == id }) {
			made++
			id = fmt.Sprint("new-", made)
		}
		items.Set(append(slices.Clip(all), ChecklistItem{ID: id, Title: o.NewItem}))
		root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("Checklist", "added", "count", len(all)+1)
	}
	return root.Children(func() {
		kit.CardHead("list-checks", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprintf(o.Count, done(), total()) }, ink)
		})
		ui.Column().BaseStyle(s.Gap(2), s.Padding(10, 8)).Style(filled).Children(func() {
			ui.Box().BaseStyle(s.Padding(0, 4, 6, 4)).Style(filled).Children(func() {
				progress(o.Title, func() float64 { return float64(done()) / float64(max(1, total())) }, ink)
			})
			ui.Show(func() bool { return total() == 0 }, func() {
				kit.Muted(o.Empty).BaseStyle(s.Padding(6, 4)).Style(rem(0.8))
			})
			ui.Column().BaseStyle(s.Gap(2)).Style(filled).Children(func() {
				arrive := kit.Stagger()
				rows(now.Get, func(item ChecklistItem) string { return item.ID }, func(k string, item func() ChecklistItem) {
					title, on := func() string { return item().Title }, func() bool { return item().Done }
					arrive(ui.Box().BaseStyle(across, s.Gap(8), s.Padding(4)).Style(filled, s.Radius(kit.Radius(1)))).Children(func() {
						kit.Press(ui.ButtonBase().BaseStyle(centered, s.Size(20)).Style(boxLook, s.Radius(kit.Space(1.25)))).
							Label(func() string { return fmt.Sprintf(o.Toggle, title()) }).Checked(on).OnClick(func() {
							change(k, sound.Toggle, func(item *ChecklistItem) { item.Done = !item.Done })
						}).Children(func() {
							ui.Show(on, func() {
								kit.Arrive(glyph("check", 14).Style(s.TextColor(s.Palette.AccentText)), kit.From{Scale: 0.4, Fade: 1}, 0)
							})
						})
						checklistTitle(title, on, func(text string) {
							change(k, sound.Pop, func(item *ChecklistItem) { item.Title = text })
						})
					})
				})
			})
			kit.Press(ui.ButtonBase().BaseStyle(across, s.Gap(8), s.Padding(6, 4)).Style(filled, muted, s.Radius(kit.Radius(1)),
				s.Background(s.Palette.Background), s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Accent)))).
				Label(o.Add).OnClick(add).Children(func() {
				glyph("plus", 16)
				ui.Text(o.Add).Style(rem(0.8), kept)
			})
		})
	})
}

// checklistTitle edits a title in place; blank text goes back.
func checklistTitle(title func() string, done func() bool, rename func(text string)) {
	text := ui.NewSignal(ui.Untrack(title))
	ui.Watch(title, func(now, _ string) { text.Set(now) })
	ui.EditableText(text).Label(title).Style(rem(0.85), flexible, eased, s.TextColor(s.Palette.Text), s.When(done, struck)).OnChange(func() {
		if strings.TrimSpace(text.Peek()) == "" {
			text.Set(ui.Untrack(title))
			kit.Log("Checklist", "empty rejected")
			return
		}
		rename(text.Peek())
	})
}
