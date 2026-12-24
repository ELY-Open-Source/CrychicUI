package desktop

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TerminalWindowOptions set the prompt that marks typed lines.
type TerminalWindowOptions struct{ Prompt string }

var (
	screenLook  = s.Of(filled, s.Overflow(s.Scroll), s.Background(s.Palette.Text))
	linesBase   = s.Of(s.Gap(2), s.Padding(12, 16))
	promptSpan  = s.Of(s.TextColor(s.Palette.Success), bold)
	commandSpan = s.Of(s.TextColor(s.Palette.Background), s.FontWeight(s.Semibold))
	outputSpan  = s.TextColor(s.Palette.Background.Alpha(0.72))
)

// TerminalWindow is a terminal window with a blinking caret.
func TerminalWindow[T ui.StringValue, V ui.ListValue[string]](title T, output V, o TerminalWindowOptions) ui.Element {
	def(&o.Prompt, "$")
	name := words(title)
	if blank(ui.Untrack(name)) {
		panic("desktop: TerminalWindow needs a title")
	}
	read := listed("TerminalWindow", "lines", output, func([]string) {})
	return window().Role(ui.RoleGroup).Label(name).Children(func() {
		titleBar(name, always(true))
		screen := ui.ScrollView().BaseStyle(s.MaxHeight(256)).Style(screenLook).Focusable().FocusRingOffset(-2).Label(name)
		screen.Children(func() {
			ui.Column().BaseStyle(linesBase).Style(filled).Children(func() {
				lines(read, func(line func() string) {
					ui.Spans(func() []ui.Span {
						if cmd, ok := strings.CutPrefix(line(), o.Prompt+" "); ok {
							return []ui.Span{{Text: o.Prompt + " ", Style: promptSpan}, {Text: cmd, Style: commandSpan}}
						}
						return []ui.Span{{Text: line(), Style: outputSpan}}
					}).Style(mono, rem(0.78), s.LineHeight(1.5), filled)
				})
				ui.Row().BaseStyle(across, s.Gap(6)).Children(func() {
					ui.Text(o.Prompt).Style(mono, rem(0.78), promptSpan)
					blink := ui.Loop(1100*time.Millisecond, ui.Linear)
					lit := ui.NewMemo(func() bool { return blink.Get() < 0.5 })
					ui.Box().BaseStyle(size(2, 4)).Style(s.Background(s.Palette.Background.Alpha(0)),
						s.When(lit, s.Background(s.Palette.Background)))
				})
			})
		})
	})
}
