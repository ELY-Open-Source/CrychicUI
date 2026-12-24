package content

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CaptionedImageOptions credit the image; zero Ratio is 3:2.
type CaptionedImageOptions struct {
	Credit string
	Ratio  float32
}

// CaptionedImage is an image with a caption below.
func CaptionedImage(img *ui.Bitmap, caption string, o CaptionedImageOptions) ui.Element {
	if o.Ratio == 0 {
		o.Ratio = 1.5
	}
	if img == nil || blank(caption) || math.IsNaN(float64(o.Ratio)) || o.Ratio < 0.25 || o.Ratio > 4 {
		panic(fmt.Sprintf("content: CaptionedImage %q needs an image, a caption and a ratio of 0.25 to 4", caption))
	}
	root := ui.Column().BaseStyle(s.Gap(8)).Style(filled).Role(ui.RoleImage).Label(caption)
	return root.Children(func() {
		ui.Box().Style(filled, s.AspectRatio(o.Ratio), clipped, rounded(1.5), edged).Children(func() { picture(img) })
		ui.Box().BaseStyle(topped, s.Gap(8)).Style(filled).Children(func() {
			ui.Box().BaseStyle(s.Size(2, s.Px(16))).Style(kept, pill, s.Background(s.Palette.Accent))
			ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
				kit.Arrive(mute(caption, 0.8, filled, s.LineHeight(1.5)), noted, 150*time.Millisecond)
				if o.Credit != "" {
					say(o.Credit, 0.68, fullLine, s.TextColor(s.Palette.TextMuted.Alpha(0.8)))
				}
			})
		})
	})
}
