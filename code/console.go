package code

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LogLevel is a console level.
type LogLevel uint8

// Console levels.
const (
	LevelLog LogLevel = iota
	LevelWarn
	LevelError
	logLevelCount
)

// LogEntry is one console row and where it came from.
type LogEntry struct {
	Level        LogLevel
	Text, Source string
}

// ConsoleOptions are the copy knobs of Console.
type ConsoleOptions struct {
	Log, Warn, Error, Empty string
}

// logRow is an entry and its place in the log.
type logRow struct {
	at int
	LogEntry
}

var (
	levelBase = s.Of(middle, s.Padding(2, 8))
	levelFace = s.Of(across, s.Gap(4))
	logBase   = s.Of(across, s.Gap(8), s.Padding(4, 12))
	rowExit   = s.Of(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 160 * time.Millisecond}, Opacity: true}), s.Exit(s.Opacity(0)))

	levelGlyphs = [logLevelCount]string{"info", "triangle-alert", "circle-x"}
	levelInks   = [logLevelCount]s.Color{s.Palette.TextMuted, s.Palette.Warning, s.Palette.Danger}
)

// Console shows log rows filtered by level; cue Toggle.
func Console[V ui.ListValue[LogEntry]](label string, entries V, filter *ui.Signal[int], o ConsoleOptions) ui.Element {
	bad := fmt.Sprintf("code: Console %q needs a label and a filter from 0 to 7", label)
	if label == "" || filter == nil {
		panic(bad)
	}
	read := kit.List[LogEntry](entries)
	if read == nil {
		read = func() []LogEntry { return nil }
	}
	items := func() []LogEntry {
		now := read()
		for _, e := range now {
			if e.Level >= logLevelCount || e.Text == "" {
				panic(fmt.Sprintf("code: Console %q needs a known level and text in every entry", label))
			}
		}
		return now
	}
	checked(func() {
		if f := filter.Get(); f < 0 || f > 7 {
			panic(bad)
		}
		items()
	})
	def(&o.Log, "Log")
	def(&o.Warn, "Warn")
	def(&o.Error, "Error")
	def(&o.Empty, "No messages")
	names := [logLevelCount]string{o.Log, o.Warn, o.Error}
	shown := func() []logRow {
		var out []logRow
		for i, e := range items() {
			if filter.Get()&(1<<e.Level) != 0 {
				out = append(out, logRow{i, e})
			}
		}
		return out
	}
	root := kit.Card().Style(fill).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		kit.CardHead("square-terminal", label, func() {
			for lv := range logLevelCount {
				levelToggle(names[lv], lv, func() string {
					n := 0
					for _, e := range items() {
						if e.Level == lv {
							n++
						}
					}
					return strconv.Itoa(n)
				}, filter, func() {
					filter.Set(filter.Peek() ^ 1<<lv)
					root.SetChanged()
					kit.Log("Console", "filter", "level", int(lv), "on", filter.Peek()&(1<<lv) != 0)
				})
			}
		})
		ui.Column().BaseStyle(traceBody).Style(fill).Children(func() {
			arrive := kit.Stagger()
			ui.For(shown, func(r logRow) int { return r.at }, func(r logRow) {
				row := ui.Row().BaseStyle(logBase).Style(fill, rowExit)
				if r.Level != LevelLog {
					row.Style(s.Background(levelInks[r.Level].Alpha(0.07)))
				}
				arrive(row).Children(func() {
					ui.Icon(svg(levelGlyphs[r.Level])).Style(square(14), s.TextColor(levelInks[r.Level]))
					txt := ui.Text(r.Text).Style(mono, grows, font(0.8))
					if r.Level == LevelError {
						txt.Style(s.TextColor(s.Palette.Danger))
					}
					if r.Source != "" {
						kit.Muted(r.Source).Style(hintMono, font(0.7))
					}
				})
			})
			ui.Show(func() bool { return len(shown()) == 0 }, func() {
				kit.Muted(o.Empty).BaseStyle(s.Padding(16)).Style(s.AlignSelf(s.Center), kit.Enter, font(0.85))
			})
		})
	})
}

// levelToggle is a level's pill with its count.
func levelToggle(name string, lv LogLevel, count func() string, filter *ui.Signal[int], flip func()) {
	c := ui.Current()
	on := func() bool { return filter.Get()&(1<<lv) != 0 }
	tint := s.Background(levelInks[lv].Alpha(0.14))
	b := kit.Press(ui.ButtonBase().Label(func() string { return name + " " + count() }).Checked(on)).BaseStyle(levelBase).
		Style(pill, s.Hover(hot), s.When(on, tint, s.Hover(tint)), s.TextColor(func() s.Color {
			t := c.Theme()
			if !on() {
				return t.TextMuted
			}
			return [logLevelCount]s.Color{t.TextMuted, t.Warning, t.Danger}[lv].Mix(t.Text, 0.3)
		}))
	kit.OnClick(b, sound.Toggle, flip).Children(func() {
		ui.Row().BaseStyle(levelFace).Children(func() {
			ui.Icon(svg(levelGlyphs[lv])).Style(square(12))
			ui.Text(name).Style(fixed, font(0.75))
			kit.Numeric(count).Style(bold, fixed, font(0.7))
		})
	})
}
