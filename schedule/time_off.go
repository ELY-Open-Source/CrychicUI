package schedule

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TimeOffStatus is where a leave request stands.
type TimeOffStatus uint8

const (
	Pending TimeOffStatus = iota
	Approved
	Declined
)

// TimeOffRequest is one leave request; Kind is optional.
type TimeOffRequest struct {
	ID, Name, Kind, Range string
	Status                TimeOffStatus
}

// TimeOffOptions word the list; Waiting takes a count.
type TimeOffOptions struct{ Title, Waiting, Pending, Approved, Declined string }

// TimeOff shows requests with status.
func TimeOff[V ui.ListValue[TimeOffRequest]](requests V, o TimeOffOptions) ui.Element {
	read := kit.List[TimeOffRequest](requests)
	if read == nil {
		panic("schedule: TimeOff needs requests")
	}
	def(&o.Title, "Time off")
	def(&o.Waiting, "%d pending")
	def(&o.Pending, "Pending")
	def(&o.Approved, "Approved")
	def(&o.Declined, "Declined")
	id := func(r TimeOffRequest) string { return r.ID }
	all := ui.NewMemoFunc(func() []TimeOffRequest {
		list := read()
		if len(list) == 0 {
			panic("schedule: TimeOff needs requests")
		}
		for _, request := range list {
			if request.Name == "" || request.Range == "" || request.Status > Declined {
				panic(fmt.Sprintf("schedule: TimeOff has an invalid request for %q", request.Name))
			}
		}
		kit.Unique(list, id, fmt.Sprintf("schedule: TimeOff %q", o.Title))
		return list
	}, nil)
	waiting := func() (n int) {
		for _, request := range all.Get() {
			if request.Status == Pending {
				n++
			}
		}
		return n
	}
	marks := [...]string{Pending: "clock", Approved: "circle-check", Declined: "circle-x"}
	texts := [...]string{Pending: o.Pending, Approved: o.Approved, Declined: o.Declined}
	colors := [...]s.Color{Pending: s.Palette.Warning, Approved: s.Palette.Success, Declined: s.Palette.Danger}
	return card().Children(func() {
		kit.CardHead("plane", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprintf(o.Waiting, waiting()) }, s.Palette.Warning)
		})
		ui.Column().BaseStyle(s.Padding(4, 0)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(all.Get, id, func(_ string, request func() TimeOffRequest) {
				name := func() string { return request().Name }
				status := func() TimeOffStatus { return request().Status }
				arrive(ui.Box().BaseStyle(rowBase).Style(filled, hovering)).Children(func() {
					face(name)
					ui.Column().Style(flexible).Children(func() {
						ui.Text(name).Style(rem(0.85), bold, oneLine)
						kit.Muted(func() string {
							if r := request(); r.Kind != "" {
								return r.Kind + " · " + r.Range
							}
							return request().Range
						}).Style(rem(0.7), oneLine)
					})
					badge(func() s.Color { return colors[status()] }, func() {
						ui.DynamicOn(status, func(v TimeOffStatus) {
							kit.Arrive(glyph(marks[v], 12), kit.From{Scale: 0.5, Fade: 1}, 0)
						})
						ui.Text(func() string { return texts[status()] }).ContentTransition(ui.ContentTransition{}).Style(rem(0.7), bold, kept)
					}).Style(eased)
				})
			})
		})
	})
}
