package media

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PhotoGridOptions tune a PhotoGrid.
type PhotoGridOptions struct {
	// Columns per row; zero gives 3.
	Columns int
}

// PhotoGrid lays out mixed sizes; tiles lift.
func PhotoGrid[V ui.ListValue[Photo]](label string, images V, o PhotoGridOptions) ui.Element {
	all := pictures("PhotoGrid", label, images)
	if o.Columns < 0 {
		panic(fmt.Sprintf("media: PhotoGrid %q columns must not be negative", label))
	}
	if o.Columns == 0 {
		o.Columns = 3
	}
	return columns(label, o.Columns).Children(func() {
		ui.For(all, photoID, func(p Photo) {
			index := func() int { return place(all(), photoID, p.ID) }
			span := func() int {
				if o.Columns > 1 && index()%6 == 0 {
					return 2
				}
				return 1
			}
			tile := ui.Box().Style(s.AspectRatio(1), s.Radius(kit.Radius(1)), clip, sunk, s.ColumnSpan(span), s.RowSpan(span),
				snappy, s.Hover(s.Y(-4), s.Scale(1.02)))
			kit.Arrive(tile, kit.From{Fade: 1, Scale: 0.96}, time.Duration(ui.Untrack(index))*40*time.Millisecond).
				Children(func() { shot(p.Image) })
		})
	})
}
