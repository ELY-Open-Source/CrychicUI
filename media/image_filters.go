package media

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var filterBase = s.Of(s.Direction(s.Vertical), s.Align(s.Center), s.NoShrink(true), s.Gap(4))

// Filter is a look ImageFilters applies.
type Filter uint8

const (
	Original Filter = iota
	Mono
	Soft
	Warm
	Cool
	Faded
	filterCount
)

// ImageFiltersOptions tune an ImageFilters.
type ImageFiltersOptions struct {
	// Names label the filters in order; English when empty.
	Names []string
	// Height of the preview; zero gives the default.
	Height float32
}

// ImageFilters previews filter presets on a thumbnail strip.
func ImageFilters(label string, image *ui.Bitmap, filter *ui.Signal[Filter], o ImageFiltersOptions) ui.Element {
	picture("ImageFilters", label, image)
	bad := fmt.Sprintf("media: ImageFilters %q needs a known filter and a name for each or none", label)
	if filter == nil || len(o.Names) != 0 && len(o.Names) != int(filterCount) {
		panic(bad)
	}
	needs(func() bool { return filter.Get() < filterCount }, bad)
	if len(o.Names) == 0 {
		o.Names = []string{"Original", "Mono", "Soft", "Warm", "Cool", "Faded"}
	}
	height, rtl := size("ImageFilters", label, o.Height, 56), mirrored()
	root := group(ui.Column(), label).BaseStyle(s.Gap(12)).Style(wide)
	pick := func(f Filter) {
		if f >= filterCount || f == filter.Peek() {
			return
		}
		filter.Set(f)
		root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("ImageFilters", "picked", "filter", int(f))
	}
	return root.Children(func() {
		ui.Box().Style(layers, wide, s.Height(height), s.Radius(kit.Radius(1)), clip).Children(func() {
			ui.DynamicOn(filter.Get, func(f Filter) { look(image, f).Style(cell, fading) })
		})
		strip := ui.Row().Style(wide, s.Gap(kit.Space(2))).FocusGroup(ui.Horizontal)
		sideways(strip, rtl, func() {
			if f := filter.Peek(); f > 0 {
				pick(f - 1)
			}
		}, func() { pick(filter.Peek() + 1) })
		strip.Children(func() {
			for f := range filterCount {
				kit.Press(ui.ButtonBase().BaseStyle(filterBase).Label(o.Names[f])).Checked(func() bool { return filter.Get() == f }).
					OnClick(func() { pick(f) }).Style(quiet, s.Checked(s.TextColor(s.Palette.Accent))).Children(func() {
					ui.Box().BaseStyle(s.Size(64, 64)).Style(s.Radius(kit.Radius(1)), clip).Children(func() { look(image, f) })
					ui.Text(o.Names[f]).Style(single, s.FontSize(kit.Rem(0.75)))
				})
			}
		})
	})
}

// look draws an image in filter f.
func look(image *ui.Bitmap, f Filter) ui.Element {
	return ui.Box().Style(layers, fill).Children(func() {
		img := ui.Image(image).Fit(ui.Cover)
		if f == Mono {
			img.Grayscale(true)
		}
		img.Style(cell, fill)
		var tint s.Color
		switch f {
		case Soft:
			img.Style(s.Blur(kit.Space(0.75)))
		case Warm:
			tint = s.Palette.Warning.Alpha(0.25)
		case Cool:
			tint = s.Palette.Accent.Alpha(0.22)
		case Faded:
			tint = s.Palette.Background.Alpha(0.4)
		}
		if f >= Warm {
			ui.Box().Style(cell, fill, s.Background(tint))
		}
	})
}
