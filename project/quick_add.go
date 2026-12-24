package project

import (
	"fmt"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QuickAddOptions word the field, due chip and note.
type QuickAddOptions struct{ Placeholder, Add, Due, Added, NoDue, DateFormat string }

// QuickAdd enters a task with parsed due; cue Pop.
func QuickAdd(title *ui.Signal[string], due *ui.Signal[time.Time], created *ui.Signal[bool], o QuickAddOptions) ui.Element {
	if title == nil || due == nil || created == nil {
		panic("project: QuickAdd needs title, due, and state")
	}
	def(&o.Placeholder, "Task and due")
	def(&o.Add, "Add")
	def(&o.Due, "Due %s")
	def(&o.Added, "Added · %s")
	def(&o.NoDue, "no due date")
	def(&o.DateFormat, "Mon, Jan 2")
	c, note := ui.Current(), ui.NewSignal("")
	parsed := ui.NewMemo(func() time.Time { return parseQuickDue(c.Now(), title.Get()) })
	worded := func(at time.Time) string { return fmt.Sprintf(o.Due, at.Format(o.DateFormat)) }
	blank := func() bool { return strings.TrimSpace(title.Get()) == "" }
	root := card(s.Gap(8), s.Padding(10))
	var in ui.Element
	add := func() {
		if strings.TrimSpace(title.Peek()) == "" {
			return
		}
		at, when := parseQuickDue(c.Now(), title.Peek()), o.NoDue
		if !at.IsZero() {
			when = worded(at)
		}
		due.Set(at)
		created.Set(true)
		note.Set(fmt.Sprintf(o.Added, when))
		root.SetChanged()
		// Add turns off without a title: keep the focus.
		if strings.TrimSpace(title.Peek()) == "" {
			in.Focus()
		}
		sound.Play(sound.Pop)
		kit.Log("QuickAdd", "added", "hasDue", !at.IsZero())
	}
	return root.Children(func() {
		ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			ui.Box().BaseStyle(across, s.Gap(8), s.Padding(6, 10)).Style(fieldLook, s.Radius(kit.Radius(1))).Children(func() {
				glyph("circle-plus", 16).Style(muted)
				field := ui.TextInputBase(title).Placeholder(o.Placeholder)
				field.OnTextKey(func(k ui.TextKey) bool {
					if k.Key != ui.KeyEnter || strings.TrimSpace(k.Text()) == "" {
						return false
					}
					add()
					return true
				})
				in = field.OnChange(func() {
					note.Set("")
					root.SetChanged()
				}).Label(o.Placeholder).Style(flexible)
				ui.Show(func() bool { return !parsed.Get().IsZero() }, func() {
					chip := ui.Box().BaseStyle(across, s.Gap(4), s.Padding(2, 8)).Style(kept, s.Radius(999),
						s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.Accent))
					kit.Arrive(chip, kit.From{Scale: 0.7, Fade: 1}, 0).Children(func() {
						glyph("calendar", 12)
						ui.Text(func() string { return worded(parsed.Get()) }).Style(rem(0.7), bold, kept).ContentTransition(ui.ContentTransition{})
					})
				}, func() { glyph("corner-down-left", 14).Style(muted) })
			})
			kit.Press(ui.ButtonBase().BaseStyle(centered, s.Padding(8, 14)).Style(solidLook, s.Radius(kit.Radius(1)))).
				Label(o.Add).Disabled(blank).OnClick(add).Children(func() { ui.Text(o.Add).Style(rem(0.85), bold, kept) })
		})
		ui.Show(func() bool { return note.Get() != "" }, func() {
			row := ui.Box().BaseStyle(across, s.Gap(6), s.Padding(0, 4)).Style(filled, s.TextColor(s.Palette.Success))
			kit.Arrive(row, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
				glyph("circle-check", 14)
				ui.Text(note).Style(rem(0.75), restLine)
			})
		})
	})
}

func parseQuickDue(now time.Time, title string) time.Time {
	text := strings.ToLower(strings.TrimSpace(title))
	for _, field := range strings.Fields(text) {
		switch field {
		case "today":
			return now
		case "tomorrow":
			return now.AddDate(0, 0, 1)
		default:
			if parsed, err := time.ParseInLocation("2006-01-02", field, now.Location()); err == nil {
				return parsed
			}
		}
	}
	return time.Time{}
}
