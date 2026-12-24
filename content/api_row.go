package content

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// APIRowOptions mark a deprecated route.
type APIRowOptions struct {
	Deprecated bool
	Label      string
}

var methodInks = map[string]s.Color{"GET": s.Palette.Success, "POST": s.Palette.Accent, "PUT": s.Palette.Warning,
	"PATCH": s.Palette.Warning, "DELETE": s.Palette.Danger}

// APIRow is a method, a path and a description.
func APIRow(method, path, text string, o APIRowOptions) ui.Element {
	def(&o.Label, "Deprecated")
	method = strings.ToUpper(strings.TrimSpace(method))
	if method == "" || !strings.HasPrefix(path, "/") {
		panic(fmt.Sprintf("content: APIRow %q needs a method and a path starting with /", path))
	}
	ink, known := methodInks[method]
	if !known {
		ink = s.Palette.TextMuted
	}
	return card(topped, s.Gap(12), s.Padding(12, 16)).Role(ui.RoleGroup).Children(func() {
		say(method, 0.7, mono, bold, kept, middle, line, rounded(1), s.TextColor(ink), s.Background(ink.Alpha(0.12))).
			BaseStyle(s.Width(64), s.Padding(3, 4))
		ui.Column().BaseStyle(s.Gap(4)).Style(flexible).Children(func() {
			ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
				route := ui.Spans(routeSpans(path)).Style(mono, rem(0.84), flexible)
				if o.Deprecated {
					route.Style(s.Strikethrough(true), s.Opacity(0.7))
					tag(o.Label, s.Palette.Warning, 0.66, 24)
				}
			})
			if text != "" {
				mute(text, 0.8, filled)
			}
		})
	})
}

// routeSpans tints a path's parameters.
func routeSpans(path string) []ui.Span {
	var spans []ui.Span
	for _, seg := range strings.Split(path[1:], "/") {
		ink := s.Palette.Text
		if strings.HasPrefix(seg, "{") || strings.HasPrefix(seg, ":") {
			ink = s.Palette.Accent
		}
		spans = append(spans, ui.Span{Text: "/", Style: muted}, ui.Span{Text: seg, Style: s.Of(s.TextColor(ink), s.FontWeight(600))})
	}
	return spans
}
