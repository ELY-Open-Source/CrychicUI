package project

import (
	"fmt"
	"math"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BacklogOptions word the list; Total takes issues and points.
type BacklogOptions struct{ Title, Total string }

// backlogDrag is an issue on its way within one backlog.
type backlogDrag struct {
	grid *int
	key  string
}

var backlogLook = s.Of(filled, sliding, s.Cursor(s.CursorGrab), s.Background(s.Palette.SurfaceHover.Alpha(0)),
	s.Hover(s.Background(s.Palette.SurfaceHover.Alpha(0.7))))

// Backlog orders issues by drag; cue Drop.
func Backlog(issues *ui.Signal[[]Issue], o BacklogOptions) ui.Element {
	const bad = "project: Backlog needs issues"
	if issues == nil {
		panic(bad)
	}
	def(&o.Title, "Backlog")
	def(&o.Total, "%d issues · %d pts")
	now := ui.NewMemoFunc(func() []Issue {
		all := issues.Get()
		if len(all) == 0 {
			panic(bad)
		}
		keys, points := make([]string, len(all)), 0
		for i, issue := range all {
			validIssue("Backlog", issue)
			keys[i] = issue.Key
			if issue.Points > math.MaxInt-points {
				panic(fmt.Sprintf("project: Backlog %q points overflow", o.Title))
			}
			points += issue.Points
		}
		unique("Backlog", keys)
		return all
	}, nil)
	place := func(all []Issue, key string) int {
		return slices.IndexFunc(all, func(issue Issue) bool { return issue.Key == key })
	}
	root, grid := card(), new(int)
	drop := func(d backlogDrag, key string) {
		all := slices.Clone(issues.Peek())
		from, to := place(all, d.key), place(all, key)
		if d.grid != grid || from < 0 || from == to {
			return
		}
		issue := all[from]
		issues.Set(slices.Insert(slices.Delete(all, from, from+1), to, issue))
		root.SetChanged()
		sound.Play(sound.Drop)
		kit.Log("Backlog", "moved", "from", from, "to", to)
	}
	return root.Children(func() {
		kit.CardHead("list-ordered", o.Title, func() {
			kit.Chip(func() string {
				points := 0
				for _, issue := range now.Get() {
					points += issue.Points
				}
				return fmt.Sprintf(o.Total, len(now.Get()), points)
			}, s.Palette.TextMuted)
		})
		ui.Column().BaseStyle(s.Padding(4)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(now.Get, func(issue Issue) string { return issue.Key }, func(key string, issue func() Issue) {
				title, assignee, over := func() string { return issue().Title }, func() string { return issue().Assignee }, ui.NewSignal(false)
				last := 0
				row := ui.Box().BaseStyle(across, s.Gap(8), s.Padding(6, 8), s.MinHeight(36)).
					Style(backlogLook, s.Radius(kit.Radius(1)), s.When(over, s.Background(s.Palette.Accent.Alpha(0.12)))).
					Focusable().Label(title).Drag(backlogDrag{grid, key}).
					OnDrop(func(d backlogDrag, _ ui.Point) { drop(d, key) }).
					OnDragOver(func(d backlogDrag, in bool) { over.Set(in && d.key != key) })
				arrive(row).Children(func() {
					glyph("grip-vertical", 14).Style(muted)
					kit.Numeric(func() string {
						if i := place(now.Get(), key); i >= 0 {
							last = i + 1
						}
						return fmt.Sprint(last)
					}).BaseStyle(s.Width(16)).Style(rem(0.7), muted, kept)
					glyph(func() string { mark, _ := issueLook(issue().Type); return mark }, 14).
						Style(s.TextColor(func() s.Color { _, ink := issueLook(issue().Type); return ink }))
					ui.Text(key).Style(s.Font("monospace"), rem(0.7), bold, muted, kept)
					ui.Text(title).Style(rem(0.8), restLine)
					glyph(func() string { mark, _ := priorityLook(issue().Priority); return mark }, 14).
						Style(s.TextColor(func() s.Color { _, ink := priorityLook(issue().Priority); return ink }))
					ui.Show(func() bool { return issue().Points > 0 }, func() {
						kit.Chip(func() string { return fmt.Sprint(issue().Points) }, s.Palette.TextMuted)
					})
					ui.Show(func() bool { return assignee() != "" }, func() { face(assignee, 6, 0.6).Tooltip(assignee) })
				})
			})
		})
	})
}
