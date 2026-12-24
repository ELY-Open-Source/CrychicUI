package project

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Subtask is one checklist item.
type Subtask struct {
	ID, Title string
	Done      bool
}

// SubtasksOptions word the list; Count takes done and total.
type SubtasksOptions struct{ Title, Count string }

var tickLook = s.Of(kept, s.TextColor(s.Palette.AccentText), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	s.Background(s.Palette.Success.Alpha(0)), eased)

// Subtasks shows a checklist with done count bar; cue Toggle.
func Subtasks(items *ui.Signal[[]Subtask], o SubtasksOptions) ui.Element {
	const bad = "project: Subtasks needs items"
	if items == nil {
		panic(bad)
	}
	def(&o.Title, "Subtasks")
	def(&o.Count, "%d of %d")
	id := func(item Subtask) string { return item.ID }
	now := ui.NewMemoFunc(func() []Subtask {
		all := items.Get()
		if len(all) == 0 {
			panic(bad)
		}
		names := make([]string, len(all))
		for i, item := range all {
			names[i] = item.Title
		}
		unique("Subtasks", names)
		kit.Unique(all, id, "project: Subtasks")
		return all
	}, nil)
	done := func() (n int) {
		for _, item := range now.Get() {
			if item.Done {
				n++
			}
		}
		return n
	}
	full := func() bool { return done() == len(now.Get()) }
	root := card()
	toggle := func(k string) {
		all := slices.Clone(items.Peek())
		i := slices.IndexFunc(all, func(item Subtask) bool { return item.ID == k })
		all[i].Done = !all[i].Done
		items.Set(all)
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("Subtasks", "toggled", "index", i, "done", all[i].Done)
	}
	return root.Children(func() {
		kit.CardHead("list-checks", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprintf(o.Count, done(), len(now.Get())) }, func() s.Color {
				if full() {
					return s.Palette.Success
				}
				return s.Palette.TextMuted
			})
		})
		ui.Column().BaseStyle(s.Padding(12, 12, 4, 12)).Style(filled).Children(func() {
			progress(o.Title, func() float64 { return float64(done()) / float64(len(now.Get())) }, reachedInk(full))
		})
		ui.Column().BaseStyle(s.Padding(4)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(now.Get, id, func(k string, item func() Subtask) {
				title, on := func() string { return item().Title }, func() bool { return item().Done }
				row := kit.Press(ui.ButtonBase().BaseStyle(across, s.Gap(10), s.Padding(6, 8)).
					Style(filled, s.Radius(kit.Radius(1)), s.Background(s.Palette.SurfaceHover.Alpha(0)),
						s.Hover(s.Background(s.Palette.SurfaceHover.Alpha(0.7))))).
					Label(title).Checked(on).OnClick(func() { toggle(k) })
				arrive(row).Children(func() {
					ui.Box().BaseStyle(centered, s.Size(18)).Style(tickLook, s.Radius(kit.Space(1)),
						s.When(on, s.BorderColor(s.Palette.Success), s.Background(s.Palette.Success))).Children(func() {
						ui.Show(on, func() { kit.Arrive(glyph("check", 12), kit.From{Scale: 0.4, Fade: 1}, 0) })
					})
					ui.Text(title).Style(rem(0.85), flexible, eased, s.TextColor(s.Palette.Text), s.When(on, struck))
				})
			})
		})
	})
}
