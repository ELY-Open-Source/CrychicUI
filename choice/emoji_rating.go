package choice

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	faces = [5]string{"angry", "frown", "meh", "smile", "laugh"}

	faceBase = s.Of(line, s.Padding(8))
	faceLook = s.Of(quickly, round, s.TextColor(s.Palette.TextMuted), s.Hover(s.TextColor(s.Palette.Text)),
		s.Checked(s.TextColor(s.Palette.Accent), s.Background(s.Palette.Accent.Alpha(0.12))))
)

// EmojiRatingOptions tune an EmojiRating.
type EmojiRatingOptions struct {
	// Labels name the faces; Terrible to Great when zero.
	Labels [5]string
}

// EmojiRating is five faces; the chosen face grows.
func EmojiRating(label string, value *ui.Signal[int], o EmojiRatingOptions) ui.Element {
	within("EmojiRating needs a label and a value from 0 to 5", label, value, 0, 5)
	if o.Labels == ([5]string{}) {
		o.Labels = [5]string{"Terrible", "Bad", "Okay", "Good", "Great"}
	}
	distinct("EmojiRating", o.Labels[:])
	return picker(func() { kit.Log("EmojiRating", "rated", "value", value.Peek()) }, func(heard func(ui.Element) ui.Element) {
		for i, face := range faces {
			heard(ui.RadioBase(value, i+1)).Label(o.Labels[i]).Tooltip(o.Labels[i]).BaseStyle(faceBase).Style(faceLook).Children(func() {
				ui.Icon(icon.Must(face)).Style(small, bouncy, s.When(func() bool { return value.Get() == i+1 }, s.Scale(1.5)))
			})
		}
	}).Label(label).BaseStyle(s.Direction(s.Horizontal), s.NoShrink(true), s.Gap(8))
}
