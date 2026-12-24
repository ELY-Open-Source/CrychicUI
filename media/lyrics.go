package media

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	lineLook = s.Of(bold, snappy, s.Origin(0, 0.5), quiet)
	lineLit  = s.Of(s.TextColor(s.Palette.Text), s.Scale(1.04))
	lineSung = s.TextColor(s.Palette.TextMuted.Alpha(0.55))
)

// Line is a lyric shown from At.
type Line struct {
	ID   string
	At   time.Duration
	Text string
}

// LyricsOptions tune a Lyrics.
type LyricsOptions struct {
	// Height of the view; zero gives the default.
	Height float32
}

// Lyrics lights the line at pos and scrolls to it.
func Lyrics[V ui.ListValue[Line]](label string, lines V, pos func() time.Duration, o LyricsOptions) ui.Element {
	read, id := kit.List[Line](lines), func(l Line) string { return l.ID }
	if label == "" || read == nil || len(ui.Untrack(read)) == 0 {
		panic(fmt.Sprintf("media: Lyrics %q needs a label and lines", label))
	}
	given("Lyrics", label, "pos", pos)
	all := listed("Lyrics", label, read, id, func(now []Line) {
		for i, l := range now {
			if l.Text == "" || l.At < 0 || i > 0 && l.At < now[i-1].At {
				panic(fmt.Sprintf("media: Lyrics %q lines need text and rising times", label))
			}
		}
	})
	height := size("Lyrics", label, o.Height, 48)
	now := ui.NewMemo(func() int {
		in := -1
		for i, l := range all() {
			if l.At <= pos() {
				in = i
			}
		}
		return in
	})
	rows := map[string]ui.Element{}
	// Nothing inside takes the focus, so the view does.
	root := ui.ScrollView().Focusable().FocusRingOffset(-2).Label(label).Style(wide, s.Height(height))
	root.Children(func() {
		ui.Column().BaseStyle(s.Gap(8), s.Padding(16, 8)).Style(wide).Children(func() {
			ui.For(all, id, func(l Line) {
				index := func() int { return place(all(), id, l.ID) }
				rows[l.ID] = ui.Text(l.Text).Style(lineLook, s.FontSize(kit.Rem(1.15)),
					s.When(func() bool { return index() == now.Get() }, lineLit),
					s.When(func() bool { return index() < now.Get() }, lineSung))
			})
		})
	})
	ui.Watch(func() string {
		if i := now.Get(); i >= 0 {
			return all()[i].ID
		}
		return ""
	}, func(lit, _ string) {
		if lit != "" {
			rows[lit].ScrollIntoView(ui.ScrollIntoViewOptions{})
		}
	})
	return root
}
