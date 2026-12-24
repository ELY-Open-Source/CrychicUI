package code

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GraphCommit is one commit in a graph, newest first.
type GraphCommit struct {
	Hash, Message, Author string
	Lane                  int
	// Parents are hashes; Refs are its branch and tag names.
	Parents, Refs []string
}

// CommitGraph draws lanes, merges and dots beside commits.
func CommitGraph(label string, commits []GraphCommit) ui.Element {
	if label == "" || len(commits) == 0 {
		panic(fmt.Sprintf("code: CommitGraph %q needs a label and commits", label))
	}
	row := map[string]int{}
	lanes := 0
	for i, k := range commits {
		if k.Hash == "" || k.Message == "" || k.Lane < 0 || k.Lane > 7 || row[k.Hash] > 0 {
			panic(fmt.Sprintf("code: CommitGraph %q needs unique hashes, messages and lanes 0..7", label))
		}
		row[k.Hash] = i + 1
		lanes = max(lanes, k.Lane+1)
	}
	for i, k := range commits {
		for _, p := range k.Parents {
			if j := row[p]; j > 0 && j-1 <= i {
				panic(fmt.Sprintf("code: CommitGraph %q lists %s before its parent", label, k.Hash))
			}
		}
	}
	inks := []s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}
	space := kit.Space(1)
	drawn := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	root := ui.Column().BaseStyle(s.Of(down, s.Padding(4, 0))).Style(fill).Role(ui.RoleList).Label(label)
	root.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		sp := ui.Untrack(space)
		h := (r.H - 2*sp) / float32(len(commits))
		x := func(l int) float32 { return r.X + 3*sp + float32(l)*4*sp }
		y := func(i int) float32 { return r.Y + sp + float32(i)*h + h/2 }
		for i, k := range commits {
			for _, par := range k.Parents {
				to, pl := r.Y+r.H, k.Lane
				if j, ok := row[par]; ok {
					to, pl = y(j-1), commits[j-1].Lane
				}
				var path ui.Path
				path.MoveTo(x(k.Lane), y(i))
				if pl != k.Lane {
					path.CubeTo(x(k.Lane), y(i)+h*0.6, x(pl), y(i)+h*0.4, x(pl), y(i)+h)
				}
				path.LineTo(x(pl), to)
				p.StrokePath(path.Trim(0, drawn.Peek()), 2, inks[pl%len(inks)].Alpha(0.7))
			}
		}
		for i, k := range commits {
			rad := 1.25 * sp
			if len(k.Parents) > 1 {
				rad = 1.75 * sp
			}
			p.Fill(ui.Rect{X: x(k.Lane) - rad - 2, Y: y(i) - rad - 2, W: 2*rad + 4, H: 2*rad + 4}, s.Palette.Background, 999)
			p.Fill(ui.Rect{X: x(k.Lane) - rad, Y: y(i) - rad, W: 2 * rad, H: 2 * rad}, inks[k.Lane%len(inks)], 999)
		}
	}))
	ui.Effect(func() {
		drawn.Get()
		space()
		root.Repaint()
	})
	base := s.Of(across, fixed, s.Height(36), s.Gap(8), s.Padding(0, 12, 0, 12+16*float32(lanes)))
	return root.Children(func() {
		arrive := kit.Stagger()
		for _, k := range commits {
			arrive(ui.Row().BaseStyle(base).Style(fill).Role(ui.RoleListItem).Label(k.Message)).Children(func() {
				ui.Text(short(k.Hash)).Style(mono, fixed, muted, font(0.75))
				for _, ref := range k.Refs {
					kit.Chip(ref, inks[k.Lane%len(inks)])
				}
				ui.Text(k.Message).Style(grows, single, font(0.85))
				if k.Author != "" {
					kit.Muted(k.Author).Style(fixed, font(0.75))
				}
			})
		}
	})
}
