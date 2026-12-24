package devtools

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Span is one timed operation; roots have no Parent.
type Span struct {
	ID, Parent, Name, Service string
	Start, Duration           time.Duration
	Error                     bool
}

// TracesOptions word the panel.
type TracesOptions struct{ Title string }

// trace is the spans with depth, total and service order.
type trace struct {
	spans    []Span
	depth    map[string]int
	services map[string]int
	total    time.Duration
}

// newTrace checks spans; parents come first.
func newTrace(title string, spans []Span) trace {
	v := trace{spans: spans, depth: map[string]int{}, services: map[string]int{}}
	for _, p := range spans {
		if p.Name == "" || p.Service == "" || p.Start < 0 || p.Duration < 0 {
			panic(fmt.Sprintf("devtools: Traces span %q needs a name, service and non-negative times", p.ID))
		}
		v.depth[p.ID] = 0
		if p.Parent != "" {
			d, ok := v.depth[p.Parent]
			if !ok || p.Parent == p.ID {
				panic(fmt.Sprintf("devtools: Traces span %q comes before its parent %q", p.ID, p.Parent))
			}
			v.depth[p.ID] = d + 1
		}
		if p.Start > math.MaxInt64-p.Duration {
			panic(fmt.Sprintf("devtools: Traces span %q ends past the largest duration", p.ID))
		}
		if _, ok := v.services[p.Service]; !ok {
			v.services[p.Service] = len(v.services)
		}
		v.total = max(v.total, p.Start+p.Duration)
	}
	unique("Traces", column(spans, func(p Span) string { return p.ID }))
	if v.total <= 0 {
		panic(fmt.Sprintf("devtools: Traces %q needs a span with time", title))
	}
	return v
}

// Traces is a span waterfall that picks spans; cue Select.
func Traces[V ui.ListValue[Span]](spans V, selected *ui.Signal[string], o TracesOptions) ui.Element {
	def(&o.Title, "Trace")
	read, id := listed[Span](spans), func(p Span) string { return p.ID }
	now := checked(func() trace {
		all := read()
		if len(all) == 0 || selected == nil {
			panic("devtools: Traces needs spans and a selection")
		}
		return newTrace(o.Title, all)
	})
	all := func() []Span { return now.Get().spans }
	fourth := blend(s.Palette.Danger, s.Palette.Accent, 0.5)
	root := card(ui.RoleList)
	return root.Children(func() {
		kit.CardHead("waypoints", o.Title, func() {
			kit.Chip(func() string { return took(now.Get().total) }, s.Palette.Accent)
		})
		traceAxis(func() time.Duration { return now.Get().total })
		ui.Column().BaseStyle(s.Padding(4)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(all, id, func(k string, p func() Span) {
				b := pickRow(root, "Traces", k, selected, place(all, id, k)).BaseStyle(across, s.Gap(8), s.Padding(4, 8)).
					Label(func() string { return p().Name })
				arrive(b).Children(func() {
					spanRow(p, now.Get, func() s.Color {
						if p().Error {
							return s.Palette.Danger
						}
						switch now.Get().services[p().Service] % 4 {
						case 0:
							return s.Palette.Accent
						case 1:
							return s.Palette.Success
						case 2:
							return s.Palette.Warning
						}
						return fourth()
					})
				})
			})
		})
	})
}

// traceAxis marks the quarters of the total time.
func traceAxis(total func() time.Duration) {
	ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Gap(8), s.Padding(6, 12)).Style(underRule).Children(func() {
		ui.Box().BaseStyle(s.Width(176)).Style(kept)
		ui.Box().BaseStyle(s.Direction(s.Horizontal)).Style(flexible).Children(func() {
			// Each quarter starts with its tick and label.
			for k := range time.Duration(4) {
				ui.Box().BaseStyle(across, s.Gap(4)).Style(flexible, s.Basis(0)).Children(func() {
					ui.Box().BaseStyle(s.Height(10)).Style(s.Width(1), kept, s.Background(s.Palette.Border))
					kit.Muted(func() string { return took(total()/4*k + total()%4*k/4) }).Style(mono, rem(0.65), thin)
				})
			}
		})
		ui.Box().BaseStyle(s.Width(56)).Style(kept)
	})
}

// spanRow is a span's name, bar and time.
func spanRow(p func() Span, now func() trace, ink func() s.Color) {
	step := kit.Space(3)
	ui.Box().BaseStyle(across, s.Width(176), s.Gap(6)).Style(kept, s.Dynamic(func() s.Attr {
		return s.Padding(0, 0, 0, step()*float32(now().depth[p().ID]))
	})).Children(func() {
		light(ink, 2)
		ui.Text(func() string { return p().Name }).Style(mono, rem(0.75), restLine)
	})
	lane := ui.Box().BaseStyle(s.Height(20)).Style(flexible).Role(ui.RoleImage).Label(func() string { return took(p().Duration) })
	grow, corner := drawIn(500*time.Millisecond), kit.Radius(0.5)
	paints(lane, 0, func() { p(); now(); ink(); corner(); grow.Get() }, func(d *ui.Painter, r ui.Rect) {
		v, total := ui.Untrack(p), float64(ui.Untrack(now).total)
		x, w := float32(float64(v.Start)/total), float32(float64(v.Duration)/total)
		d.Fill(ui.Rect{X: r.X + r.W*x, Y: r.Y + r.H*0.2, W: max(r.W*w*grow.Peek(), r.H/10), H: r.H * 0.6},
			ui.Untrack(ink).Alpha(0.85), ui.Untrack(corner))
	})
	kit.Numeric(func() string { return took(p().Duration) }).BaseStyle(s.Width(56)).
		Style(mono, rem(0.68), muted, kept, s.TextAlign(s.End))
}
