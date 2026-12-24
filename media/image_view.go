package media

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ImageViewOptions tune an ImageView.
type ImageViewOptions struct {
	// Ratio is width over height; zero gives 4:3.
	Ratio float32
	// Fit is Contain, Cover or FillBox.
	Fit ui.Fit
}

// ImageView fades an image in; nil shows a loading placeholder.
func ImageView(label string, image func() *ui.Bitmap, o ImageViewOptions) ui.Element {
	if label == "" || o.Fit < ui.Contain || o.Fit > ui.FillBox {
		panic(fmt.Sprintf("media: ImageView %q needs a label and a valid fit", label))
	}
	size("ImageView", label, o.Ratio, 0)
	if o.Ratio == 0 {
		o.Ratio = 4.0 / 3
	}
	pic := ui.NewMemo(func() *ui.Bitmap {
		if image == nil {
			return nil
		}
		return image()
	})
	return ui.Box().Style(layers, wide, s.AspectRatio(o.Ratio), s.Radius(kit.Radius(1)), clip, sunk).Role(ui.RoleImage).Label(label).Children(func() {
		ui.Show(func() bool { return pic.Get() != nil }, func() {
			img := ui.Image(func() ui.ImageSource { return pic.Get() }).Fit(o.Fit).Style(cell, fill)
			kit.Arrive(img, kit.From{Fade: 1, Scale: 1.02}, 0)
		}, func() { feedback.Skeleton().Style(cell, fill, s.Radius(0), leaving) })
	})
}
