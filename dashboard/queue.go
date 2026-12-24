package dashboard

import (
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QueueOptions word the card.
type QueueOptions struct{ Title, Waiting, Running string }

var (
	jobsBase = s.Of(across, s.Gap(8))
	jobBase  = s.Of(across, s.Gap(10), s.Padding(10))
)

// Queue shows jobs waiting and running over one split bar.
func Queue[W, R ui.FloatValue](waiting W, running R, o QueueOptions) ui.Element {
	def(&o.Title, "Job queue")
	def(&o.Waiting, "Waiting")
	def(&o.Running, "Running")
	readWaiting, readRunning := whole(waiting), whole(running)
	jobs := ui.NewMemo(func() [2]int {
		v := [2]int{readWaiting(), readRunning()}
		if v[0] < 0 || v[1] < 0 || v[0] > math.MaxInt-v[1] {
			panic("dashboard: Queue needs counts of zero or more that sum without overflow")
		}
		return v
	})
	number := numbers()
	return card().Children(func() {
		kit.CardHead("list-ordered", o.Title, nil)
		stack(bodyBase).Children(func() {
			ui.Box().BaseStyle(jobsBase).Style(filled).Children(func() {
				arrive := kit.Stagger()
				for i, stat := range [...]struct {
					name, mark string
					ink        s.Color
				}{{o.Waiting, "hourglass", s.Palette.Warning}, {o.Running, "play", s.Palette.Accent}} {
					box := ui.Box().BaseStyle(jobBase).Style(share, s.Radius(kit.Radius(1)), s.Background(s.Palette.Surface))
					arrive(box).Children(func() {
						tile(always(stat.mark), always(stat.ink))
						ui.Column().Style(flexible).Children(func() {
							kit.Muted(stat.name).Style(rem(0.75), fullLine)
							kit.Numeric(func() string { return number(jobs.Get()[i]) }).Style(rem(1.3), bold, fullLine)
						})
					})
				}
			})
			jobBar(o.Title, jobs)
		})
	})
}

// jobBar is the running share of all jobs.
func jobBar(name string, jobs *ui.Memo[[2]int]) {
	bar := plot(always(name), 2)
	w := ui.AnimateTo(func() float32 {
		v := jobs.Get()
		if v[0]+v[1] == 0 {
			return 0
		}
		return float32(float64(v[1]) / float64(v[0]+v[1]))
	}, ui.Smooth)
	bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		rest := s.Palette.Warning.Alpha(0.35)
		if jobs.Peek() == [2]int{} {
			rest = s.Palette.SurfaceHover
		}
		p.Fill(r, rest, 999)
		fillTo(p, r, w.Peek(), s.Palette.Accent)
	}))
	repaint(bar, w.Get)
	repaint(bar, jobs.Get)
}
