package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FollowButtonOptions tune a FollowButton.
type FollowButtonOptions struct {
	// Follow and Following label the two states.
	Follow, Following string
}

var followed = s.Of(s.Background(s.Palette.Accent.Alpha(0.14)), s.TextColor(s.Palette.Accent))

// FollowButton swaps labels with a width transition.
func FollowButton(following *ui.Signal[bool], o FollowButtonOptions) ui.Element {
	if following == nil {
		panic("button: FollowButton needs state")
	}
	if o.Follow == "" {
		o.Follow = "Follow"
	}
	if o.Following == "" {
		o.Following = "Following"
	}
	label := pick(following, o.Following, o.Follow)
	b := textBase("FollowButton", label).Style(surface, s.TextColor(s.Palette.Text), s.When(following, followed), relabeling)
	return toggles(b, following, "FollowButton", "following").Children(func() {
		words(label).ContentTransition(ui.ContentTransition{})
	})
}
