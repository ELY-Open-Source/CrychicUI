package devtools

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Check is one endpoint; History is recent passes, oldest first.
type Check struct {
	Endpoint string
	State    HealthState
	Latency  time.Duration
	History  []bool
}

// HealthOptions word the panel; Count takes healthy and total.
type HealthOptions struct {
	Title, Healthy, Count, Passed string
	States                        [3]string
}

// Health lists endpoints with their recent checks.
func Health[V ui.ListValue[Check]](checks V, o HealthOptions) ui.Element {
	def(&o.Title, "Health checks")
	read, name := listed[Check](checks), func(k Check) string { return k.Endpoint }
	now := checked(func() []Check {
		all := read()
		if len(all) == 0 {
			panic(fmt.Sprintf("devtools: Health %q needs checks", o.Title))
		}
		for _, k := range all {
			validHealth("Health", k.Endpoint, k.State)
			if k.Latency < 0 || len(k.History) > 60 {
				panic(fmt.Sprintf("devtools: Health %q needs a non-negative latency and at most 60 checks", k.Endpoint))
			}
		}
		unique("Health", column(all, name))
		return all
	})
	def(&o.Healthy, "All healthy")
	def(&o.Count, "%d of %d healthy")
	def(&o.Passed, "%s%% passed")
	for i, name := range [...]string{"Healthy", "Degraded", "Down"} {
		def(&o.States[i], name)
	}
	count := func(state HealthState) (n int) {
		for _, k := range now.Get() {
			if k.State == state {
				n++
			}
		}
		return n
	}
	return card(ui.RoleList).Children(func() {
		kit.CardHead("heart-pulse", o.Title, func() {
			kit.Chip(func() string {
				if up := count(HealthUp); up < len(now.Get()) {
					return fmt.Sprintf(o.Count, up, len(now.Get()))
				}
				return o.Healthy
			}, func() s.Color {
				switch {
				case count(HealthUp) == len(now.Get()):
					return s.Palette.Success
				case count(HealthDown) > 0:
					return s.Palette.Danger
				}
				return s.Palette.Warning
			})
		})
		ui.Column().BaseStyle(listBase).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(now.Get, name, func(k string, check func() Check) {
				arrive(hoverRow(rowBase)).Children(func() {
					ink := func() s.Color { return healthInk(check().State) }
					light(ink, 2.5)
					ui.Column().BaseStyle(wordBase).Style(flexible).Children(func() {
						ui.Text(k).Style(mono, rem(0.78), bold, fullLine)
						ui.Box().BaseStyle(metaBase).Style(filled).Children(func() {
							ui.Text(func() string { return o.States[check().State] }).Style(rem(0.7), bold, kept, s.TextColor(ink))
							dot()
							kit.Numeric(func() string { return took(check().Latency) }).Style(mono, rem(0.7), muted, kept)
						})
					})
					runs := func() []bool { return check().History }
					ui.Show(func() bool { return len(runs()) > 0 }, func() { history(runs, o.Passed) })
				})
			})
		})
	})
}

// history is pass and fail ticks with a pass rate.
func history(runs func() []bool, format string) {
	text := func() string {
		passed := 0
		for _, ok := range runs() {
			if ok {
				passed++
			}
		}
		// At most 60 runs, so one fail shows below 100%.
		return fmt.Sprintf(format, strconv.FormatFloat(part(float64(passed), float64(len(runs())))*100, 'f', 1, 64))
	}
	ui.Column().BaseStyle(s.Width(120), s.Gap(4), s.Align(s.End)).Style(kept).Children(func() {
		strip := ui.Box().BaseStyle(s.Height(16)).Style(filled).Role(ui.RoleImage).Label(text)
		reveal := drawIn(600 * time.Millisecond)
		paints(strip, 0, func() { runs(); reveal.Get() }, func(p *ui.Painter, r ui.Rect) {
			all := ui.Untrack(runs)
			w := r.W / float32(len(all))
			gap := min(r.H/8, w/3)
			for i, ok := range all {
				if float32(i+1) > reveal.Peek()*float32(len(all))+0.999 {
					break
				}
				ink := s.Palette.Success
				if !ok {
					ink = s.Palette.Danger
				}
				p.Fill(ui.Rect{X: r.X + float32(i)*w, Y: r.Y, W: w - gap, H: r.H}, ink.Alpha(0.8), r.H/16)
			}
		})
		kit.Muted(text).Style(rem(0.65), kept)
	})
}
