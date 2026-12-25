package overlay

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Photo is one image of a Lightbox.
type Photo struct {
	ID      string
	Image   *ui.Bitmap
	Caption string
}

// LightboxOptions tune a Lightbox.
type LightboxOptions struct {
	Back, Forth, Close string
	// OnChange runs as the user turns to another image.
	OnChange func()
	// OnClose runs as the user closes it.
	OnClose func()
}

// Lightbox shows images over a dark backdrop with arrows.
func Lightbox(label string, photos []Photo, at *ui.Signal[string], open *ui.Signal[bool], o LightboxOptions) {
	bad := fmt.Sprintf("overlay: Lightbox %q needs images, a caption each or none, a shown one and open", label)
	captions := 0
	for _, p := range photos {
		if p.Image == nil {
			panic(fmt.Sprintf("overlay: Lightbox %q images must not be nil", label))
		}
		if p.Caption != "" {
			captions++
		}
	}
	if label == "" || len(photos) == 0 || at == nil || open == nil || captions != 0 && captions != len(photos) {
		panic(bad)
	}
	ids := idsOf(photos, func(p Photo) string { return p.ID })
	identified(fmt.Sprintf("overlay: Lightbox %q", label), ids)
	oneOf(bad, ids, at, false)
	def(&o.Back, "Previous")
	def(&o.Forth, "Next")
	def(&o.Close, "Close")
	c, ink := ui.Current(), lighter()
	p := turning("Lightbox", ids, at, sound.Swipe, o.OnChange)
	shut := closer(open, o.OnClose)
	step := func(by int) func() {
		return func() {
			if i := p.index() + by; valid(i, len(ids)) {
				p.turn(ids[i])
			}
		}
	}
	moved(open.Get, "Lightbox")
	ui.DialogBase(bound(open, o.OnClose), func(back, panel ui.Element) {
		ignoreHeld(panel)
		kit.Arrive(back.Style(s.Background(kit.Shade(0.88))), kit.From{Fade: 1}, 0)
		panel.Label(label).BaseStyle(s.Align(s.Center), s.Justify(s.Center), s.Gap(12), s.Padding(16)).Style(filled, s.Height(s.Fill))
		names, keys := []string{"chevron-left", "chevron-right"}, []ui.Key{ui.KeyLeft, ui.KeyRight}
		if ui.Untrack(c.Direction) == ui.RightToLeft {
			slices.Reverse(names)
			slices.Reverse(keys)
		}
		panel.OverlayShortcut(0, keys[0], step(-1)).OverlayShortcut(0, keys[1], step(1))
		ui.Box().BaseStyle(atEnd).Style(filled).Children(func() { escapes(arrow(o.Close, "x", ink, shut), shut) })
		ui.Box().BaseStyle(line, s.Justify(s.Center), s.Gap(12)).Style(filled).Children(func() {
			var prev, next ui.Element
			// A button that turns off hands its focus on.
			prev = arrow(o.Back, names[0], ink, func() {
				if p.index() == 1 {
					next.Focus()
				}
				step(-1)()
			}).Disabled(func() bool { return p.index() == 0 })
			ui.Box().BaseStyle(s.MaxWidth(560)).Style(growing).Children(func() {
				kit.Slide(p.index, func(i int) {
					ui.Box().Style(filled, s.AspectRatio(1.4)).Children(func() {
						ui.Image(photos[i].Image).Fit(ui.Contain).Style(filled, s.Height(s.Fill))
					})
				}).Style(filled)
			})
			next = arrow(o.Forth, names[1], ink, func() {
				if p.index() == p.last()-1 {
					prev.Focus()
				}
				step(1)()
			}).Disabled(func() bool { return p.index() == p.last() })
			escapes(prev, shut)
			escapes(next, shut)
		})
		if captions > 0 {
			ui.Text(func() string { return photos[p.index()].Caption }).ContentTransition(ui.ContentTransition{}).Style(s.TextColor(ink))
		}
	})
}

// arrow is a round button in ink on dark.
func arrow(name, glyphName string, ink func() s.Color, fn func()) ui.Element {
	return square(name, 44).Style(round, s.Dynamic(func() s.Attr {
		k := ink()
		return s.Of(s.TextColor(k), s.Background(k.Alpha(0.12)), s.Hover(s.Background(k.Alpha(0.24))))
	})).OnClick(fn).Children(func() { glyph(glyphName) })
}
