package project

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Lane is one Kanban column.
type Lane struct {
	ID, Title string
	Cards     []Task
}

// BoardOptions are the board labels; New titles added cards.
type BoardOptions struct{ Add, New, Empty string }

var (
	laneInks = [...]s.Color{s.Palette.TextMuted, s.Palette.Accent, s.Palette.Warning, s.Palette.Success}
	laneLook = s.Of(flexible, s.Basis(0), eased, s.Background(s.Palette.SurfaceHover.Alpha(0.5)), s.BorderWidth(1), s.BorderColor(s.Palette.Border.Alpha(0)))
	laneOver = s.Of(s.Background(s.Palette.Accent.Alpha(0.1)), s.BorderColor(s.Palette.Accent.Alpha(0.5)))
	// sliding eases a dragged row's place with its looks.
	sliding = ui.Animate(&ui.Transition{Animation: ui.Snappy, Position: true, Pose: true, Colors: true})
)

// boardDrag is a card on its way within one board.
type boardDrag struct {
	grid *int
	id   string
}

// Board adds draggable Kanban cards; cue Drop.
func Board(lanes *ui.Signal[[]Lane], o BoardOptions) ui.Element {
	const bad = "project: Board needs lanes"
	if lanes == nil {
		panic(bad)
	}
	laneID := func(lane Lane) string { return lane.ID }
	now := ui.NewMemoFunc(func() []Lane {
		all := lanes.Get()
		if len(all) == 0 {
			panic(bad)
		}
		var titles, ids []string
		for _, lane := range all {
			titles = append(titles, lane.Title)
			for _, task := range lane.Cards {
				validTask("Board", task)
				ids = append(ids, task.ID)
			}
		}
		unique("Board", titles)
		unique("Board", ids)
		kit.Unique(all, laneID, "project: Board")
		return all
	}, nil)
	def(&o.Add, "Add card")
	def(&o.New, "New card")
	def(&o.Empty, "Drop cards here")
	root := ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(8)).Style(filled).Role(ui.RoleGroup)
	grid, made := new(int), 0
	place := func(all []Lane, k string) int {
		return slices.IndexFunc(all, func(lane Lane) bool { return lane.ID == k })
	}
	add := func(k string) {
		all, id := copyLanes(lanes.Peek()), ""
		for id == "" || slices.ContainsFunc(all, func(lane Lane) bool { return slices.ContainsFunc(lane.Cards, hasID(id)) }) {
			made++
			id = fmt.Sprint("new-", made)
		}
		i := place(all, k)
		all[i].Cards = append(all[i].Cards, Task{ID: id, Title: o.New})
		lanes.Set(all)
		root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("Board", "added", "lane", i)
	}
	// drop puts a card before another, "" for last.
	drop := func(d boardDrag, k, before string) {
		if d.grid != grid || d.id == before {
			return
		}
		all := copyLanes(lanes.Peek())
		to := place(all, k)
		if !moveCard(all, d.id, to, before) {
			return
		}
		lanes.Set(all)
		root.SetChanged()
		sound.Play(sound.Drop)
		kit.Log("Board", "moved", "lane", to)
	}
	return root.Children(func() {
		rows(now.Get, laneID, func(k string, lane func() Lane) {
			over := ui.NewSignal(false)
			zone := ui.Column().BaseStyle(s.Gap(6), s.Padding(8)).Style(laneLook, s.Radius(kit.Radius(1)), s.When(over, laneOver))
			zone.OnDrop(func(d boardDrag, _ ui.Point) { drop(d, k, "") }).
				OnDragOver(func(_ boardDrag, in bool) { over.Set(in) })
			zone.Children(func() {
				ui.Box().BaseStyle(across, s.Gap(8), s.Padding(2, 4)).Style(filled).Children(func() {
					ui.Box().BaseStyle(s.Size(8)).Style(kept, s.Radius(999), s.Background(func() s.Color {
						return laneInks[max(0, place(now.Get(), k))%len(laneInks)]
					}))
					ui.Text(func() string { return lane().Title }).Style(rem(0.8), bold, restLine)
					kit.Chip(func() string { return fmt.Sprint(len(lane().Cards)) }, s.Palette.TextMuted)
				})
				// Cards share a parent only with cards.
				ui.Column().BaseStyle(s.Gap(6)).Style(filled).Children(func() {
					arrive := kit.Stagger()
					rows(func() []Task { return lane().Cards }, taskID, func(id string, task func() Task) {
						row := kit.Card().BaseStyle(s.Gap(6), s.Padding(10)).Style(filled, sliding, s.Hover(s.Y(-2)), s.Cursor(s.CursorGrab)).
							Focusable().Label(func() string { return task().Title }).Drag(boardDrag{grid, id}).
							OnDrop(func(d boardDrag, _ ui.Point) { drop(d, k, id) })
						arrive(row).Children(func() { taskFace(task) })
					})
					ui.Show(func() bool { return len(lane().Cards) == 0 }, func() {
						ui.Box().BaseStyle(centered, s.Height(56)).Style(filled, s.Radius(kit.Radius(1)), s.BorderWidth(1),
							s.BorderColor(s.Palette.Border), s.BorderStyle(s.Dashed)).Children(func() { kit.Muted(o.Empty).Style(rem(0.7)) })
					})
				})
				kit.Press(ui.ButtonBase().BaseStyle(centered, s.Direction(s.Horizontal), s.Gap(4), s.Padding(6)).
					Style(filled, muted, s.Radius(kit.Radius(1)), s.Background(s.Palette.SurfaceHover.Alpha(0)),
						s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)))).
					Label(o.Add).OnClick(func() { add(k) }).Children(func() {
					glyph("plus", 14)
					ui.Text(o.Add).Style(rem(0.75), kept)
				})
			})
		})
	})
}

func hasID(id string) func(Task) bool { return func(t Task) bool { return t.ID == id } }

// copyLanes copies the lanes and their card lists.
func copyLanes(lanes []Lane) []Lane {
	all := slices.Clone(lanes)
	for i := range all {
		all[i].Cards = slices.Clone(all[i].Cards)
	}
	return all
}

// moveCard moves card id before card before; false if unmoved.
func moveCard(lanes []Lane, id string, to int, before string) bool {
	var task Task
	from, was := -1, -1
	for li := range lanes {
		if i := slices.IndexFunc(lanes[li].Cards, hasID(id)); i >= 0 {
			task, from, was = lanes[li].Cards[i], li, i
			lanes[li].Cards = slices.Delete(lanes[li].Cards, i, i+1)
		}
	}
	// The app may remove a card while it is dragged.
	if from < 0 {
		return false
	}
	at := slices.IndexFunc(lanes[to].Cards, hasID(before))
	if at < 0 {
		at = len(lanes[to].Cards)
	}
	lanes[to].Cards = slices.Insert(lanes[to].Cards, at, task)
	return from != to || was != at
}
