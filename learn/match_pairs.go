package learn

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Pair is a left item and its matching right item.
type Pair struct{ ID, Left, Right string }

// side is a pair's text on one side.
func (p Pair) side(k int) string { return [2]string{p.Left, p.Right}[k] }

// MatchPairsOptions word the board; Picks, if set, counts clicks.
type MatchPairsOptions struct {
	Title, Count, Done string
	Picks              *ui.Signal[int]
}

// missShown is how long a wrong link stays red.
const missShown = 450 * time.Millisecond

var pairLook = s.Of(filled, s.BorderWidth(1), s.BorderColor(s.Palette.Border))

// board is the pairs, the right side's order and matches.
type board struct {
	pairs   roster[Pair]
	order   *ui.Memo[[]string]
	matched *ui.Signal[[]string]
	held    *ui.Signal[[2]string]
	missed  *ui.Signal[[2]string]
}

func (b board) done(id string) bool { return slices.Contains(b.matched.Get(), id) }

// pick is what side k holds, if still open.
func (b board) pick(k int) string {
	id := b.held.Get()[k]
	if id == "" || b.pairs.index(id) < 0 || b.done(id) {
		return ""
	}
	return id
}

// checkPairs panics unless order and matched fit all.
func checkPairs(title string, all []Pair, order, matched []string) {
	n := len(all)
	ids := column(all, func(p Pair) string { return p.ID })
	unmatched := func(id string) bool { return !slices.Contains(ids, id) }
	if n < 2 || n > 8 || len(order) != n || slices.ContainsFunc(matched, unmatched) {
		panic(fmt.Sprintf("learn: MatchPairs %q needs 2 to 8 pairs, an order and a matched flag each", title))
	}
	unique("MatchPairs", column(all, func(p Pair) string { return p.Left }))
	unique("MatchPairs", column(all, func(p Pair) string { return p.Right }))
	unique("MatchPairs", ids)
	if !slices.Equal(slices.Sorted(slices.Values(order)), slices.Sorted(slices.Values(ids))) {
		panic(fmt.Sprintf("learn: MatchPairs %q order %v is not a permutation", title, order))
	}
}

// MatchPairs links left to right; lines draw; cue Success.
func MatchPairs[P ui.ListValue[Pair], I ui.ListValue[string]](pairs P, order I, matched *ui.Signal[[]string], o MatchPairsOptions) ui.Element {
	def(&o.Title, "Match the pairs")
	readPairs, readOrder := kit.List[Pair](pairs), kit.List[string](order)
	if matched == nil || readPairs == nil || readOrder == nil {
		checkPairs(o.Title, nil, nil, nil)
	}
	def(&o.Count, "%d of %d matched")
	def(&o.Done, "All matched")
	b := board{matched: matched, held: ui.NewSignal([2]string{}), missed: ui.NewSignal([2]string{})}
	b.order = ui.NewMemoFunc(readOrder, nil)
	b.pairs = listed(fmt.Sprintf("learn: MatchPairs %q", o.Title), readPairs, func(p Pair) string { return p.ID },
		func(all []Pair) { checkPairs(o.Title, all, b.order.Get(), matched.Get()) })
	if o.Picks != nil {
		ui.Effect(func() {
			if o.Picks.Get() < 0 {
				checkPairs(o.Title, nil, nil, nil)
			}
		})
	}
	root := card().Role(ui.RoleGroup).Label(o.Title)
	pick := b.picker(root, o.Picks)
	return root.Children(func() {
		count := func() int { return len(b.pairs.all.Get()) }
		kit.CardHead("link", o.Title, func() {
			matches := func() int {
				return len(slices.DeleteFunc(column(b.pairs.all.Get(), b.pairs.id), func(id string) bool { return !b.done(id) }))
			}
			tally(func() bool { return matches() == count() }, func() string { return fmt.Sprintf(o.Count, matches(), count()) }, o.Done)
		})
		ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Padding(12)).Style(filled).Children(func() {
			b.column(0, func() []string { return column(b.pairs.all.Get(), b.pairs.id) }, pick)
			ui.Box().BaseStyle(s.Width(56)).Style(kept, s.Position(s.Relative)).Children(b.links)
			b.column(1, b.order.Get, pick)
		})
	})
}

// picker returns the click on a pair of side k.
func (b board) picker(root ui.Element, picks *ui.Signal[int]) func(k int, id string) {
	c, stop := ui.Current(), func() {}
	ui.OnCleanup(func() { stop() })
	return func(k int, id string) {
		now := [2]string{b.pick(0), b.pick(1)}
		if now[k] == id {
			now[k] = ""
		} else {
			now[k] = id
		}
		counted := picks != nil && picks.Peek() < math.MaxInt
		if counted {
			picks.Set(picks.Peek() + 1)
		}
		both, right := now[0] != "" && now[1] != "", now[0] == now[1]
		cue := sound.Tap
		switch {
		case !both:
			b.held.Set(now)
			kit.Log("MatchPairs", "picked", "side", k, "pair", b.pairs.index(now[k]))
		case right:
			cue = sound.Success
			b.held.Set([2]string{})
			b.matched.Set(append(slices.Clone(b.matched.Peek()), id))
		default:
			cue = sound.Error
			b.held.Set([2]string{})
			b.missed.Set(now)
			stop()
			stop = c.After(missShown, func() { b.missed.Set([2]string{}) })
		}
		if both {
			kit.Log("MatchPairs", "linked", "left", b.pairs.index(now[0]), "right", slices.Index(b.order.Peek(), now[1]), "match", right)
		}
		if counted || both && right {
			root.SetChanged()
		}
		sound.Play(cue)
	}
}

// column is side k's buttons, in the order of ids.
func (b board) column(k int, ids func() []string, pick func(k int, id string)) {
	ui.Column().BaseStyle(s.Gap(8)).Style(flexible, s.Basis(0)).Children(func() {
		made := 0
		ui.For(ids, func(id string) string { return id }, func(id string) {
			b.item(k, id, time.Duration(made)*50*time.Millisecond, func() { pick(k, id) })
			made++
		})
	})
}

// item is one side of a pair.
func (b board) item(k int, id string, delay time.Duration, pick func()) {
	good := func() bool { return b.done(id) }
	bad := func() bool { return b.missed.Get()[k] == id }
	lit := func() bool { return good() || bad() || b.pick(k) == id }
	ink := func() s.Color {
		switch {
		case good():
			return s.Palette.Success
		case bad():
			return s.Palette.Danger
		}
		return s.Palette.Accent
	}
	// A row on its way out keeps its words.
	var last string
	text := func() string {
		if b.pairs.index(id) >= 0 {
			last = b.pairs.find(id).side(k)
		}
		return last
	}
	c := ui.Current()
	e := kit.Press(ui.ButtonBase().BaseStyle(across, s.Height(44), s.Padding(0, 12)).Style(pairLook, s.Radius(kit.Radius(1)),
		fill(s.Palette.Background, s.Palette.SurfaceHover, lit, faint(ink, 0.12)),
		s.BorderColor(inked(lit, ink, s.Palette.Border)))).Label(text).Disabled(good).OnClick(pick)
	kit.Arrive(e, rising, delay).Children(func() {
		ui.Text(text).Style(rem(0.82), bold, fullLine, s.TextColor(func() s.Color {
			if t := c.Theme(); lit() {
				return t.Resolve(t.Text).Mix(t.Resolve(ink()), 0.5)
			}
			return s.Palette.Text
		}))
	})
}

// links draws a line for each match made.
func (b board) links() {
	ids := func() []string {
		return slices.DeleteFunc(column(b.pairs.all.Get(), b.pairs.id), func(id string) bool { return !b.done(id) })
	}
	ui.For(ids, func(id string) string { return id }, func(id string) {
		line, grow := ui.Box().Style(layerLook), drawIn(400*time.Millisecond, 0)
		repaint(line, func() { grow.Get(); b.pairs.all.Get(); b.order.Get() })
		line.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			all := column(b.pairs.all.Peek(), b.pairs.id)
			from, to := slices.Index(all, id), slices.Index(b.order.Peek(), id)
			if from < 0 || to < 0 || grow.Peek() <= 0 {
				return
			}
			// Items are 11 spaces high, 2 apart.
			unit := r.H / float32(13*len(all)-2)
			y0, y1 := r.Y+unit*(13*float32(from)+5.5), r.Y+unit*(13*float32(to)+5.5)
			var link ui.Path
			link.MoveTo(r.X, y0).CubeTo(r.X+r.W/2, y0, r.X+r.W/2, y1, r.X+r.W, y1)
			p.StrokePath(link.Trim(0, grow.Peek()), unit/2, s.Palette.Success)
		}))
	})
}
