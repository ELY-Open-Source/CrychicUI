package social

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

// PollChoice is one poll answer and vote count.
type PollChoice struct {
	ID, Text string
	Votes    int
}

// PollPostOptions word the poll; Vote, Votes take the total.
type PollPostOptions struct {
	Left, Closed, Vote, Votes string
	Remaining                 func(time.Duration) string
}

func choiceID(p PollChoice) string { return p.ID }

// PollPost collects votes; voted holds the ID; cue Select.
func PollPost(question string, choices *ui.Signal[[]PollChoice], ends time.Time, voted *ui.Signal[string], o PollPostOptions) ui.Element {
	bad := fmt.Sprintf("social: PollPost %q needs choices, an end and a vote", question)
	if question == "" || choices == nil || ends.IsZero() || voted == nil {
		panic(bad)
	}
	all := listed(choices, choiceID, bad, func(all []PollChoice) {
		if len(all) < 2 {
			panic(bad)
		}
		pollTotal(question, all)
		unique("PollPost", column(all, func(p PollChoice) string { return p.Text }))
		unique("PollPost", column(all, choiceID))
	})
	known(all, voted, bad)
	def(&o.Left, "%s left")
	def(&o.Closed, "Final results")
	def(&o.Vote, "%s vote")
	def(&o.Votes, "%s votes")
	if o.Remaining == nil {
		o.Remaining = shortRemaining
	}
	remaining, number := countdown(ends), numbers()
	total := ui.NewMemo(func() uint64 { return pollTotal(question, choices.Get()) })
	results := func() bool { return voted.Get() != "" || remaining() == 0 }
	root := card().Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Column().BaseStyle(s.Gap(8), s.Padding(12)).Style(filled).Children(func() {
			ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(8)).Style(filled).Children(func() {
				glyph("chart-bar", 16).Style(accented)
				ui.Text(question).Style(size(0.92), bold, flexible)
			})
			ui.Column().BaseStyle(s.Gap(6)).Style(filled).Children(func() {
				arrive := kit.Stagger()
				each(all, func(id string, at func() spot[PollChoice]) {
					share := func() float32 {
						if total.Get() == 0 {
							return 0
						}
						return float32(float64(at().item.Votes) / float64(total.Get()))
					}
					b := pollChoice(at, share, is(voted, id), results).Disabled(func() bool {
						return results() || total.Get() == ^uint64(0) || at().item.Votes == math.MaxInt
					})
					kit.OnClick(arrive(b), sound.Select, func() {
						next := slices.Clone(choices.Peek())
						i := all.Peek().at[id].index
						next[i].Votes++
						choices.Set(next)
						voted.Set(id)
						kit.Log("PollPost", "voted", "index", i, "count", next[i].Votes)
						root.SetChanged()
					})
				})
			})
			ui.Box().BaseStyle(across, s.Gap(6)).Style(filled, muted).Children(func() {
				votes := pick(func() bool { return total.Get() == 1 }, o.Vote, o.Votes)
				kit.Numeric(func() string { return fmt.Sprintf(votes(), number(total.Get())) }).Style(size(0.75), kept)
				dot()
				glyph("clock", 12)
				ui.Text(func() string {
					if left := remaining(); left > 0 {
						return fmt.Sprintf(o.Left, o.Remaining(left))
					}
					return o.Closed
				}).Style(size(0.75), kept)
			})
		})
	})
}

// pollChoice is an answer filled to its share.
func pollChoice(at func() spot[PollChoice], share func() float32, mine, results func() bool) ui.Element {
	text := func() string { return at().item.Text }
	b := ui.ButtonBase().BaseStyle(s.Direction(s.Vertical), s.Align(s.Stretch)).Label(text).Checked(mine)
	kit.Press(b.Style(filled, clipped, s.Radius(kit.Radius(1)), s.BorderWidth(1), s.BorderColor(hue(results, s.Palette.Border, s.Palette.Accent)),
		s.Background(s.Palette.Background), over(func() s.Attr { return s.Background(hue(results, s.Palette.Background, s.Palette.Accent.Alpha(0.08))()) })))
	fill := ui.AnimateTo(func() float32 { return share() * unit(results()) }, ui.Smooth)
	own := ui.NewMemo(mine)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		ink := s.Palette.SurfaceHover
		if own.Peek() {
			ink = s.Palette.Accent.Alpha(0.22)
		}
		kit.Inside(p.Theme().Radius, func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * fill.Peek(), H: r.H}, ink, 0)
		})(p, r)
	})
	repaint(b, fill.Get, func() float32 { return unit(own.Get()) })
	return b.Children(func() {
		ui.Box().BaseStyle(across, s.Gap(8), s.Padding(8, 12)).Style(filled).Children(func() {
			ui.Text(text).Style(size(0.85), restLine, s.TextColor(hue(results, s.Palette.Text, s.Palette.Accent)),
				s.When(func() bool { return mine() || !results() }, bold))
			ui.Show(mine, func() { kit.Arrive(glyph("circle-check", 16).Style(accented), kit.From{Scale: 0.4, Fade: 1}, 0) })
			ui.Show(results, func() {
				kit.Numeric(func() string { return fmt.Sprintf("%.0f%%", share()*100) }).Style(size(0.8), bold, kept)
			})
		})
	})
}

// pollTotal sums the votes, panicking on a bad choice.
func pollTotal(question string, all []PollChoice) uint64 {
	total := uint64(0)
	for _, choice := range all {
		votes := uint64(choice.Votes)
		if choice.Text == "" || choice.Votes < 0 || votes > ^uint64(0)-total {
			panic(fmt.Sprintf("social: PollPost %q has an invalid choice %q", question, choice.Text))
		}
		total += votes
	}
	return total
}

// countdown follows the time left until ends, by the second.
func countdown(ends time.Time) func() time.Duration {
	c := ui.Current()
	left := func() time.Duration { return max(0, ends.Sub(c.Now())) }
	now, stop := ui.NewSignal(left()), func() {}
	var arm func()
	arm = func() {
		if now.Peek() > 0 {
			stop = c.After(time.Second, func() {
				now.Set(left())
				arm()
			})
		}
	}
	arm()
	ui.OnCleanup(func() { stop() })
	return now.Get
}

// shortRemaining is a duration in its largest whole unit.
func shortRemaining(d time.Duration) string {
	switch {
	case d >= 24*time.Hour:
		return fmt.Sprintf("%dd", int64(d/(24*time.Hour)))
	case d >= time.Hour:
		return fmt.Sprintf("%dh", int64(d/time.Hour))
	case d >= time.Minute:
		return fmt.Sprintf("%dm", int64(d/time.Minute))
	}
	return fmt.Sprintf("%ds", int64((d+time.Second-1)/time.Second))
}
