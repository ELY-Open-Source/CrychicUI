package code

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RegexTesterOptions are the copy knobs of RegexTester.
type RegexTesterOptions struct {
	Pattern, Text, Empty, Invalid string
	// Matches words the count; At a match's bounds, "%d" each.
	Matches, At string
	FormatError func(err error) string
}

// found is one scan: text, matches or error.
type found struct {
	text string
	at   [][]int
	err  error
}

var (
	patternRow  = s.Of(across, s.Gap(4))
	previewBase = s.Of(down, s.Padding(8))
	matchList   = s.Of(down, s.Gap(2))
	matchRow    = s.Of(across, s.Gap(8), s.Padding(3, 4))
	matchPad    = s.Padding(0, 6)
	hitLook     = s.Of(s.Background(s.Palette.Accent.Alpha(0.25)), s.Radius(2))
)

// RegexTester marks and lists a pattern's matches in a text.
func RegexTester(label string, pattern, text *ui.Signal[string], o RegexTesterOptions) ui.Element {
	if label == "" || pattern == nil || text == nil {
		panic(fmt.Sprintf("code: RegexTester %q needs a label and bound fields", label))
	}
	def(&o.Pattern, "Pattern")
	def(&o.Text, "Text")
	def(&o.Empty, "Type some text")
	def(&o.Invalid, "Invalid")
	def(&o.Matches, "%d matches")
	def(&o.At, "%d–%d")
	if o.FormatError == nil {
		o.FormatError = func(err error) string { return "bad pattern: " + err.Error() }
	}
	scan := ui.NewMemoFunc(func() found {
		f := found{text: text.Get()}
		re, err := regexp.Compile(pattern.Get())
		if err != nil {
			f.err = err
			return f
		}
		f.at = re.FindAllStringIndex(f.text, -1)
		return f
	}, func(a, b found) bool { return false })
	valid := func() bool { return scan.Get().err == nil }
	root := kit.Card().Style(fill).Role(ui.RoleGroup).Label(label)
	change := func() { edited(root, "RegexTester") }
	return root.Children(func() {
		kit.CardHead("regex", label, func() {
			ui.Show(valid, func() {
				kit.Chip(func() string { return fmt.Sprintf(o.Matches, len(scan.Get().at)) }, s.Palette.Accent)
			}, func() { kit.Chip(o.Invalid, s.Palette.Danger) })
		})
		ui.Column().BaseStyle(toolBody).Style(fill).Children(func() {
			captioned(o.Pattern, func() {
				ui.Row().BaseStyle(patternRow).Style(fill).Children(func() {
					kit.Muted("/").Style(mono, font(0.9))
					ui.TextInput(pattern).Label(o.Pattern).Style(mono, s.Grow(1)).OnChange(change)
					kit.Muted("/g").Style(mono, font(0.9))
				})
			})
			captioned(o.Text, func() {
				ui.TextArea(text).Lines(2, 6).Label(o.Text).Style(mono, fill).OnChange(change)
			})
			ui.Show(valid, func() {
				regexPreview(scan.Get, o.Empty)
				ui.Show(func() bool { return len(scan.Get().at) > 0 }, func() { matchRows(scan.Get, label, o.At) })
			}, func() {
				ui.Text(func() string {
					if err := scan.Get().err; err != nil {
						return o.FormatError(err)
					}
					return ""
				}).BaseStyle(s.Padding(8)).Style(rounded(), dangerWash, s.TextColor(s.Palette.Danger), font(0.85))
			})
		})
	})
}

// upTo counts from 0 to n-1, as row keys.
func upTo(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

func index(i int) int { return i }

// matchRows lists each match with its bounds.
func matchRows(scan func() found, label, bounds string) {
	ui.ScrollView().Style(fill, s.MaxHeight(kit.Space(40))).Focusable().Label(label).Children(func() {
		ui.Column().BaseStyle(matchList).Style(fill).Children(func() {
			arrive := kit.Stagger()
			ui.For(func() []int { return upTo(len(scan().at)) }, index, func(i int) {
				at := func() (text string, lo, hi int) {
					f := scan()
					if i >= len(f.at) {
						return "", 0, 0
					}
					return f.text, f.at[i][0], f.at[i][1]
				}
				arrive(ui.Row().BaseStyle(matchRow).Style(fill)).Children(func() {
					kit.Numeric("#"+strconv.Itoa(i+1)).Style(muted, fixed, s.Width(kit.Space(7)), font(0.75))
					ui.Text(func() string {
						text, lo, hi := at()
						return strings.ReplaceAll(text[lo:hi], "\n", "⏎")
					}).BaseStyle(matchPad).Style(mono, rounded(), accentTint, single, s.Shrink(1), s.MinWidth(0), font(0.8))
					ui.Box().Style(s.Grow(1))
					kit.Numeric(func() string { _, lo, hi := at(); return fmt.Sprintf(bounds, lo, hi) }).Style(mono, muted, fixed, font(0.7))
				})
			})
		})
	})
}

// regexPreview shows text by line with the matches marked.
func regexPreview(scan func() found, empty string) {
	ui.Column().BaseStyle(previewBase).Style(boxed, rounded()).Children(func() {
		ui.Show(func() bool { return scan().text == "" }, func() { kit.Muted(empty).Style(font(0.85)) })
		ui.For(func() []int { return upTo(strings.Count(scan().text, "\n") + 1) }, index, func(i int) {
			ui.Spans(func() []ui.Span { return markedLine(scan(), i) }).Style(mono, fill, s.LineHeight(1.5), font(0.85))
		})
	})
}

// markedLine is line i of a scan's text as spans.
func markedLine(f found, i int) []ui.Span {
	start := 0
	for range i {
		n := strings.IndexByte(f.text[start:], '\n')
		if n < 0 {
			return []ui.Span{{Text: " "}}
		}
		start += n + 1
	}
	end := len(f.text)
	if n := strings.IndexByte(f.text[start:], '\n'); n >= 0 {
		end = start + n
	}
	var spans []ui.Span
	pos := start
	for _, m := range f.at {
		if m[1] <= start {
			continue
		}
		if m[0] >= end {
			break
		}
		lo, hi := max(m[0], start), min(m[1], end)
		if lo > pos {
			spans = append(spans, ui.Span{Text: f.text[pos:lo]})
		}
		spans = append(spans, ui.Span{Text: f.text[lo:hi], Style: hitLook})
		pos = hi
	}
	if pos < end {
		spans = append(spans, ui.Span{Text: f.text[pos:end]})
	}
	if len(spans) == 0 {
		spans = append(spans, ui.Span{Text: " "})
	}
	return spans
}
