package game

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// skillDepth is each skill's row along requirements; loops panic.
func skillDepth(title string, skills []Skill, index map[string]int) []int {
	depth := make([]int, len(skills))
	state := make([]int, len(skills))
	var visit func(i int) int
	visit = func(i int) int {
		switch state[i] {
		case 1:
			panic(fmt.Sprintf("game: SkillTree %q requirements form a loop at %q", title, skills[i].ID))
		case 2:
			return depth[i]
		}
		state[i] = 1
		d := 0
		for _, r := range skills[i].Requires {
			d = max(d, visit(index[r])+1)
		}
		depth[i], state[i] = d, 2
		return d
	}
	for i := range skills {
		visit(i)
	}
	return depth
}

// skillLinks draws a line from each need to its skill.
func skillLinks(canvas ui.Element, tree *ui.Memo[skillTree], learned *ui.Signal[[]string]) {
	repaint(canvas, tree.Get)
	repaint(canvas, learned.Get)
	canvas.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		t, u := tree.Peek(), p.Theme().Space(1)
		has := map[string]bool{}
		for _, id := range learned.Peek() {
			has[id] = true
		}
		for i, k := range t.skills {
			for _, need := range k.Requires {
				ink := s.Palette.Border
				if has[need] && has[k.ID] {
					ink = s.Palette.Accent
				} else if has[need] {
					ink = s.Palette.Accent.Alpha(0.4)
				}
				a, b := t.at(t.index[need], r.W, u), t.at(i, r.W, u)
				// Links leave below the name and cost labels.
				x0, y0, x1, y1 := r.X+a.X, r.Y+a.Y+(nodeSize/2.0+8)*u, r.X+b.X, r.Y+b.Y-nodeSize/2.0*u
				mid := (y0 + y1) / 2
				var link ui.Path
				link.MoveTo(x0, y0).CubeTo(x0, mid, x1, mid, x1, y1)
				p.StrokePath(&link, u/2, ink)
			}
		}
	}))
}
