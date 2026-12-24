package health

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Habit is a row of the grid.
type Habit struct{ ID, Name string }

// HabitDay is a column of the grid.
type HabitDay struct{ ID, Label string }

// HabitsOptions word the grid; Cell takes habit and day.
type HabitsOptions struct{ Title, Cell, Streak string }

// habitGrid is checked marks by habit and day.
type habitGrid struct {
	habits []Habit
	days   []HabitDay
	marks  [][]bool
}

// at finds where habit and day stand, -1 for none.
func (g habitGrid) at(habit, day string) (i, j int) {
	return slices.IndexFunc(g.habits, func(h Habit) bool { return h.ID == habit }),
		slices.IndexFunc(g.days, func(d HabitDay) bool { return d.ID == day })
}

func (g habitGrid) on(habit, day string) bool {
	i, j := g.at(habit, day)
	return i >= 0 && j >= 0 && g.marks[i][j]
}

// streak counts a habit's marks up to the last day.
func (g habitGrid) streak(habit string) (n int) {
	i, _ := g.at(habit, "")
	if i < 0 {
		return 0
	}
	for _, on := range slices.Backward(g.marks[i]) {
		if !on {
			break
		}
		n++
	}
	return n
}

// Habits toggles habits by day with streaks; cue Toggle.
func Habits[H ui.ListValue[Habit], D ui.ListValue[HabitDay]](habits H, days D, done *ui.Signal[[][]bool], o HabitsOptions) ui.Element {
	def(&o.Title, "Habits")
	bad := fmt.Sprintf("health: Habits %q needs habits, 1 to 14 days and a row of marks per habit", o.Title)
	readHabits, readDays := kit.List[Habit](habits), kit.List[HabitDay](days)
	if done == nil || readHabits == nil || readDays == nil {
		panic(bad)
	}
	habitID, dayID := func(h Habit) string { return h.ID }, func(d HabitDay) string { return d.ID }
	now := ui.NewMemoFunc(func() habitGrid {
		g := habitGrid{readHabits(), readDays(), done.Get()}
		if len(g.habits) == 0 || len(g.days) == 0 || len(g.days) > 14 || len(g.marks) != len(g.habits) {
			panic(bad)
		}
		var names, labels []string
		for i, row := range g.marks {
			if len(row) != len(g.days) {
				panic(fmt.Sprintf("health: Habits %q row %q has %d marks for %d days", o.Title, g.habits[i].Name, len(row), len(g.days)))
			}
			names = append(names, g.habits[i].Name)
		}
		for _, d := range g.days {
			labels = append(labels, d.Label)
		}
		unique("Habits", names)
		unique("Habits", labels)
		kit.Unique(g.habits, habitID, fmt.Sprintf("health: Habits %q", o.Title))
		kit.Unique(g.days, dayID, fmt.Sprintf("health: Habits %q", o.Title))
		return g
	}, nil)
	def(&o.Cell, "%s on %s")
	def(&o.Streak, "%d")
	root := card().Role(ui.RoleGroup)
	toggle := func(habit, day string) {
		i, j := now.Get().at(habit, day)
		on := !done.Peek()[i][j]
		marks := slices.Clone(done.Peek())
		marks[i] = slices.Clone(marks[i])
		marks[i][j] = on
		done.Set(marks)
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("Habits", "toggled", "habit", i, "day", j, "on", on)
	}
	return root.Children(func() {
		kit.CardHead("calendar-check", o.Title, nil)
		view := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), filled).Label(o.Title)
		view.Children(func() {
			ui.Column().BaseStyle(s.Gap(6), s.Padding(12)).Children(func() {
				ui.Box().BaseStyle(across, s.Gap(4)).Children(func() {
					ui.Box().BaseStyle(s.Width(104)).Style(kept)
					rows(func() []HabitDay { return now.Get().days }, dayID, func(_ string, day func() HabitDay) {
						kit.Muted(func() string { return day().Label }).BaseStyle(s.Width(32)).
							Style(rem(0.62), kept, s.TextAlign(s.Center), s.SingleLine(true))
					})
					ui.Box().BaseStyle(s.Width(40)).Style(kept)
				})
				arrive := kit.Stagger()
				rows(func() []Habit { return now.Get().habits }, habitID, func(id string, habit func() Habit) {
					arrive(ui.Box().BaseStyle(across, s.Gap(4))).Children(func() {
						ui.Text(func() string { return habit().Name }).BaseStyle(s.Width(104)).
							Style(rem(0.8), bold, kept, s.SingleLine(true))
						rows(func() []HabitDay { return now.Get().days }, dayID, func(day string, column func() HabitDay) {
							habitCell(func() bool { return now.Get().on(id, day) }, func() { toggle(id, day) }).
								Label(func() string { return fmt.Sprintf(o.Cell, habit().Name, column().Label) })
						})
						habitStreak(func() int { return now.Get().streak(id) }, o.Streak)
					})
				})
			})
		})
	})
}

// habitCell is one mark, half a border darker on hover.
func habitCell(on func() bool, toggle func()) ui.Element {
	over := blend(s.Palette.SurfaceHover, s.Palette.Border, 0.5)
	b := kit.Press(ui.ButtonBase().BaseStyle(centered, s.Size(32)).
		Style(kept, s.Radius(kit.Space(1.5)), s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.AccentText),
			s.Dynamic(func() s.Attr { return s.Hover(s.Background(over())) }), s.Checked(s.Background(s.Palette.Success)))).
		Checked(on).OnClick(toggle)
	return b.Children(func() {
		ui.Show(on, func() { kit.Arrive(glyph("check", 14), kit.From{Scale: 0.3, Fade: 1}, 0) })
	})
}

// habitStreak is a flame and a count, muted at zero.
func habitStreak(n func() int, format string) {
	ui.Box().BaseStyle(across, s.Justify(s.End), s.Gap(2), s.Width(40)).Style(kept, s.TextColor(s.Palette.Warning),
		s.When(func() bool { return n() == 0 }, s.TextColor(s.Palette.TextMuted))).Children(func() {
		glyph("flame", 14)
		kit.Numeric(func() string { return fmt.Sprintf(format, n()) }).Style(rem(0.76), bold, kept)
	})
}
