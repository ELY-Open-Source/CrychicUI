package media

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	scrimBase = s.Of(s.Align(s.Center), s.Justify(s.Center), s.Gap(12), s.Padding(16))
	zooming   = s.Of(snappy, s.GroupHover(s.Scale(1.06)))
)

// GalleryOptions tune a Gallery.
type GalleryOptions struct {
	// Columns per row; zero gives 3.
	Columns int
	// Item names a tile by number; "Photo %d" by default.
	Item               string
	Back, Forth, Close string
}

// Gallery is an image grid; open shows one large.
func Gallery[V ui.ListValue[Photo]](label string, images V, open *ui.Signal[string], o GalleryOptions) ui.Element {
	all := pictures("Gallery", label, images)
	shown := chosen("Gallery", label, all, photoID, open, true)
	if o.Columns < 0 {
		panic(fmt.Sprintf("media: Gallery %q columns must not be negative", label))
	}
	if o.Columns == 0 {
		o.Columns = 3
	}
	def(&o.Item, "Photo %d")
	def(&o.Back, "Previous")
	def(&o.Forth, "Next")
	def(&o.Close, "Close")
	root := columns(label, o.Columns)
	set := func(id string, cue sound.Cue, event string) {
		open.Set(id)
		root.SetChanged()
		sound.Play(cue)
		kit.Log("Gallery", event, "index", place(all(), photoID, id))
	}
	return root.Children(func() {
		ui.For(all, photoID, func(p Photo) {
			index := func() int { return place(all(), photoID, p.ID) }
			name := func() string { return fmt.Sprintf(o.Item, index()+1) }
			tile := kit.Press(ui.ButtonBase().BaseStyle(center).Label(name).Tooltip(name)).Group().OnClick(func() { set(p.ID, sound.Open, "opened") }).
				Style(s.AspectRatio(1), s.Radius(kit.Radius(1)), clip, sunk).Children(func() { shot(p.Image).Style(zooming) })
			kit.Arrive(tile, kit.From{Fade: 1, Y: 8}, time.Duration(ui.Untrack(index))*40*time.Millisecond)
		})
		ui.Show(func() bool { return shown() >= 0 }, func() {
			ui.Overlay(func() { lightbox(label, all, shown, set, o) })
		})
	})
}

// lightbox shows one image over the window, dimmed.
func lightbox(label string, all func() []Photo, shown func() int, set func(id string, cue sound.Cue, event string), o GalleryOptions) {
	c, rtl := ui.Current(), mirrored()
	back, forth := ends(rtl)
	last := func() int { return len(all()) - 1 }
	move := func(by int) {
		if to := shown() + by; to >= 0 && to <= last() {
			set(all()[to].ID, sound.Swipe, "shown")
		}
	}
	prev, next := func() { move(-1) }, func() { move(1) }
	shut := func() { set("", sound.Close, "closed") }
	lit := s.Dynamic(func() s.Attr {
		i := bright(c.Theme())
		return s.Of(s.TextColor(i), s.Background(i.Alpha(0.12)), s.Hover(s.Background(i.Alpha(0.24))))
	})
	arrow := func(name string, icon func() string, off func() bool, fn func()) {
		b := unless(round(name, kit.Space(11), icon), off).Style(lit).OnClick(fn)
		escapes(b, shut)
	}
	scrim := ui.Column().BaseStyle(scrimBase).Style(absolute, s.Insets(0), s.Background(kit.Shade(0.88))).
		Modal().Role(ui.RoleDialog).Label(label)
	scrim.OverlayShortcut(0, ui.KeyEscape, shut)
	flipped := func(ltr, mirrored func()) func() {
		return func() {
			if rtl() {
				mirrored()
			} else {
				ltr()
			}
		}
	}
	scrim.OverlayShortcut(0, ui.KeyLeft, flipped(prev, next)).OverlayShortcut(0, ui.KeyRight, flipped(next, prev))
	kit.Arrive(scrim, kit.From{Fade: 1}, 0).Children(func() {
		ui.Row().Style(wide, s.Justify(s.End)).Children(func() {
			b := round(o.Close, kit.Space(11), fixed("x")).Style(lit).OnClick(shut)
			escapes(b, shut)
		})
		ui.Row().Style(wide, s.Gap(kit.Space(3)), s.Justify(s.Center)).Children(func() {
			arrow(o.Back, back, func() bool { return shown() <= 0 }, prev)
			ui.Box().BaseStyle(s.MaxWidth(560)).Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				at := 0
				kit.Slide(func() int {
					if i := shown(); i >= 0 {
						at = i
					}
					return at
				}, func(i int) {
					held := kept(all, shown, i)
					ui.Box().Style(wide, s.AspectRatio(1.4)).Children(func() {
						ui.Image(func() ui.ImageSource { return held() }).Fit(ui.Contain).Label(fmt.Sprintf(o.Item, i+1)).Style(wide, s.Height(s.Fill))
					})
				})
			})
			arrow(o.Forth, forth, func() bool { return shown() >= last() }, next)
		})
	})
}

// escapes lets one Escape shut, past el's own tooltip.
func escapes(el ui.Element, shut func()) {
	el.OnKey(func(k ui.KeyEvent) bool {
		if k.Key != ui.KeyEscape || k.Mods != 0 || k.Repeat {
			return false
		}
		shut()
		return true
	})
}

// kept is image i, held once another is shown.
func kept(all func() []Photo, shown func() int, i int) func() *ui.Bitmap {
	was := ui.Untrack(all)[i].Image
	return func() *ui.Bitmap {
		if list := all(); shown() == i && i < len(list) {
			was = list[i].Image
		}
		return was
	}
}
