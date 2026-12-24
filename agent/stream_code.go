package agent

import (
	"fmt"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StreamCodeOptions name the copy button.
type StreamCodeOptions struct {
	Copy string
	// OnCopy runs once the code is on the clipboard.
	OnCopy func()
}

var (
	codeLook = s.Of(filled, bordered, s.Background(s.Palette.Surface), s.Overflow(s.Clip))
	codeHead = s.Of(across, s.Gap(8), s.Padding(4, 4, 4, 12))
	codeBody = s.Of(s.Overflow(s.Scroll), s.MaxHeight(320), s.Padding(8, 12))
)

// StreamCode is a code block filling as it streams.
func StreamCode[T ui.StringValue, D ui.BoolValue](lang string, code T, done D, o StreamCodeOptions) ui.Element {
	bad := fmt.Sprintf("agent: StreamCode %q needs a language and code", lang)
	if lang == "" || kit.IsNil(code) {
		panic(bad)
	}
	need(fmt.Sprintf("StreamCode %q", lang), "done", done)
	def(&o.Copy, "Copy")
	whole := filledText(str(code), bad)
	now := reveal(whole.Get, flag(done), 60*time.Millisecond, prefixLines)
	lines := ui.NewMemoFunc(func() []string { return strings.Split(strings.TrimSuffix(now.shown.Get(), "\n"), "\n") }, nil)
	root := ui.Column().Style(codeLook, rounded()).Role(ui.RoleGroup).Label(lang)
	return root.Children(func() {
		ui.Row().BaseStyle(codeHead).Style(filled, s.Background(s.Palette.SurfaceHover)).Children(func() {
			glyph("file-code").Style(muted)
			note(lang, 0.75).Style(bold, restLine)
			button.CopyButton(o.Copy, whole, button.CopyButtonOptions{OnCopy: func() {
				kit.Log("StreamCode", "copied", "lines", strings.Count(strings.TrimSuffix(whole.Peek(), "\n"), "\n")+1)
				if o.OnCopy != nil {
					o.OnCopy()
				}
			}}).Disabled(now.behind)
		})
		// The keyboard scrolls it; nothing inside takes focus.
		view := ui.ScrollView().BaseStyle(codeBody).Style(filled, rounded()).Focusable().FocusRingOffset(-2).Label(lang)
		view.Children(func() {
			ui.For(func() []int {
				places := make([]int, len(lines.Get()))
				for i := range places {
					places[i] = i
				}
				return places
			}, func(i int) int { return i }, func(i int) { codeLine(lines, i, now.streaming) })
		})
	})
}

// codeLine is a numbered line; the last has a caret.
func codeLine(lines *ui.Memo[[]string], i int, streaming *ui.Memo[bool]) {
	row := ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(12)).Style(filled, kept)
	kit.Arrive(row, kit.From{X: -4, Fade: 1}, 0).Children(func() {
		lineNumber(i + 1)
		ui.Text(func() string {
			if all := lines.Get(); i < len(all) {
				return strings.ReplaceAll(all[i], "\t", "    ")
			}
			return ""
		}).Style(mono, rem(0.8), flexible)
		ui.Show(func() bool { return streaming.Get() && i == len(lines.Get())-1 }, func() { caret(0.9, s.Palette.Accent) })
	})
}
