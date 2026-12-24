package health

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MoodDay is a past day's mood: 0–4, or -1 unrecorded.
type MoodDay struct {
	ID, Label string
	Mood      int
}

// MoodOptions word the card; Names run from awful to great.
type MoodOptions struct {
	Title, Prompt string
	Names         [5]string
}

var (
	moodFaces = [5]string{"angry", "frown", "meh", "smile", "laugh"}
	moodInks  = [5]s.Color{s.Palette.Danger, s.Palette.Warning, s.Palette.TextMuted, s.Palette.Accent, s.Palette.Success}

	faceBase = s.Of(centered, s.Gap(4), s.Padding(8, 0))
	faceLook = s.Of(flexible, s.Basis(0), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.TextColor(s.Palette.TextMuted), s.Hover(s.Background(s.Palette.SurfaceHover)))
	underFace = s.Of(fullLine, s.TextAlign(s.Center))
)

// Mood picks today's mood below a week; cue Select.
func Mood[V ui.ListValue[MoodDay]](week V, mood *ui.Signal[int], o MoodOptions) ui.Element {
	def(&o.Title, "Mood")
	bad := fmt.Sprintf("health: Mood %q needs a mood of -1 to 4 and at most 7 past days", o.Title)
	read := kit.List[MoodDay](week)
	if mood == nil || read == nil {
		panic(bad)
	}
	id := func(d MoodDay) string { return d.ID }
	picked := ui.NewMemo(func() int {
		at := mood.Get()
		if at < -1 || at > 4 {
			panic(bad)
		}
		return at
	})
	past := ui.NewMemoFunc(func() []MoodDay {
		all := read()
		if len(all) > 7 {
			panic(bad)
		}
		labels := make([]string, len(all))
		for i, d := range all {
			if d.Mood < -1 || d.Mood > 4 {
				panic(fmt.Sprintf("health: Mood day %q has mood %d", d.Label, d.Mood))
			}
			labels[i] = d.Label
		}
		unique("Mood", labels)
		kit.Unique(all, id, fmt.Sprintf("health: Mood %q", o.Title))
		return all
	}, nil)
	def(&o.Prompt, "How are you today?")
	for i, n := range [...]string{"Awful", "Low", "Okay", "Good", "Great"} {
		def(&o.Names[i], n)
	}
	root := card(stackBase).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Text(o.Title).Style(rem(0.9), bold, fullLine)
		ui.Show(func() bool { return len(past.Get()) > 0 }, func() {
			ui.Box().BaseStyle(across, s.Gap(4), s.Justify(s.SpaceBetween)).Style(filled).Children(func() {
				arrive := kit.Stagger()
				rows(past.Get, id, func(_ string, day func() MoodDay) { arrive(moodDay(day)) })
			})
		})
		kit.Muted(o.Prompt).Style(rem(0.8), filled)
		ui.Box().BaseStyle(across, s.Gap(6)).Style(filled).Role(ui.RoleRadioGroup).Label(o.Prompt).Children(func() {
			for i, name := range o.Names {
				on, ink := func() bool { return picked.Get() == i }, moodInks[i]
				b := kit.Press(ui.ButtonBase().BaseStyle(faceBase).Style(faceLook, s.Radius(kit.Radius(1)),
					s.Checked(s.Background(ink.Alpha(0.14)), s.BorderColor(ink), s.TextColor(ink)))).
					Role(ui.RoleRadio).Label(name).Checked(on)
				b.Children(func() {
					pop := ui.AnimateTo(func() float32 {
						if on() {
							return 1.2
						}
						return 1
					}, ui.Bouncy)
					glyph(moodFaces[i], 26).Style(ui.LivePose(ui.AnimatedPose{Scale: pop}))
					ui.Text(name).Style(rem(0.66), bold, underFace)
				})
				b.OnClick(func() {
					if mood.Peek() == i {
						return
					}
					mood.Set(i)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Mood", "picked", "mood", i)
				})
			}
		})
	})
}

// moodDay is a past day's face, or an empty ring.
func moodDay(day func() MoodDay) ui.Element {
	return ui.Column().BaseStyle(s.Gap(4), s.Align(s.Center)).Style(flexible, s.Basis(0)).Children(func() {
		ui.DynamicOn(func() int { return day().Mood }, func(mood int) {
			if mood < 0 {
				ui.Box().BaseStyle(s.Size(24)).Style(kept, s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			} else {
				glyph(moodFaces[mood], 24).Style(s.TextColor(moodInks[mood]))
			}
		})
		kit.Muted(func() string { return day().Label }).Style(rem(0.62), underFace)
	})
}
