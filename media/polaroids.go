package media

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	printBase = s.Of(s.Gap(8), s.Padding(8, 8, 20, 8))
	printLook = s.Of(cell, bouncy, s.JustifySelf(s.Center), s.AlignSelf(s.Center), s.Background(s.Palette.Background), edged, paperShadow)
)

// Print is a captioned photo.
type Print struct {
	ID      string
	Image   *ui.Bitmap
	Caption string
}

// PolaroidsOptions tune a Polaroids.
type PolaroidsOptions struct {
	// Size of a photo; zero gives the default.
	Size float32
}

// Polaroids stacks tilted prints; the top one lifts on hover.
func Polaroids[V ui.ListValue[Print]](label string, prints V, o PolaroidsOptions) ui.Element {
	read, id := kit.List[Print](prints), func(p Print) string { return p.ID }
	if label == "" || read == nil || len(ui.Untrack(read)) == 0 {
		panic(fmt.Sprintf("media: Polaroids %q needs a label and images", label))
	}
	all := listed("Polaroids", label, read, id, func(now []Print) {
		for _, p := range now {
			picture("Polaroids", label, p.Image)
		}
	})
	side, rise := size("Polaroids", label, o.Size, 40), kit.Space(-3)
	tilts := [...]float32{-7, 5, -3, 8, -5, 3}
	return group(ui.Box(), label).BaseStyle(s.Columns(s.Tracks(s.Fr(1))), s.Padding(24)).Children(func() {
		ui.For(all, id, func(p Print) {
			index, over := func() int { return place(all(), id, p.ID) }, ui.NewSignal(false)
			card := ui.Column().BaseStyle(printBase).OnHover(over.Set).Style(printLook, s.Pose(func() s.Transform {
				i := index()
				if i == len(all())-1 && over.Get() {
					return s.Transform{Y: rise(), Scale: 1.04}
				}
				return s.Transform{Rotate: tilts[max(0, i)%len(tilts)]}
			}))
			kit.Arrive(card, kit.From{Fade: 1, Y: 16}, time.Duration(ui.Untrack(index))*60*time.Millisecond).Children(func() {
				ui.Image(p.Image).Fit(ui.Cover).Style(s.Size(side))
				kit.Muted(p.Caption).Style(single, s.FontSize(kit.Rem(0.8)))
			})
		})
	})
}
