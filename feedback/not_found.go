package feedback

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NotFoundOptions tune a NotFound.
type NotFoundOptions struct {
	// Code, Title, Text and Home default to English 404 copy.
	Code, Title, Text, Home string
}

// NotFound is a code, message and home action rising in.
func NotFound(onHome func(), o NotFoundOptions) ui.Element {
	def(&o.Code, "404")
	def(&o.Title, "Page not found")
	def(&o.Text, "The page you asked for is not here.")
	def(&o.Home, "Go home")
	needed("NotFound", o.Title, "onHome", onHome)
	root := stage(o.Title, o.Text, action("NotFound", "home", o.Home, true, onHome), func() {
		code := ui.Text(o.Code).Style(s.FontSize(kit.Rem(4)), bold, s.TextColor(s.Palette.Accent.Alpha(0.85)))
		kit.Arrive(code, kit.From{Scale: 0.8, Fade: 1}, 0)
	})
	return root.Style(s.MaxWidth(s.Auto))
}
