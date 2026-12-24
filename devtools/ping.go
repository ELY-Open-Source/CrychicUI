package devtools

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PingSample is one round trip; Lost means no reply.
type PingSample struct {
	RTT  time.Duration
	Lost bool
}

// PingHost is one target; Seq counts every sample taken.
type PingHost struct {
	Name    string
	Seq     int
	Samples []PingSample
}

// summary is the mean round trip, replies and losses.
func (h PingHost) summary() (avg time.Duration, got, lost int) {
	var sum float64
	for _, v := range h.Samples {
		if v.Lost {
			lost++
			continue
		}
		sum += float64(v.RTT)
		avg = max(avg, v.RTT)
		got++
	}
	// The float mean may round past the slowest sample.
	if mean := sum / float64(max(1, got)); mean < float64(avg) {
		avg = time.Duration(mean)
	}
	return avg, got, lost
}

// PingOptions word the panel; Loss takes a percent.
type PingOptions struct{ Title, Avg, Loss, Down string }

// Ping shows recent latency as dots; new samples pop in.
func Ping[V ui.ListValue[PingHost]](hosts V, o PingOptions) ui.Element {
	def(&o.Title, "Ping")
	read, name := listed[PingHost](hosts), func(h PingHost) string { return h.Name }
	now := checked(func() []PingHost {
		all := read()
		if len(all) == 0 {
			panic(fmt.Sprintf("devtools: Ping %q needs hosts", o.Title))
		}
		for _, h := range all {
			if h.Seq < len(h.Samples) || len(h.Samples) > 120 {
				panic(fmt.Sprintf("devtools: Ping %q needs at most 120 samples and a count at least that", h.Name))
			}
			for _, v := range h.Samples {
				if v.RTT < 0 {
					panic(fmt.Sprintf("devtools: Ping %q has a negative round trip", h.Name))
				}
			}
		}
		unique("Ping", column(all, name))
		return all
	})
	def(&o.Avg, "%s avg")
	def(&o.Loss, "%s%% loss")
	def(&o.Down, "No replies")
	return card(ui.RoleList).Children(func() {
		kit.CardHead("activity", o.Title, nil)
		ui.Column().BaseStyle(s.Gap(4), s.Padding(8, 12)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(now.Get, name, func(k string, h func() PingHost) {
				arrive(ui.Column().BaseStyle(s.Gap(6), s.Padding(6, 0)).Style(filled)).Children(func() {
					pingWords(k, h, o)
					pingDots(h)
				})
			})
		})
	})
}

// pingWords is a host's name, average and loss.
func pingWords(name string, h func() PingHost, o PingOptions) {
	avg := func() time.Duration { v, _, _ := h().summary(); return v }
	got := func() int { _, n, _ := h().summary(); return n }
	lost := func() int { _, _, n := h().summary(); return n }
	ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
		ui.Text(name).Style(mono, rem(0.8), bold, restLine)
		ui.Show(func() bool { return lost() > 0 && got() == 0 }, func() { kit.Chip(o.Down, s.Palette.Danger) })
		ui.Show(func() bool { return got() > 0 }, func() {
			kit.Numeric(func() string { return fmt.Sprintf(o.Avg, took(avg())) }).
				Style(mono, rem(0.72), kept, s.TextColor(func() s.Color { return rttInk(avg()) }))
			ui.Show(func() bool { return lost() > 0 }, func() {
				kit.Chip(func() string {
					pct := math.Max(1, math.Round(part(float64(lost()), float64(lost()+got()))*100))
					return fmt.Sprintf(o.Loss, strconv.FormatFloat(min(pct, 99), 'f', 0, 64))
				}, s.Palette.Warning)
			})
		})
	})
}

// numbered is a sample with its place in the count.
type numbered struct {
	seq int
	PingSample
}

// pingDots is the latest samples that fit, one dot each.
func pingDots(h func() PingHost) {
	size, gap, half := kit.Space(2.5), kit.Space(1), kit.Space(0.5)
	line := ui.Box().BaseStyle(across, s.Gap(4), s.Height(10)).Style(filled)
	fit := ui.NewMemo(func() int { return int((line.Size().Get().Width + gap()) / (size() + gap())) })
	line.Children(func() {
		rows(func() (out []numbered) {
			v := h()
			n := len(v.Samples)
			for i := n - min(n, fit.Get()); i < n; i++ {
				out = append(out, numbered{v.Seq - n + i, v.Samples[i]})
			}
			return out
		}, func(v numbered) int { return v.seq }, func(_ int, v func() numbered) {
			d := ui.Box().BaseStyle(s.Size(10)).Style(kept, round, s.BorderColor(s.Palette.Danger),
				s.BorderWidth(func() float32 { return half() * unit(v().Lost) }), s.Background(func() s.Color {
					if v().Lost {
						return s.Transparent
					}
					return rttInk(v().RTT)
				}))
			kit.Arrive(d, kit.From{Scale: 0.2, Fade: 1}, 0)
		})
	})
}

// rttInk colors a round trip by speed.
func rttInk(d time.Duration) s.Color {
	switch {
	case d < 80*time.Millisecond:
		return s.Palette.Success
	case d < 200*time.Millisecond:
		return s.Palette.Warning
	}
	return s.Palette.Danger
}
