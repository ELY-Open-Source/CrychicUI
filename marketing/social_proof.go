package marketing

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Face is one customer avatar.
type Face struct {
	ID, Name string
	Photo    *ui.Bitmap
}

// SocialProofOptions: Text takes the count, zero Rating hides stars.
type SocialProofOptions struct {
	Text   string
	Rating float64
}

// SocialProof is overlapping avatars and a loved-by count.
func SocialProof(faces []Face, count func() int, o SocialProofOptions) ui.Element {
	def(&o.Text, "Loved by %s studios")
	read := orZero(count)
	total := ui.NewMemo(func() int {
		n := read()
		if len(faces) == 0 || len(faces) > 8 || n < len(faces) || !(o.Rating >= 0 && o.Rating <= 5) {
			panic(fmt.Sprintf("marketing: SocialProof needs 1 to 8 faces, a count of at least %d and a rating of 0 to 5", len(faces)))
		}
		return n
	})
	distinct("SocialProof", o.Text, faces, func(f Face) string { return f.Name }, func(f Face) string { return f.ID })
	format := formatter()
	root := ui.Box().BaseStyle(across, s.Wrap(true), s.Gap(12), s.Justify(s.Center)).Style(filled).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Box().BaseStyle(across).Style(kept).Children(func() {
			for i, f := range faces {
				a := avatar(always(f.Name), always(f.Photo), 9).Style(s.BorderWidth(2), s.BorderColor(s.Palette.Background))
				if i > 0 {
					a.Style(s.MarginStart(kit.Space(-2.5)))
				}
				kit.Arrive(a, kit.From{Scale: 0.5, Fade: 1}, time.Duration(i)*70*time.Millisecond)
			}
		})
		ui.Column().BaseStyle(s.Gap(2)).Style(s.MinWidth(0)).Children(func() {
			if o.Rating > 0 {
				ui.Box().BaseStyle(across, s.Gap(6)).Children(func() {
					rating(always(o.Rating), 14)
					say(func() string { return format(o.Rating, 1) }, 0.8, bold, kept)
				})
			}
			mute(func() string { return fmt.Sprintf(o.Text, format(total.Get(), 0)) }, 0.84, kept).BaseStyle(s.MaxWidth(280)).
				ContentTransition(ui.ContentTransition{Numeric: true})
		})
	})
}
