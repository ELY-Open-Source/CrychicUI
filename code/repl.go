package code

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// REPLLine is one evaluated input and its result.
type REPLLine struct {
	In, Out string
	Err     bool
}

// REPLOptions are the copy knobs of REPL.
type REPLOptions struct {
	Placeholder, Run string
	FormatError      func(err error) string
	// Height caps the history; zero gives the default.
	Height float32
}

// REPL evaluates arithmetic in a terminal with history; cue Send.
func REPL(label string, history *ui.Signal[[]REPLLine], draft *ui.Signal[string], o REPLOptions) ui.Element {
	if label == "" || history == nil || draft == nil {
		panic(fmt.Sprintf("code: REPL %q needs a label and bound values", label))
	}
	def(&o.Placeholder, "1 + 2 * 3")
	def(&o.Run, "Run")
	if o.FormatError == nil {
		o.FormatError = func(err error) string { return "error: " + err.Error() }
	}
	height := size("REPL", o.Height, 40)
	root := ui.Column().Style(termCard, rounded()).Role(ui.RoleGroup).Label(label)
	run := func(src string) {
		line := REPLLine{In: src}
		if v, err := eval(src); err != nil {
			line.Out, line.Err = o.FormatError(err), true
		} else {
			line.Out = evalText(v)
		}
		history.Set(append(slices.Clone(history.Peek()), line))
		root.SetChanged()
		sound.Play(sound.Send)
		kit.Log("REPL", "ran", "runes", utf8.RuneCountInString(src), "error", line.Err)
	}
	return root.Children(func() {
		termChrome(label)
		historyView(label, height, func() {
			arrive := kit.Stagger()
			ui.For(number(history.Get), placeOf[REPLLine], func(n numbered[REPLLine]) {
				arrive(ui.Column().BaseStyle(entryBase).Style(fill)).Children(func() {
					ink := s.Palette.Success
					if n.item.Err {
						ink = s.Palette.Danger
					}
					ui.Text("> "+n.item.In).Style(mono, s.TextColor(s.Palette.InverseText.Alpha(0.7)), font(0.8))
					ui.Text("= "+n.item.Out).Style(mono, bold, s.TextColor(ink), font(0.8))
				})
			})
		})
		ui.Row().BaseStyle(promptBase).Style(fill, promptEdge).Children(func() {
			ui.Text("›").Style(mono, bold, s.TextColor(s.Palette.Accent), font(0.95))
			in := ui.TextInput(draft).Placeholder(o.Placeholder).OnTextKey(func(k ui.TextKey) bool {
				if k.Key != ui.KeyEnter {
					return false
				}
				src := strings.TrimSpace(k.Text())
				k.SetText("")
				if src != "" {
					run(src)
				}
				return true
			})
			in.Label(o.Placeholder).Style(mono, s.Grow(1), font(0.85)).OnChange(func() { root.SetChanged() })
			sendButton(o.Run, "corner-down-left", 14, draft, in.Element, run)
		})
	})
}
