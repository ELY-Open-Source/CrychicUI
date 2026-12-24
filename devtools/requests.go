package devtools

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Request is one HTTP request in a network log.
type Request struct {
	ID, Method, Path string
	Status           int
	Time             time.Duration
	Size             int64
}

// RequestsOptions word the panel; Label takes method and path.
type RequestsOptions struct{ Title, Empty, Label string }

// Requests lists requests with method, status and time; cue Select.
func Requests[V ui.ListValue[Request]](requests V, selected *ui.Signal[string], o RequestsOptions) ui.Element {
	if selected == nil {
		panic("devtools: Requests needs a selection")
	}
	read, id := listed[Request](requests), func(r Request) string { return r.ID }
	now := checked(func() []Request {
		all := read()
		for _, r := range all {
			if r.Method == "" || r.Path == "" || r.Status < 100 || r.Status > 599 || r.Time < 0 || r.Size < 0 {
				panic(fmt.Sprintf("devtools: Requests %q needs a method, path, status 100-599 and non-negative time and size", r.ID))
			}
		}
		unique("Requests", column(all, id))
		return all
	})
	def(&o.Title, "Network")
	def(&o.Empty, "No requests yet")
	def(&o.Label, "%s %s")
	slowest := ui.NewMemo(func() (d time.Duration) {
		for _, r := range now.Get() {
			d = max(d, r.Time)
		}
		return d
	})
	root := card(ui.RoleList)
	return root.Children(func() {
		kit.CardHead("network", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprint(len(now.Get())) }, s.Palette.Accent)
		})
		ui.Column().BaseStyle(listBase).Style(filled).Children(func() {
			ui.Show(func() bool { return len(now.Get()) == 0 }, func() { empty("network", o.Empty) })
			arrive := kit.Stagger()
			rows(now.Get, id, func(k string, r func() Request) {
				label := func() string { return fmt.Sprintf(o.Label, r().Method, r().Path) }
				b := pickRow(root, "Requests", k, selected, place(now.Get, id, k)).
					BaseStyle(across, s.Gap(8), s.Padding(6, 8)).Label(label)
				arrive(b).Children(func() {
					requestRow(r, label, func() float64 { return part(float64(r().Time), float64(slowest.Get())) })
				})
			})
		})
	})
}

// requestRow is a request's method, path, status, size and time.
func requestRow(r func() Request, label func() string, share func() float64) {
	method, status := func() s.Color { return methodInk(r().Method) }, func() s.Color { return statusInk(r().Status) }
	ui.Box().BaseStyle(centered, s.Width(56), s.Padding(2, 0)).Style(kept, s.Radius(kit.Radius(0.6)), s.TextColor(method),
		s.Background(func() s.Color { return method().Alpha(0.12) })).Children(func() {
		ui.Text(func() string { return r().Method }).Style(mono, rem(0.65), bold, kept)
	})
	ui.Text(func() string { return r().Path }).Style(mono, rem(0.75), restLine)
	ui.Text(func() string { return strconv.Itoa(r().Status) }).Style(mono, rem(0.72), bold, kept, s.TextColor(status))
	typography.Bytes(func() int64 { return r().Size }).Style(rem(0.7), muted, kept, s.Width(kit.Space(14)), s.TextAlign(s.End))
	ui.Column().BaseStyle(s.Width(64), wordBase, s.Align(s.End)).Style(kept).Children(func() {
		kit.Numeric(func() string { return took(r().Time) }).Style(mono, rem(0.7), kept)
		meter(label, share, status, 0.75)
	})
}
