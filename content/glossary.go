package content

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Term is a word and its meaning.
type Term struct{ ID, Word, Meaning string }

// GlossaryOptions title the glossary.
type GlossaryOptions struct{ Title string }

var letterLook = s.Of(bold, accented, middle, s.Background(s.Palette.Accent.Alpha(0.1)))

// Glossary lists terms under their first letter.
func Glossary(terms []Term, o GlossaryOptions) ui.Element {
	def(&o.Title, "Glossary")
	for _, tm := range terms {
		if blank(tm.Meaning) {
			panic(fmt.Sprintf("content: Glossary term %q needs a meaning", tm.Word))
		}
	}
	distinct("Glossary", terms, func(tm Term) string { return tm.Word }, func(tm Term) string { return tm.ID })
	if len(terms) == 0 {
		panic(fmt.Sprintf("content: Glossary %q needs terms", o.Title))
	}
	sorted := slices.Clone(terms)
	// Letter first keeps groups in letter order.
	slices.SortStableFunc(sorted, func(a, b Term) int {
		if x, y := letter(a.Word), letter(b.Word); x != y {
			return strings.Compare(x, y)
		}
		return strings.Compare(strings.ToLower(a.Word), strings.ToLower(b.Word))
	})
	letters := slices.Compact(column(sorted, func(tm Term) string { return letter(tm.Word) }))
	return card(s.Gap(16), s.Padding(20)).Role(ui.RoleList).Children(func() {
		head("book-open", o.Title, nil, s.Gap(10))
		ui.Box().BaseStyle(across, wraps, s.Gap(4)).Style(filled).Children(func() {
			for _, l := range letters {
				say(l, 0.72, letterLook, rounded(1)).BaseStyle(s.Width(24), s.Padding(2, 0))
			}
		})
		ui.Column().BaseStyle(s.Gap(16)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			for _, l := range letters {
				arrive(ui.Box().BaseStyle(topped, s.Gap(16)).Style(filled)).Children(func() {
					say(l, 1.3, bold, accented, kept).BaseStyle(s.Width(28))
					ui.Column().BaseStyle(s.Gap(12)).Style(flexible).Children(func() {
						for _, tm := range sorted {
							if letter(tm.Word) != l {
								continue
							}
							ui.Column().BaseStyle(s.Gap(2)).Style(filled).Role(ui.RoleListItem).Children(func() {
								say(tm.Word, 0.88, bold, filled)
								mute(tm.Meaning, 0.8, filled, s.LineHeight(1.5))
							})
						}
					})
				})
			}
		})
	})
}

// letter is a word's group: its first letter, or "#".
func letter(word string) string {
	if r, _ := utf8.DecodeRuneInString(strings.TrimSpace(word)); unicode.IsLetter(r) {
		return string(unicode.ToUpper(r))
	}
	return "#"
}
