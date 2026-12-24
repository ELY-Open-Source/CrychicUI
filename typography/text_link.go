package typography

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TextLinkOptions tune a TextLink.
type TextLinkOptions struct {
	// OnOpen runs once the user opened the URL.
	OnOpen func()
}

// TextLink is a link whose underline grows on hover.
func TextLink[V ui.StringValue](label V, url string, o TextLinkOptions) ui.Element {
	need("TextLink", "", "label", label)
	return link(label, url, false, o.OnOpen)
}

// A disabled group does not hover, so neither part moves.
var (
	linkBase  = s.Of(button, s.Gap(4))
	reacting  = ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true})
	underline = s.Of(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0), s.Height(1),
		s.Background(s.Palette.Accent), s.Origin(0, 0.5), s.ScaleX(0), s.GroupHover(s.ScaleX(1)), reacting)
	arrow = s.Of(s.Size(16, 16), s.GroupHover(s.X(2)), reacting)
)

// link builds a text link with an animated underline.
func link[V ui.StringValue](label V, url string, external bool, onOpen func()) ui.Element {
	if ui.Untrack(str(label)) == "" || url == "" {
		panic("typography: link needs a label and URL")
	}
	c := ui.Current()
	root := ui.ButtonBase().BaseStyle(linkBase).Style(hugged, accent).Role(ui.RoleLink)
	kit.OnClick(root, sound.Tap, func() {
		c.OpenURL(url)
		if onOpen != nil {
			onOpen()
		}
	})
	return root.Group().Children(func() {
		ui.Text(label)
		if external {
			ui.Icon(icon.Must("arrow-up-right")).Style(arrow)
		}
		ui.Box().Style(underline)
	})
}
