package devtools

import (
	"fmt"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LogLine is one log entry; Source is optional.
type LogLine struct {
	ID, Time, Message, Source string
	Level                     Level
}

// LogViewOptions word the panel; Levels names Debug to Error.
type LogViewOptions struct {
	Title, Search, Follow, Empty string
	Levels                       [4]string
	Height                       float32
}

// LogView shows leveled logs with search and follow; cue Toggle.
func LogView[V ui.ListValue[LogLine]](lines V, query *ui.Signal[string], follow *ui.Signal[bool], o LogViewOptions) ui.Element {
	if query == nil || follow == nil || !(o.Height >= 0) {
		panic(fmt.Sprintf("devtools: LogView %q needs query and follow state", o.Title))
	}
	read, id := listed[LogLine](lines), func(l LogLine) string { return l.ID }
	now := checked(func() []LogLine {
		all := read()
		for _, l := range all {
			if l.Time == "" || l.Message == "" {
				panic(fmt.Sprintf("devtools: LogView line %q needs a time and message", l.ID))
			}
			validLevel("LogView", l.Level)
		}
		unique("LogView", column(all, id))
		return all
	})
	def(&o.Title, "Logs")
	def(&o.Search, "Search logs")
	def(&o.Follow, "Follow")
	def(&o.Empty, "No matching logs")
	for i, name := range [...]string{"DEBUG", "INFO", "WARN", "ERROR"} {
		def(&o.Levels[i], name)
	}
	shown := ui.NewMemoFunc(func() (out []LogLine) {
		for _, l := range now.Get() {
			if lo, _ := kit.IndexFold(l.Message, query.Get()); query.Get() == "" || lo >= 0 {
				out = append(out, l)
			}
		}
		return out
	}, nil)
	root, toEnd := card(ui.RoleGroup), func() {}
	return root.Children(func() {
		ui.Box().BaseStyle(across, s.Gap(8), s.Padding(10, 12)).Style(underRule, s.Wrap(true)).Children(func() {
			glyph("scroll-text", 16).Style(muted)
			ui.Text(o.Title).Style(rem(0.85), bold, kept)
			kit.Chip(func() string { return fmt.Sprint(len(shown.Get())) }, s.Palette.Accent)
			ui.Box().Style(s.Grow(1))
			logSearch(root, query, o)
			logFollow(follow, o, func() {
				on := !follow.Peek()
				follow.Set(on)
				if on {
					toEnd()
				}
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("LogView", "follow", "on", on)
			})
		})
		high := func() float32 { return o.Height }
		if o.Height == 0 {
			high = kit.Space(80)
		}
		ui.Column().Style(filled, s.Height(high)).Children(func() {
			ui.Show(func() bool { return len(shown.Get()) == 0 }, func() {
				empty("search-x", o.Empty)
			}, func() {
				list := ui.List(shown, id, func(l LogLine, _ ui.ListRow) { logRow(l, query, o) }).Label(o.Title)
				list.Style(filled, s.Grow(1), s.MinHeight(0), s.Padding(4, 0)).Focusable().FocusRingOffset(-2)
				toEnd = list.ScrollToEnd
				first := true
				ui.WatchFunc(shown.Get, func(all, _ []LogLine) {
					switch {
					case first && follow.Peek():
						list.ScrollToEnd()
					case follow.Peek() && list.AtEnd() && len(all) > 0:
						list.ScrollTo(len(all)-1, s.End, ui.Smooth)
					}
					first = false
				}, nil)
			})
		})
	})
}

// logSearch is the pill that searches messages; cue Tick.
func logSearch(root ui.Element, query *ui.Signal[string], o LogViewOptions) {
	ui.Box().BaseStyle(across, s.Width(176), s.Gap(6), s.Padding(4, 8)).Style(s.MinWidth(0), round, snappy, s.BorderWidth(1),
		s.BorderColor(s.Palette.Border), s.FocusWithin(s.BorderColor(s.Palette.Accent))).Children(func() {
		glyph("search", 14).Style(muted)
		in := ui.TextInputBase(query).Placeholder(o.Search)
		in.Label(o.Search).Style(rem(0.8), flexible)
		in.OnChange(func() {
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log("LogView", "searched", "runes", utf8.RuneCountInString(query.Peek()))
		})
	})
}

// logFollow is the pill that follows new lines.
func logFollow(follow *ui.Signal[bool], o LogViewOptions, toggle func()) {
	on := s.Background(s.Palette.Accent)
	b := kit.Press(ui.ButtonBase().BaseStyle(across, s.Gap(4), s.Padding(4, 10)).Style(kept, round, snappy, muted,
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Checked(on, s.BorderColor(s.Palette.Accent), s.TextColor(s.Palette.AccentText))))
	b.Label(o.Follow).Checked(follow).OnClick(toggle).Children(func() {
		glyph("arrow-down-to-line", 14)
		ui.Text(o.Follow).Style(rem(0.75), bold, kept)
	})
}

// logRow is one line with the search marked.
func logRow(l LogLine, query *ui.Signal[string], o LogViewOptions) {
	ink := levelInk(l.Level)
	row := ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(8), s.Padding(4, 12)).Style(filled)
	if l.Level >= LevelWarn {
		row.Style(s.Background(ink.Alpha(0.06)))
	}
	row.Children(func() {
		kit.Muted(l.Time).Style(mono, rem(0.72), kept)
		ui.Text(o.Levels[l.Level]).BaseStyle(s.Width(44)).Style(mono, rem(0.68), bold, kept, s.TextColor(ink))
		ui.Spans(func() []ui.Span {
			lo, hi := kit.IndexFold(l.Message, query.Get())
			return kit.Marked(l.Message, lo, hi)
		}).Style(mono, rem(0.75), flexible)
		if l.Source != "" {
			kit.Muted(l.Source).BaseStyle(s.MaxWidth(96)).Style(mono, rem(0.68), kept, s.SingleLine(true))
		}
	})
}
