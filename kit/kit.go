// Package kit holds helpers three or more components share.
package kit

import (
	"fmt"
	"log/slog"

	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Space follows n units of the theme's spacing.
func Space(n float32) func() float32 {
	c := ui.Current()
	return func() float32 { return c.Theme().Space(n) }
}

// Rem follows n times the theme's font size.
func Rem(n float32) func() float32 {
	c := ui.Current()
	return func() float32 { return c.Theme().Rem(n) }
}

// Radius follows n times the theme's corner radius.
func Radius(n float32) func() float32 {
	c := ui.Current()
	return func() float32 { return c.Theme().Radius * n }
}

// OnClick handles e's click: it plays cue, then runs fn.
func OnClick(e ui.Element, cue sound.Cue, fn func()) ui.Element {
	needLive(e, "kit: OnClick requires live e element")
	if cue > sound.Drum {
		panic(fmt.Sprintf("kit: OnClick unknown cue %v (0 to 16)", uint8(cue)))
	}
	if fn == nil {
		panic("kit: OnClick requires non-nil fn")
	}
	return e.OnClick(func() {
		sound.Play(cue)
		fn()
	})
}

// OnChange plays cue as the user edits e.
func OnChange(e ui.Element, cue sound.Cue) ui.Element {
	needLive(e, "kit: OnChange requires live e element")
	if cue > sound.Drum {
		panic(fmt.Sprintf("kit: OnChange unknown cue %v (0 to 16)", uint8(cue)))
	}
	return e.OnChange(func() { sound.Play(cue) })
}

// Card returns the shared card surface.
func Card() ui.Element {
	return ui.Column().Style(s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Radius(Radius(1)), s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: Shade(0.06)}))
}

// Inside clips fn to its box rounded by radius.
func Inside(radius float32, fn func(p *ui.Painter, r ui.Rect)) func(p *ui.Painter, r ui.Rect) {
	if !(radius >= 0) {
		panic(fmt.Sprintf("kit: Inside invalid radius %v (>=0)", radius))
	}
	if fn == nil {
		panic("kit: Inside requires non-nil fn")
	}
	return func(p *ui.Painter, r ui.Rect) { p.Clip(r, min(radius, r.W/2, r.H/2), func() { fn(p, r) }) }
}

// Shade is black at alpha a, for shadows.
func Shade(a float32) s.Color { return s.RGBA(0, 0, 0, a) }

// Muted returns secondary text.
func Muted[V ui.StringValue](text V) ui.Element {
	if IsNil(text) {
		panic("kit: Muted requires non-nil text")
	}
	return ui.Text(text).Style(s.TextColor(s.Palette.TextMuted))
}

// Numeric returns text whose digits roll on change.
func Numeric[V ui.StringValue](text V) ui.Element {
	if IsNil(text) {
		panic("kit: Numeric requires non-nil text")
	}
	return ui.Text(text).ContentTransition(ui.ContentTransition{Numeric: true})
}

// Log records a component state change at debug level.
func Log(component, event string, args ...any) {
	slog.Debug("crychic: "+component+" "+event, args...)
}
