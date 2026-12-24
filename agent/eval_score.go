package agent

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EvalCheck is one scored check of an EvalScore.
type EvalCheck struct {
	ID, Name    string
	Score, Pass float64
}

func (k EvalCheck) passed() bool { return k.Score >= k.Pass }

// EvalScoreOptions word the passed count.
type EvalScoreOptions struct {
	Passed string
}

var (
	evalBase  = s.Of(s.Gap(10), s.Padding(12))
	laneBase  = s.Height(8)
	laneLook  = s.Of(s.Grow(1), pill, s.Background(s.Palette.Surface))
	scoreBase = s.Of(s.Width(40))
)

// EvalScore shows scores per check with pass marks.
func EvalScore[V ui.ListValue[EvalCheck]](label string, checks V, o EvalScoreOptions) ui.Element {
	missing := fmt.Sprintf("agent: EvalScore %q needs a label and checks", label)
	read := kit.List[EvalCheck](checks)
	if label == "" || read == nil {
		panic(missing)
	}
	scores := listed(read, func(k EvalCheck) string { return k.ID }, fmt.Sprintf("agent: EvalScore %q", label), func(all []EvalCheck) {
		if len(all) == 0 {
			panic(missing)
		}
		for _, k := range all {
			if k.Name == "" || !(k.Score >= 0 && k.Score <= 1) || !(k.Pass >= 0 && k.Pass <= 1) {
				panic(fmt.Sprintf("agent: EvalScore %q check %q needs values from 0 to 1", label, k.Name))
			}
		}
	})
	def(&o.Passed, "%d of %d passed")
	passed := scores.where(EvalCheck.passed)
	ink := func() s.Color {
		if len(passed.all.Get()) == len(scores.all.Get()) {
			return s.Palette.Success
		}
		return s.Palette.Warning
	}
	root := ui.Column().BaseStyle(evalBase).Style(panel, rounded()).Role(ui.RoleList).Label(label)
	g := growing(600 * time.Millisecond)
	return root.Children(func() {
		ui.Row().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			ui.Text(label).Style(bold, restLine)
			kit.Numeric(func() string { return fmt.Sprintf(o.Passed, len(passed.all.Get()), len(scores.all.Get())) }).BaseStyle(s.Padding(2, 8)).
				Style(rem(0.8), bold, pill, s.TextColor(ink), s.Background(func() s.Color { return ink().Alpha(0.12) }))
		})
		arrive := staggered(kit.From{Y: 4, Fade: 1}, 0, 40*time.Millisecond)
		scores.each(func(_ string, check func() EvalCheck) { arrive(evalRow(check, g)) })
	})
}

// evalRow is a check's mark, name, lane and score.
func evalRow(check func() EvalCheck, g *ui.Animated) ui.Element {
	ok := func() bool { return check().passed() }
	ink, name := pick(ok, s.Palette.Success, s.Palette.Danger), func() string { return check().Name }
	row := ui.Row().BaseStyle(across, s.Gap(8)).Style(filled).Role(ui.RoleListItem).Label(name)
	return row.Children(func() {
		glyph(pick(ok, "circle-check", "circle-x")).Style(s.TextColor(ink))
		ui.Text(name).BaseStyle(s.Width(136)).Style(rem(0.85), kept, oneLine)
		fill := ui.AnimateTo(func() float32 { return float32(check().Score) }, ui.Smooth)
		now := ui.NewMemo(check)
		track := ui.Box().BaseStyle(laneBase).Style(laneLook)
		repaint(track, func() {
			g.Get()
			fill.Get()
			now.Get()
		})
		track.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			k, col := now.Peek(), s.Palette.Danger
			if k.passed() {
				col = s.Palette.Success
			}
			if at := fill.Peek() * g.Peek(); at > 0 {
				p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.H, r.W*at), H: r.H}, col, 999)
			}
			p.Fill(ui.Rect{X: r.X + r.W*float32(k.Pass) - 1, Y: r.Y, W: 2, H: r.H}, s.Palette.Text, 0)
		}))
		kit.Numeric(func() string { return fmt.Sprintf("%.2f", check().Score) }).BaseStyle(scoreBase).Style(rem(0.8), bold, kept, s.TextColor(ink))
	})
}
