package choice

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	thumbRow  = s.Of(across, s.Gap(4), s.AlignSelf(s.Start))
	thumbUp   = thumbLook(s.Palette.Success)
	thumbDown = thumbLook(s.Palette.Danger)
)

// thumbLook is a vote button, tinted when cast.
func thumbLook(tint s.Color) s.Attr {
	return s.Of(quickly, s.TextColor(s.Palette.TextMuted), s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Checked(s.Background(tint.Alpha(0.14)), s.TextColor(tint)))
}

// ThumbsOptions tune a Thumbs.
type ThumbsOptions struct {
	// Up and Down name the buttons; "Helpful", "Not helpful".
	Up, Down string
}

// Thumbs is votes of -1, 0 or 1; thumbs bounce.
func Thumbs(label string, value *ui.Signal[int], o ThumbsOptions) ui.Element {
	within("Thumbs needs a label and a value from -1 to 1", label, value, -1, 1)
	if o.Up == "" {
		o.Up = "Helpful"
	}
	if o.Down == "" {
		o.Down = "Not helpful"
	}
	root := ui.Row().Label(label).FocusGroup(ui.Horizontal).BaseStyle(thumbRow)
	return root.Children(func() {
		for _, vote := range []int{1, -1} {
			name, glyph, look := o.Up, "thumbs-up", thumbUp
			if vote < 0 {
				name, glyph, look = o.Down, "thumbs-down", thumbDown
			}
			k := ui.NewAnimated(1, ui.Animation{})
			b := ui.ButtonBase().Label(name).Checked(func() bool { return value.Get() == vote }).BaseStyle(iconBase).Style(look, s.Radius(kit.Radius(1)))
			kit.OnClick(b, sound.Select, func() {
				if value.Peek() == vote {
					value.Set(0)
				} else {
					value.Set(vote)
					k.Play(bounce)
				}
				root.SetChanged()
				kit.Log("Thumbs", "voted", "value", value.Peek())
			}).Children(func() {
				ui.Icon(icon.Must(glyph)).Style(small, ui.LivePose(ui.AnimatedPose{Scale: k}))
			})
		}
	})
}
