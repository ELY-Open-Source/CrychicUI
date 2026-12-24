package code

import (
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	snippetHead = s.Of(across, s.Gap(8))
	snippetBox  = s.Of(across, s.Padding(0, 4, 0, 0))
)

// SnippetOptions add a description and name the copy button.
type SnippetOptions struct {
	Description string
	Copy        string
	// OnCopy runs once the code is on the clipboard.
	OnCopy func()
}

// Snippet is short code with a title and copy.
func Snippet[T, C ui.StringValue](title T, lang string, code C, o SnippetOptions) ui.Element {
	const bad = "code: Snippet needs a title and code"
	if kit.IsNil(title) || kit.IsNil(code) {
		panic(bad)
	}
	needed := func(read func() string) func() string {
		return func() string {
			now := read()
			if now == "" {
				panic(bad)
			}
			return now
		}
	}
	name, src := needed(words(title)), needed(words(code))
	ui.Untrack(name)
	ui.Untrack(src)
	def(&o.Copy, "Copy")
	root := kit.Card().Style(fill, s.Gap(kit.Space(2)), s.Padding(kit.Space(3))).Role(ui.RoleGroup).Label(name)
	return kit.Arrive(root, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
		ui.Row().BaseStyle(snippetHead).Style(fill).Children(func() {
			ui.Icon(icon.Must("square-terminal")).Style(square(16), s.TextColor(s.Palette.Accent))
			ui.Text(name).Style(bold, grows, single)
			if lang != "" {
				langChip(always(lang))
			}
		})
		if o.Description != "" {
			kit.Muted(o.Description).Style(font(0.85))
		}
		ui.Row().BaseStyle(snippetBox).Style(fill, rounded(), s.Background(s.Palette.Surface), framed).Children(func() {
			ui.Column().Style(grows).Children(func() {
				ui.DynamicOn(src, func(now string) { codeBody(lang, now, false, nil, nil) })
			})
			button.CopyButton(o.Copy, src, copied(o.OnCopy, func() {
				root.SetChanged()
				kit.Log("Snippet", "copied", "runes", utf8.RuneCountInString(ui.Untrack(src)))
			}))
		})
	})
}
