package data

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Level is a log line's severity.
type Level uint8

// The four levels.
const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

// LogLine is a leveled, timed message.
type LogLine struct {
	ID         string
	Level      Level
	Time, Text string
}

// LogListOptions tune a LogList.
type LogListOptions struct {
	// Height of the list; zero gives the default.
	Height float32
	// Levels name the four levels, debug first.
	Levels [4]string
}

var levelInk = [4]s.Color{s.Palette.TextMuted, s.Palette.Accent, s.Palette.Warning, s.Palette.Danger}

// LogList follows leveled lines; new ones fade in.
func LogList[V ui.ListValue[LogLine]](label string, lines V, o LogListOptions) ui.Element {
	if label == "" {
		panic("data: LogList needs a label")
	}
	name := who("LogList", label)
	f := owned(name, "data: LogList needs a label", lines, func(l LogLine) string { return l.ID }, func(all []LogLine) {
		for _, l := range all {
			if l.Level > LevelError {
				panic(name + " has an unknown level")
			}
		}
	})
	for i, n := range [4]string{"DEBUG", "INFO", "WARN", "ERROR"} {
		def(&o.Levels[i], n)
	}
	young := newcomers(f)
	ui.Watch(func() int { return len(f.all()) }, func(now, was int) {
		if now > was && was > 0 {
			kit.Log("LogList", "appended", "count", now-was)
		}
	})
	return frame(label).Style(tall(o.Height)).Children(func() {
		ui.List(f.all, f.key, func(l LogLine, _ ui.ListRow) {
			row := ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(8), s.Padding(4, 12)).Style(filled, s.FontFeatures("tnum"))
			young.arrive(l.ID, row, kit.From{Fade: 1}).Children(func() {
				kit.Muted(l.Time).Style(kept, single)
				ui.Text(o.Levels[l.Level]).Style(bold, s.TextColor(levelInk[l.Level]), s.Width(kit.Space(12)), kept, single)
				ui.Text(l.Text).Style(rest)
			})
		}).FollowEnd().FollowAnimation(ui.Smooth).Label(label).Style(filled, s.Grow(1), rounded(1)).Focusable().FocusRingOffset(-2)
	})
}
