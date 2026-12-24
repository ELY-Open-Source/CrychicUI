package code

import (
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

var (
	bodyBase = s.Of(down, s.Padding(8, 0))
	lineBase = s.Of(flush, s.Gap(12), s.Padding(0, 12))
	codeText = s.Of(mono, s.LineHeight(1.6), grows)
	numText  = s.Of(mono, s.LineHeight(1.6), fixed, s.TextAlign(s.End), s.TextColor(s.Palette.TextMuted.Alpha(0.7)))
)

// token is a run of one kind, tabs as spaces.
type token struct {
	text string
	kind editor.TokenKind
	// plain runs take the theme's text color.
	plain bool
}

// tokenize cuts lines into the tokens of one language.
func tokenize(lang string, lines []string) [][]token {
	out := make([][]token, len(lines))
	l := editor.LanguageNamed(lang)
	if l == nil || l.Tokenizer == nil {
		for i, line := range lines {
			out[i] = []token{{text: untab(line), plain: true}}
		}
		return out
	}
	state := uint64(0)
	for i, line := range lines {
		var toks []editor.Token
		toks, state = l.Tokenizer.Tokenize(line, state, nil)
		at := 0
		for _, tk := range toks {
			if tk.End > len(line) || tk.End <= at {
				continue
			}
			out[i] = append(out[i], token{text: untab(line[at:tk.End]), kind: tk.Kind})
			at = tk.End
		}
		if at < len(line) {
			out[i] = append(out[i], token{text: untab(line[at:]), plain: true})
		}
	}
	return out
}

// ink is a token's color in an editor theme.
func (k token) ink(th *editor.Theme) s.Color {
	if ink := th.Tokens[k.kind].Color; !k.plain && ink.A != 0 {
		return ink
	}
	return th.Text
}

// codeLine shows tokens in the window theme's colors.
func codeLine(toks []token) ui.Element {
	c := ui.Current()
	return ui.Spans(func() []ui.Span {
		th := editor.DefaultTheme(c.Theme())
		out := make([]ui.Span, len(toks))
		for i, k := range toks {
			out[i] = ui.Span{Text: k.text, Style: s.TextColor(k.ink(th))}
		}
		return out
	}).Style(codeText, font(0.8))
}

// codeBody builds lines; mark styles rows, tail ends them.
func codeBody(lang, code string, numbers bool, mark func(i int, row ui.Element), tail func(i int)) {
	lines := linesOf(code)
	toks := tokenize(lang, lines)
	width := s.Width(kit.Space(2 * float32(len(strconv.Itoa(len(lines))))))
	ui.Column().BaseStyle(bodyBase).Style(fill).Children(func() {
		for i := range lines {
			row := ui.Row().BaseStyle(lineBase).Style(fill)
			if mark != nil {
				mark(i, row)
			}
			row.Children(func() {
				if numbers {
					kit.Numeric(strconv.Itoa(i+1)).Style(numText, font(0.8), width)
				}
				codeLine(toks[i])
				if tail != nil {
					tail(i)
				}
			})
		}
	})
}
