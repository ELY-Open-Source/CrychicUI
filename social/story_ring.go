package social

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Story is one user's story ring.
type Story struct {
	ID   string
	User User
	Seen bool
}

func storyID(st Story) string { return st.ID }

// StoryRing opens unseen story avatars; cue Open.
func StoryRing[V ui.ListValue[Story]](stories V, opened *ui.Signal[string]) ui.Element {
	const bad = "social: StoryRing needs stories and state"
	if opened == nil {
		panic(bad)
	}
	all := listed(stories, storyID, bad, func(all []Story) {
		for _, story := range all {
			validUser("StoryRing", story.User)
		}
		unique("StoryRing", column(all, storyID))
	})
	root := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), filled).FocusGroup(ui.Horizontal).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Gap(12), s.Padding(4)).Children(func() {
			arrive := kit.Stagger()
			each(all, func(id string, at func() spot[Story]) {
				name, seen := func() string { return at().item.User.Name }, func() bool { return at().item.Seen }
				b := ui.ButtonBase().BaseStyle(s.Direction(s.Vertical), s.Align(s.Center), s.Gap(6), s.Padding(4)).
					Label(name).Checked(is(opened, id))
				kit.Press(b.Style(kept, lit, s.Radius(kit.Radius(1))))
				arrive(b).Children(func() {
					storyFrame(func() User { return at().item.User }, seen)
					ui.Text(name).BaseStyle(s.MaxWidth(68)).
						Style(size(0.72), s.SingleLine(true), s.TextColor(hue(seen, s.Palette.TextMuted, s.Palette.Text)))
				})
				kit.OnClick(b, sound.Open, func() {
					was := opened.Peek()
					opened.Set(id)
					kit.Log("StoryRing", "opened", "index", ui.Untrack(at).index)
					if was != id {
						root.SetChanged()
					}
				})
			})
		})
	})
}

// storyFrame rings an avatar until its story is seen.
func storyFrame(who func() User, seen func() bool) {
	gone := ui.AnimateTo(func() float32 { return unit(seen()) }, ui.Smooth)
	frame := ui.Box().BaseStyle(centered, s.Size(68)).Style(kept).Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2-p.Theme().Space(0.5)
		p.StrokePath(ring(cx, cy, rad), 1, s.Palette.Border)
		if a := 1 - gone.Peek(); a > 0 {
			p.StrokePathConicGradient(ring(cx, cy, rad), p.Theme().Space(0.75), ui.ConicGradient{Stops: []ui.GradientStop{
				{Color: s.Palette.Accent.Alpha(a), At: 0}, {Color: s.Palette.Danger.Alpha(a), At: 0.5},
				{Color: s.Palette.Warning.Alpha(a), At: 0.75}, {Color: s.Palette.Accent.Alpha(a), At: 1}}})
		}
	}))
	repaint(frame, gone.Get)
	frame.Children(func() { avatar(who, 14) })
}
