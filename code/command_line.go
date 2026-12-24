package code

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Command is one ran command and its output.
type Command struct {
	Text, Output string
}

// CommandLineOptions tune a CommandLine.
type CommandLineOptions struct {
	// Height of the output; zero gives the default.
	Height      float32
	Prompt      string
	Placeholder string
	Run         string
}

// numbered is an append-only item and its place.
type numbered[T any] struct {
	at   int
	item T
}

func number[T any](read func() []T) func() []numbered[T] {
	return func() []numbered[T] {
		now := read()
		out := make([]numbered[T], len(now))
		for i, it := range now {
			out[i] = numbered[T]{i, it}
		}
		return out
	}
}

func placeOf[T any](n numbered[T]) int { return n.at }

var (
	entryBase  = s.Of(down, s.Gap(2), s.Padding(2, 12))
	entryLine  = s.Of(flush, s.Gap(6))
	promptBase = s.Of(across, s.Gap(8), s.Padding(8, 12))
	promptEdge = s.Of(s.BorderWidth(1, 0, 0, 0), fgFaint)
	dimmed     = s.Opacity(0.5)
)

// CommandLine is a prompt input with history and output rows.
func CommandLine[V ui.ListValue[Command]](label string, history V, draft *ui.Signal[string], onRun func(cmd string), o CommandLineOptions) ui.Element {
	if label == "" || draft == nil || onRun == nil {
		panic(fmt.Sprintf("code: CommandLine %q needs a label, a draft and a run func", label))
	}
	read := kit.List[Command](history)
	if read == nil {
		read = func() []Command { return nil }
	}
	items := func() []Command {
		now := read()
		for _, k := range now {
			if k.Text == "" {
				panic(fmt.Sprintf("code: CommandLine %q history needs commands", label))
			}
		}
		return now
	}
	ui.Untrack(items)
	def(&o.Prompt, "$")
	def(&o.Placeholder, "Run a command")
	def(&o.Run, "Run")
	height := size("CommandLine", o.Height, 48)
	root := ui.Column().Style(termCard, rounded()).Role(ui.RoleGroup).Label(label)
	recall := -1
	run := func(text string) {
		recall = -1
		onRun(text)
		root.SetChanged()
		sound.Play(sound.Send)
		kit.Log("CommandLine", "ran", "runes", utf8.RuneCountInString(text))
	}
	recalled := func(k ui.TextKey, text string) {
		k.SetText(text)
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("CommandLine", "recalled")
	}
	return root.Children(func() {
		termChrome(label)
		ui.Show(func() bool { return len(items()) > 0 }, func() {
			historyView(label, height, func() {
				arrive := kit.Stagger()
				ui.For(number(items), placeOf[Command], func(n numbered[Command]) {
					arrive(ui.Column().BaseStyle(entryBase).Style(fill)).Children(func() {
						lines := []string{o.Prompt + " " + n.item.Text}
						if n.item.Output != "" {
							lines = append(lines, linesOf(n.item.Output)...)
						}
						for _, line := range lines {
							ui.Row().BaseStyle(entryLine).Style(fill).Children(func() { termLine(o.Prompt, line) })
						}
					})
				})
			})
		})
		ui.Row().BaseStyle(promptBase).Style(fill, promptEdge).Children(func() {
			ui.Text(o.Prompt).Style(termBold, font(0.85))
			in := ui.TextInput(draft).Placeholder(o.Placeholder).OnTextKey(func(k ui.TextKey) bool {
				old := ui.Untrack(items)
				recall = min(recall, len(old)-1)
				switch {
				case k.Key == ui.KeyEnter && k.Mods == 0:
					if text := strings.TrimSpace(k.Text()); text != "" {
						k.SetText("")
						run(text)
					}
					return true
				case k.Key == ui.KeyUp && k.Mods == 0 && len(old) > 0:
					if recall < len(old)-1 {
						recall++
						recalled(k, old[len(old)-1-recall].Text)
					}
					return true
				case k.Key == ui.KeyDown && k.Mods == 0:
					if recall > 0 {
						recall--
						recalled(k, old[len(old)-1-recall].Text)
					} else if recall == 0 {
						recall = -1
						recalled(k, "")
					}
					return true
				}
				return false
			})
			in.Label(o.Placeholder).Style(mono, s.Grow(1), font(0.85)).OnChange(func() { root.SetChanged() })
			sendButton(o.Run, "play", 16, draft, in.Element, run)
		})
	})
}

// historyView scrolls earlier entries under a height.
func historyView(label string, height func() float32, rows func()) {
	ui.ScrollView().Style(fill, s.MaxHeight(height), s.PaddingY(kit.Space(2))).Focusable().FocusRingOffset(-2).Label(label).Children(rows)
}

// sendButton hands the trimmed draft to send and clears it.
func sendButton(label, glyph string, px float32, draft *ui.Signal[string], in ui.Element, send func(text string)) {
	blank := func() bool { return strings.TrimSpace(draft.Get()) == "" }
	b := kit.Press(ui.ButtonBase().Label(label).Tooltip(label)).BaseStyle(smallRound).Style(pill, primary).Disabled(blank)
	b.OnClick(func() {
		text := strings.TrimSpace(draft.Peek())
		if text == "" {
			return
		}
		draft.Set("")
		send(text)
		// The button turns off under its focus.
		if b.Focused() && strings.TrimSpace(draft.Peek()) == "" {
			in.Focus()
		}
	}).Children(func() { ui.Icon(svg(glyph)).Style(square(px)) })
}
