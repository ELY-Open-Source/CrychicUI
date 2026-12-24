package game

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Skill is one tree node; it needs all of Requires.
type Skill struct {
	ID, Name, Icon string
	Requires       []string
	Cost           int
}

// SkillTreeOptions word the tree; Learn takes a skill name.
type SkillTreeOptions struct{ Title, Points, Learn, Learned, Cost string }

// Nodes, rows, labels and links, in spaces.
const nodeSize, nodeRow, nodeRoom = 13, 26, 30

// skillTree is checked skills and where each stands.
type skillTree struct {
	skills      []Skill
	index       map[string]int
	depth, slot []int
	rows        map[int]int
}

func plant(title string, skills []Skill) skillTree {
	t := skillTree{skills: skills, index: map[string]int{}, slot: make([]int, len(skills)), rows: map[int]int{}}
	for i, k := range skills {
		if k.Name == "" || k.Icon == "" || k.Cost < 1 {
			panic(fmt.Sprintf("game: SkillTree %q needs a name, icon and a cost of at least 1", k.ID))
		}
		t.index[k.ID] = i
	}
	unique("SkillTree", names(skills, func(k Skill) string { return k.ID }))
	for _, k := range skills {
		for _, r := range k.Requires {
			if _, ok := t.index[r]; !ok || r == k.ID {
				panic(fmt.Sprintf("game: SkillTree %q requires unknown skill %q", k.ID, r))
			}
		}
	}
	t.depth = skillDepth(title, skills, t.index)
	for i, d := range t.depth {
		t.slot[i] = t.rows[d]
		t.rows[d]++
	}
	return t
}

// widest is the most nodes in a row.
func (t skillTree) widest() (n int) {
	for _, in := range t.rows {
		n = max(n, in)
	}
	return n
}

// at is node i's center on a canvas w wide.
func (t skillTree) at(i int, w, space float32) ui.Point {
	return ui.Point{X: w * (float32(t.slot[i]) + 0.5) / float32(t.rows[t.depth[i]]),
		Y: space * (4 + float32(t.depth[i])*nodeRow + nodeSize/2.0)}
}

// SkillTree unlocks skills along their links; cue Success.
func SkillTree[L ui.ListValue[Skill]](skills L, learned *ui.Signal[[]string], points *ui.Signal[int], o SkillTreeOptions) ui.Element {
	def(&o.Title, "Skills")
	bad := fmt.Sprintf("game: SkillTree %q needs skills, learned IDs and points of at least 0", o.Title)
	read := kit.List[Skill](skills)
	if read == nil || learned == nil || points == nil {
		panic(bad)
	}
	tree := ui.NewMemoFunc(func() skillTree {
		all := read()
		if len(all) == 0 || points.Get() < 0 {
			panic(bad)
		}
		t := plant(o.Title, all)
		for _, id := range learned.Get() {
			if _, ok := t.index[id]; !ok {
				panic(fmt.Sprintf("game: SkillTree %q learned unknown skill %q", o.Title, id))
			}
		}
		return t
	}, nil)
	def(&o.Points, "%d points")
	def(&o.Learn, "Learn %s")
	def(&o.Learned, "%s, learned")
	def(&o.Cost, "%d pt")
	has := func(id string) bool { return slices.Contains(learned.Get(), id) }
	open := func(k Skill) bool {
		return !slices.ContainsFunc(k.Requires, func(r string) bool { return !has(r) }) && !has(k.ID) && points.Get() >= k.Cost
	}
	c, root := ui.Current(), card().Role(ui.RoleGroup).Label(o.Title)
	return root.Children(func() {
		kit.CardHead("git-fork", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprintf(o.Points, points.Get()) },
				either(func() bool { return points.Get() > 0 }, s.Palette.Warning, s.Palette.TextMuted))
		})
		view := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), filled).Label(o.Title)
		seen := view.Size()
		// Each node keeps room for its label; wide rows scroll.
		width := func() float32 { return max(seen.Get().Width, c.Theme().Space(float32(tree.Get().widest())*nodeRoom)) }
		height := func() float32 {
			return c.Theme().Space(float32(slices.Max(tree.Get().depth)+1)*nodeRow + 4)
		}
		view.Children(func() {
			canvas := ui.Box().Style(kept, s.Width(width), s.Height(height))
			skillLinks(canvas, tree, learned)
			canvas.Children(func() {
				rows(func() []Skill { return tree.Get().skills }, func(k Skill) string { return k.ID }, func(id string, at func() int, skill func() Skill) {
					spot := func() ui.Point {
						i, ok := tree.Get().index[id]
						if !ok {
							return ui.Point{}
						}
						return tree.Get().at(i, width(), c.Theme().Space(1))
					}
					got, can := func() bool { return has(id) }, func() bool { return open(skill()) }
					depth := ui.Untrack(func() int { return tree.Get().depth[at()] })
					node := skillNode(func() string { return skill().Icon }, got, can)
					node.Style(s.Left(func() float32 { return spot().X - c.Theme().Space(nodeSize/2.0) }),
						s.Top(func() float32 { return spot().Y - c.Theme().Space(nodeSize/2.0) })).
						Label(func() string {
							if got() {
								return fmt.Sprintf(o.Learned, skill().Name)
							}
							return fmt.Sprintf(o.Learn, skill().Name)
						}).OnClick(func() {
						k := ui.Untrack(skill)
						if !ui.Untrack(can) {
							return
						}
						learned.Set(append(slices.Clone(learned.Peek()), id))
						points.Set(points.Peek() - k.Cost)
						root.SetChanged()
						sound.Play(sound.Success)
						kit.Log("SkillTree", "learned", "index", ui.Untrack(at), "left", points.Peek())
					})
					kit.Arrive(node, kit.From{Scale: 0.6, Fade: 1}, time.Duration(depth)*80*time.Millisecond)
					skillWords(skill, got, can, o.Cost).Style(s.Left(func() float32 { return spot().X - c.Theme().Space(14) }),
						s.Top(func() float32 { return spot().Y + c.Theme().Space(nodeSize/2.0+1) }))
				})
			})
		})
	})
}

// skillNode is a round button, lit once learned.
func skillNode(icon func() string, got, can func() bool) ui.Element {
	pickInk := func(yes, open, no s.Color) func() s.Color {
		return func() s.Color {
			switch {
			case got():
				return yes
			case can():
				return open
			}
			return no
		}
	}
	b := kit.Press(ui.ButtonBase().BaseStyle(centered, s.Size(4*nodeSize)).Style(placed, pill, s.BorderWidth(kit.Space(0.5)),
		s.BorderColor(pickInk(s.Palette.Accent, s.Palette.Warning, s.Palette.Border)),
		s.Background(pickInk(s.Palette.Accent, s.Palette.Warning.Alpha(0.15), s.Palette.SurfaceHover)))).
		Disabled(func() bool { return !can() && !got() })
	return b.Children(func() {
		glyph(icon, 20).Style(eased, s.TextColor(pickInk(s.Palette.AccentText, s.Palette.Warning, s.Palette.TextMuted)))
	})
}

// skillWords is a node's name and cost.
func skillWords(skill func() Skill, got, can func() bool, cost string) ui.Element {
	return ui.Column().BaseStyle(s.Align(s.Center), s.Width(112)).Style(placed).Children(func() {
		ui.Text(func() string { return skill().Name }).Style(rem(0.7), bold, fullLine, s.TextAlign(s.Center),
			s.When(func() bool { return !got() && !can() }, inked(s.Palette.TextMuted)))
		ui.Show(func() bool { return !got() }, func() {
			kit.Muted(func() string { return fmt.Sprintf(cost, skill().Cost) }).Style(rem(0.6), kept)
		})
	})
}
