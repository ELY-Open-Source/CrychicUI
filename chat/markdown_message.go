package chat

import (
	"strings"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

// MarkdownMessageOptions tune a MarkdownMessage.
type MarkdownMessageOptions struct {
	// OnRoute runs as the user follows an app path.
	OnRoute func(path string)
}

var (
	fenceLook = s.Of(s.AlignSelf(s.Stretch), bordered, s.Background(s.Palette.Background), s.Overflow(s.Clip))
	fenceBase = s.Of(across, s.Padding(4, 8))
	quietCopy = s.Of(muted, s.BorderWidth(0), s.Background(s.Transparent))
)

// MarkdownMessage is a bubble rendered with ui/markdown.
func MarkdownMessage(m func() Message, o MarkdownMessageOptions) ui.Element {
	now := message("MarkdownMessage", m)
	c := ui.Current()
	root := surfaced(shellBase, s.Of(theirLook, s.When(func() bool { return now.Get().Mine }, s.AlignSelf(s.End))))
	opened := func(what string) {
		sound.Play(sound.Open)
		kit.Log("MarkdownMessage", what)
	}
	look := &markdown.Options{CodeBlock: fence, OnLink: func(url string) bool {
		switch {
		case strings.HasPrefix(url, "#"):
			opened("anchor")
			// The view scrolls to the heading itself.
			return false
		case ui.SafeToOpen(url):
			c.OpenURL(url)
			opened("link")
		case o.OnRoute != nil && isPath(url):
			o.OnRoute(url)
			opened("route")
		}
		return true
	}}
	return kit.Arrive(root, rising, 0).Children(func() {
		markdown.View(func() string { return now.Get().Text }, look)
	})
}

// isPath reports whether url stays inside the app.
func isPath(url string) bool {
	if strings.ContainsAny(url, "\\\x00") || strings.HasPrefix(url, "//") {
		return false
	}
	i := strings.IndexAny(url, ":/?#")
	return i < 0 || url[i] != ':'
}

// fence is a code block with its language and copy.
func fence(b *markdown.CodeBlockView) {
	ui.Column().Style(fenceLook, rounded()).Role(ui.RoleGroup).Label(b.Language).Direction(ui.LeftToRight).Children(func() {
		ui.Box().BaseStyle(fenceBase).Style(filled).Children(func() {
			note(b.Language, 0.8).Style(flexible)
			button.CopyButton("Copy", b.Code, button.CopyButtonOptions{OnCopy: func() {
				kit.Log("MarkdownMessage", "copied", "runes", utf8.RuneCountInString(b.Code()))
			}}).Style(quietCopy, rem(0.8), s.PaddingX(kit.Space(1.5)), s.PaddingY(kit.Space(0.5)))
		})
		b.Body()
	})
}
