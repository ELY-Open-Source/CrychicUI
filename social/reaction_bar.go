package social

import (
	"fmt"
	"math"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Reaction is one reaction and count.
type Reaction struct {
	ID, Name, Icon string
	Count          int
	Active         bool
}

func reactionID(r Reaction) string { return r.ID }

// ReactionBar toggles reactions and counts; cue Pop.
func ReactionBar(reactions *ui.Signal[[]Reaction]) ui.Element {
	const bad = "social: ReactionBar needs reactions"
	if reactions == nil {
		panic(bad)
	}
	all := listed(reactions, reactionID, bad, func(all []Reaction) {
		if len(all) == 0 {
			panic(bad)
		}
		for _, reaction := range all {
			if reaction.Name == "" || reaction.Icon == "" || reaction.Count < 0 || reaction.Active && reaction.Count == 0 {
				panic(fmt.Sprintf("social: ReactionBar reaction %q is invalid", reaction.ID))
			}
		}
		unique("ReactionBar", column(all, reactionID))
	})
	number, accent := numbers(), s.Palette.Accent
	root := ui.Box().BaseStyle(across, s.Gap(6), s.Wrap(true)).Style(filled).Role(ui.RoleGroup)
	return root.Children(func() {
		arrive := kit.Stagger()
		each(all, func(id string, at func() spot[Reaction]) {
			on := func() bool { return at().item.Active }
			b := ui.ButtonBase().BaseStyle(buttonRow, s.Gap(6), s.Padding(4, 10)).Label(func() string { return at().item.Name }).
				Checked(on).Disabled(func() bool { return !on() && at().item.Count == math.MaxInt })
			kit.Press(b.Style(round, s.BorderWidth(1), s.BorderColor(hue(on, accent, s.Palette.Border.Alpha(0))),
				s.TextColor(hue(on, accent, s.Palette.Text)), s.Background(hue(on, accent.Alpha(0.14), s.Palette.Surface)),
				over(func() s.Attr { return s.Background(hue(on, accent.Alpha(0.14), s.Palette.SurfaceHover)()) })))
			arrive(b).Children(func() {
				mark := func() ui.Element { return glyph(func() string { return at().item.Icon }, 16) }
				ui.Show(on, func() { turn(mark(), -15, 1.6, 0) }, func() { mark() })
				kit.Numeric(func() string { return number(at().item.Count) }).Style(size(0.8), bold, kept)
			})
			kit.OnClick(b, sound.Pop, func() {
				next := slices.Clone(reactions.Peek())
				i := all.Peek().at[id].index
				if next[i].Active {
					next[i].Count--
				} else {
					next[i].Count++
				}
				next[i].Active = !next[i].Active
				reactions.Set(next)
				kit.Log("ReactionBar", "toggled", "index", i, "count", next[i].Count)
				root.SetChanged()
			})
		})
	})
}
