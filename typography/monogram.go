package typography

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	monogramBase = s.Of(s.Align(s.Center), s.Justify(s.Center), s.Size(40, 40))
	monogramInks = [...]s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning}
)

// monogram is what a name turns into.
type monogram struct {
	initials string
	ink      s.Color
}

// monogramOf takes the first letters of two words.
func monogramOf(name string) monogram {
	words := strings.Fields(name)
	var hash uint32
	for _, r := range name {
		hash = hash*31 + uint32(r)
	}
	var initials strings.Builder
	for _, word := range words[:min(len(words), 2)] {
		r, _ := utf8.DecodeRuneInString(word)
		initials.WriteRune(unicode.ToUpper(r))
	}
	return monogram{initials.String(), monogramInks[hash%uint32(len(monogramInks))]}
}

// Monogram is a colored circle of name initials.
func Monogram[V ui.StringValue](name V) ui.Element {
	need("Monogram", "", "name", name)
	read := str(name)
	if strings.TrimSpace(ui.Untrack(read)) == "" {
		panic("typography: Monogram needs a name")
	}
	now := ui.NewMemo(func() monogram { return monogramOf(read()) })
	root := ui.Column().BaseStyle(monogramBase).Style(hugged, bold, s.Radius(999),
		s.Background(func() s.Color { return now.Get().ink.Alpha(0.16) }),
		s.TextColor(func() s.Color { return now.Get().ink }))
	return kit.Arrive(root, kit.From{Scale: 0.5, Fade: 1}, 0).Children(func() {
		ui.Text(func() string { return now.Get().initials })
	})
}
