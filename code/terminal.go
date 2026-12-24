package code

import (
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TerminalOptions tune a Terminal.
type TerminalOptions struct {
	// Height of the view; zero gives the default.
	Height float32
	Prompt string
}

// termRow is a line and place; -1 for the prompt.
type termRow struct {
	at   int
	text string
}

var (
	termRowBase = s.Of(flush, s.Gap(6), s.Padding(0, 12))
	termBold    = s.Of(mono, bold, s.TextColor(s.Palette.Success))
	termOutput  = s.TextColor(s.Palette.InverseText.Alpha(0.78))
)

// Terminal shows output under a title bar and blinking prompt.
func Terminal[V ui.ListValue[string]](label string, lines V, o TerminalOptions) ui.Element {
	if label == "" {
		panic("code: Terminal needs a label")
	}
	read := kit.List[string](lines)
	if read == nil {
		read = func() []string { return nil }
	}
	def(&o.Prompt, "$")
	height := size("Terminal", o.Height, 60)
	c := ui.Current()
	from, grew := len(ui.Untrack(read)), c.Now()
	ui.Watch(func() int { return len(read()) }, func(n, was int) {
		from, grew = was, c.Now()
		if n > was {
			kit.Log("Terminal", "appended", "count", n-was)
		}
	})
	root := ui.Column().Style(termCard, rounded(), s.Height(height)).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		termChrome(label)
		ui.List(func() []termRow {
			now := read()
			rows := make([]termRow, 0, len(now)+1)
			for i, line := range now {
				rows = append(rows, termRow{i, line})
			}
			return append(rows, termRow{at: -1})
		}, func(r termRow) int { return r.at }, func(r termRow, _ ui.ListRow) {
			row := ui.Row().BaseStyle(termRowBase).Style(fill)
			if (r.at < 0 || r.at >= from) && c.Now().Sub(grew) < 200*time.Millisecond {
				kit.Arrive(row, kit.From{Y: 4, Fade: 1}, 0)
			}
			row.Children(func() {
				if r.at >= 0 {
					termLine(o.Prompt, r.text)
					return
				}
				ui.Text(o.Prompt).Style(termBold, font(0.8))
				blink := ui.Loop(time.Second, ui.Linear)
				ui.Box().Style(s.Width(kit.Space(2)), s.Height(kit.Rem(1)), s.Background(s.Palette.InverseText), s.Opacity(func() float32 {
					// At rest, under Reduce Motion, a loop holds 1.
					ph := blink.Get()
					return unit(ph < 0.6 || ph == 1)
				}))
			})
		}).FollowEnd().FollowAnimation(ui.Smooth).Label(label).Style(s.Grow(1), s.MinHeight(0), s.Justify(s.End), s.PaddingY(kit.Space(2)))
	})
}

// termLine shows a command after a prompt, else output.
func termLine(prompt, line string) {
	if cmd, ok := strings.CutPrefix(line, prompt+" "); ok {
		ui.Text(prompt).Style(termBold, fixed, font(0.8))
		ui.Text(untab(cmd)).Style(mono, bold, grows, font(0.8))
		return
	}
	ui.Text(untab(line)).Style(mono, grows, termOutput, font(0.8))
}
