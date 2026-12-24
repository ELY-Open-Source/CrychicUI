package media

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	badgeBase = s.Of(line, s.Gap(4), s.Padding(2, 8), s.Margin(8))
	badgeLook = s.Of(cell, s.AlignSelf(s.Start), s.JustifySelf(s.Start), pill, s.Background(kit.Shade(0.6)))
	ringLook  = s.Of(s.BorderColor(s.Palette.Accent.Alpha(0)), s.Checked(s.BorderColor(s.Palette.Accent)))
)

// MediaItem is a photo, or a clip with Length.
type MediaItem struct {
	ID, Name string
	Image    *ui.Bitmap
	Length   time.Duration
}

// MediaGridOptions tune a MediaGrid.
type MediaGridOptions struct {
	// Columns per row; zero gives 3.
	Columns int
	// Photo and Clip name the badges.
	Photo, Clip string
}

// MediaGrid shows photos and clips with type badges.
func MediaGrid[V ui.ListValue[MediaItem]](label string, items V, picked *ui.Signal[string], o MediaGridOptions) ui.Element {
	read, id := kit.List[MediaItem](items), func(m MediaItem) string { return m.ID }
	if label == "" || read == nil || len(ui.Untrack(read)) == 0 || o.Columns < 0 {
		panic(fmt.Sprintf("media: MediaGrid %q needs a label, items and columns not negative", label))
	}
	all := listed("MediaGrid", label, read, id, func(now []MediaItem) {
		for i, it := range now {
			if it.Name == "" || it.Image == nil || it.Length < 0 || slices.IndexFunc(now, func(m MediaItem) bool { return m.Name == it.Name }) != i {
				panic(fmt.Sprintf("media: MediaGrid %q items need distinct names, images and lengths not negative", label))
			}
		}
	})
	chosen("MediaGrid", label, all, id, picked, true)
	if o.Columns == 0 {
		o.Columns = 3
	}
	def(&o.Photo, "Photo")
	def(&o.Clip, "Video")
	root := columns(label, o.Columns)
	return root.Children(func() {
		ui.For(all, id, func(it MediaItem) {
			index := func() int { return place(all(), id, it.ID) }
			kind, icon, note := o.Photo, "image", o.Photo
			if it.Length > 0 {
				kind, icon, note = o.Clip, "video", clock(it.Length)
			}
			tile := kit.Press(ui.ButtonBase().BaseStyle(center).Label(it.Name+", "+kind).Tooltip(it.Name)).Group().
				Checked(func() bool { return picked.Get() == it.ID }).
				Style(s.AspectRatio(1), s.Radius(kit.Radius(1)), clip, sunk, s.BorderWidth(kit.Space(0.5)), ringLook)
			tile.OnClick(func() {
				if picked.Peek() == it.ID {
					return
				}
				picked.Set(it.ID)
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("MediaGrid", "picked", "index", index())
			})
			kit.Arrive(tile, kit.From{Fade: 1, Y: 8}, time.Duration(ui.Untrack(index))*40*time.Millisecond).Children(func() {
				ui.Box().Style(layers, fill).Children(func() {
					shot(it.Image).Style(cell, zooming)
					ui.Box().BaseStyle(badgeBase).Style(badgeLook, s.TextColor(ink())).Children(func() {
						glyph(icon)
						kit.Numeric(note).Style(s.FontSize(kit.Rem(0.75)))
					})
				})
			})
		})
	})
}
