package learn

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Step is one step to put in its place.
type Step struct{ ID, Text string }

// OrderStepsOptions word the list; Count takes placed and total.
type OrderStepsOptions struct{ Title, Count, Done string }

type stepDrag struct {
	of *int
	id string
}

var (
	stepBase = s.Of(across, s.Gap(10), s.Padding(8, 10))
	stepLook = s.Of(ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Position: true}), filled,
		s.Cursor(s.CursorGrab), s.BorderWidth(1))
)

// OrderSteps orders steps by drag or Alt+Up/Down; cue Drop.
func OrderSteps[V ui.ListValue[Step]](steps *ui.Signal[[]Step], correct V, o OrderStepsOptions) ui.Element {
	def(&o.Title, "Put the steps in order")
	few := fmt.Sprintf("learn: OrderSteps %q needs at least 2 steps, as many as the answer", o.Title)
	answer := kit.List[Step](correct)
	if steps == nil || answer == nil {
		panic(few)
	}
	id := func(t Step) string { return t.ID }
	name := fmt.Sprintf("learn: OrderSteps %q", o.Title)
	now := listed(name, steps.Get, id, func(all []Step) {
		right := answer()
		if len(right) < 2 || len(all) != len(right) {
			panic(few)
		}
		unique("OrderSteps", column(right, func(t Step) string { return t.Text }))
		kit.Unique(right, id, name)
		if slices.ContainsFunc(all, func(t Step) bool { return !slices.Contains(right, t) }) {
			panic(fmt.Sprintf("learn: OrderSteps %q steps are not the answer's steps", o.Title))
		}
	})
	def(&o.Count, "%d of %d in place")
	def(&o.Done, "In order")
	good := func(i int) bool { return i < len(now.all.Get()) && answer()[i].ID == now.all.Get()[i].ID }
	placed := func() (n int) {
		for i := range now.all.Get() {
			if good(i) {
				n++
			}
		}
		return n
	}
	of, root := new(int), card().Role(ui.RoleList).Label(o.Title)
	move := func(id string, to int) {
		from := now.index(id)
		if from < 0 || from == to || to < 0 || to >= len(now.all.Peek()) {
			return
		}
		all := now.all.Peek()
		steps.Set(slices.Insert(slices.Delete(slices.Clone(all), from, from+1), to, all[from]))
		root.SetChanged()
		sound.Play(sound.Drop)
		kit.Log("OrderSteps", "moved", "from", from, "to", to)
	}
	return root.Children(func() {
		kit.CardHead("list-ordered", o.Title, func() {
			tally(func() bool { return placed() == len(now.all.Get()) },
				func() string { return fmt.Sprintf(o.Count, placed(), len(now.all.Get())) }, o.Done)
		})
		ui.Column().BaseStyle(s.Gap(6), s.Padding(12)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			now.each(func(id string, step func() Step, at func() int) {
				arrive(stepRow(stepDrag{of, id}, step, at, func() bool { return good(at()) }, move))
			})
		})
	})
}

// stepRow is a draggable step with its number.
func stepRow(self stepDrag, step func() Step, at func() int, good func() bool, move func(id string, to int)) ui.Element {
	over := ui.NewSignal(false)
	text := func() string { return step().Text }
	row := ui.Box().BaseStyle(stepBase).Style(stepLook, s.Radius(kit.Radius(1)),
		fill(s.Palette.Background, s.Palette.SurfaceHover, over.Get, always(s.Palette.Accent.Alpha(0.12))),
		s.BorderColor(func() s.Color {
			switch {
			case over.Get():
				return s.Palette.Accent
			case good():
				return s.Palette.Success
			}
			return s.Palette.Border
		})).Label(text).Focusable().Drag(self)
	row.OnDragOver(func(d stepDrag, in bool) { over.Set(in && d.of == self.of) })
	row.OnDrop(func(d stepDrag, _ ui.Point) {
		if d.of == self.of {
			move(d.id, at())
		}
	})
	shift := func(by int) func() { return func() { move(self.id, at()+by) } }
	row.OnShortcut(ui.Alt, ui.KeyUp, shift(-1)).OnShortcut(ui.Alt, ui.KeyDown, shift(1))
	return row.Children(func() {
		glyph("grip-vertical", 16).Style(muted)
		disc(6).Style(eased, s.Background(either(good, s.Palette.Success, s.Palette.SurfaceHover)),
			s.TextColor(either(good, s.Palette.AccentText, s.Palette.TextMuted))).Children(func() {
			ui.Text(func() string { return fmt.Sprint(at() + 1) }).Style(rem(0.72), bold, kept)
		})
		ui.Text(text).Style(rem(0.84), flexible)
	})
}
