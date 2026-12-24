package learn

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Week is one syllabus week; done weeks lead.
type Week struct {
	ID, Title string
	Topics    []string
	Done      bool
}

// SyllabusOptions word the list; Week takes a number.
type SyllabusOptions struct{ Title, Week, Topics, Topic, Now string }

var weekLook = s.Of(filled, s.Hover(s.Background(s.Palette.SurfaceHover)))

// ongoing is the first week not done, else their count.
func ongoing(weeks []Week) int {
	for i, w := range weeks {
		if !w.Done {
			return i
		}
	}
	return len(weeks)
}

func checkWeeks(all []Week) {
	for i, w := range all {
		if len(w.Topics) == 0 {
			panic(fmt.Sprintf("learn: Syllabus week %q needs topics", w.Title))
		}
		unique("Syllabus", w.Topics)
		if w.Done && ongoing(all) < i {
			panic(fmt.Sprintf("learn: Syllabus week %q is done after an open one", w.Title))
		}
	}
	unique("Syllabus", column(all, func(w Week) string { return w.Title }))
	unique("Syllabus", column(all, func(w Week) string { return w.ID }))
}

// Syllabus folds weeks open to their topics; cues Open, Close.
func Syllabus[V ui.ListValue[Week]](weeks V, open *ui.Signal[string], o SyllabusOptions) ui.Element {
	def(&o.Title, "Syllabus")
	bad := fmt.Sprintf("learn: Syllabus %q needs weeks and an open week in range", o.Title)
	read := kit.List[Week](weeks)
	if open == nil || read == nil {
		panic(bad)
	}
	all := listed(fmt.Sprintf("learn: Syllabus %q", o.Title), read, func(w Week) string { return w.ID }, func(all []Week) {
		if len(all) == 0 {
			panic(bad)
		}
		checkWeeks(all)
	})
	ui.Effect(func() {
		if open.Get() != "" && all.index(open.Get()) < 0 {
			panic(bad)
		}
	})
	def(&o.Week, "Week %d")
	def(&o.Topics, "%d topics")
	def(&o.Topic, "1 topic")
	def(&o.Now, "This week")
	root := card().Role(ui.RoleList).Label(o.Title)
	toggle := func(id string) {
		on, cue := open.Peek() != id, sound.Open
		if on {
			open.Set(id)
		} else {
			open.Set("")
			cue = sound.Close
		}
		root.SetChanged()
		sound.Play(cue)
		kit.Log("Syllabus", "toggled", "week", all.index(id), "open", on)
	}
	return root.Children(func() {
		kit.CardHead("calendar-range", o.Title, nil)
		ui.Column().BaseStyle(s.Gap(4), s.Padding(8)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			all.each(func(id string, week func() Week, at func() int) {
				on := func() bool { return open.Get() == id }
				now := func() bool { return at() == ongoing(all.all.Get()) }
				ink := func() s.Color {
					switch {
					case week().Done:
						return s.Palette.Success
					case now():
						return s.Palette.Accent
					}
					return s.Palette.TextMuted
				}
				item := ui.Column().Style(filled, eased, s.Radius(kit.Radius(1)),
					s.Background(either(on, s.Palette.SurfaceHover.Alpha(0.6), s.Palette.Background)))
				arrive(item).Children(func() {
					b := kit.Press(ui.ButtonBase().BaseStyle(across, s.Gap(10), s.Padding(10)).Style(weekLook, s.Radius(kit.Radius(1)))).
						Label(func() string { return week().Title }).Expanded(on).OnClick(func() { toggle(id) })
					b.Children(func() { weekHead(week, at, on, now, ink, o) })
					layout.Collapse(on, func() { weekTopics(week, ink) })
				})
			})
		})
	})
}

// weekHead is a week's badge, name, topic count and chevron.
func weekHead(week func() Week, at func() int, on, now func() bool, ink func() s.Color, o SyllabusOptions) {
	disc(8).Style(s.Background(faint(ink, 0.14)), s.TextColor(ink)).Children(func() {
		ui.Show(func() bool { return week().Done }, func() { glyph("check", 16) }, func() {
			ui.Text(func() string { return fmt.Sprint(at() + 1) }).Style(rem(0.8), bold, kept)
		})
	})
	ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
		kit.Muted(func() string { return fmt.Sprintf(o.Week, at()+1) }).Style(rem(0.66), bold, fullLine)
		ui.Text(func() string { return week().Title }).Style(rem(0.86), bold, fullLine)
	})
	ui.Show(now, func() { kit.Chip(o.Now, s.Palette.Accent) })
	kit.Muted(func() string {
		if n := len(week().Topics); n != 1 {
			return fmt.Sprintf(o.Topics, n)
		}
		return o.Topic
	}).Style(rem(0.7), kept)
	chevron(on)
}

// weekTopics lists a week's topics.
func weekTopics(week func() Week, ink func() s.Color) {
	ui.Column().BaseStyle(s.Gap(6), s.Padding(0, 12, 12, 52)).Style(filled).Children(func() {
		ui.For(func() []string { return week().Topics }, func(topic string) string { return topic }, func(topic string) {
			ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
				ui.Box().BaseStyle(s.Size(6)).Style(kept, round, s.Background(ink))
				ui.Text(topic).Style(rem(0.8), flexible)
			})
		})
	})
}
