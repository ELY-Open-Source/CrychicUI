package finance

import (
	"fmt"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AllocationPart is one asset class share.
type AllocationPart struct {
	ID, Name string
	Share    float64
}

// pointed is the row under the pointer, if any.
type pointed struct {
	id string
	on bool
}

// points returns an OnHover handler that marks id in over.
func points(over *ui.Signal[pointed], id string) func(in bool) {
	leave := func() {
		if over.Peek().id == id {
			over.Set(pointed{})
		}
	}
	ui.OnCleanup(leave) // a removed row hears no OnHover(false)
	return func(in bool) {
		if in {
			over.Set(pointed{id, true})
		} else {
			leave()
		}
	}
}

// Allocation shows shares as a donut; hover lifts a class.
func Allocation[V ui.ListValue[AllocationPart]](label string, parts V) ui.Element {
	name := func(p AllocationPart) string { return p.Name }
	list := listed(parts, func(p AllocationPart) string { return p.ID }, fmt.Sprintf("finance: Allocation %q", label), func(all []AllocationPart) {
		if label == "" || len(all) == 0 {
			panic("finance: Allocation needs a label and parts")
		}
		total := 0.0
		for i, part := range all {
			if part.Name == "" || part.Share <= 0 || part.Share > 1 || !finite(part.Share) || twins(all, i, name) {
				panic(fmt.Sprintf("finance: Allocation %q part %q needs a unique name and a share in (0,1]", label, part.Name))
			}
			total += part.Share
		}
		if total > 1.0001 {
			panic(fmt.Sprintf("finance: Allocation %q shares exceed one", label))
		}
	})
	total := func() float64 { return list.sum(func(p AllocationPart) float64 { return p.Share }) }
	percent := func(p AllocationPart) string { return fmt.Sprintf("%.0f%%", 100*(p.Share/total())) }
	over := ui.NewSignal(pointed{})
	shown := func() AllocationPart {
		all := list.all.Get()
		if at := over.Get(); at.on && list.has(at.id) {
			return all[list.index(at.id)]
		}
		top := all[0]
		for _, p := range all {
			if p.Share > top.Share {
				top = p
			}
		}
		return top
	}
	return card(8).Label(label).Children(func() {
		kit.CardHead("chart-pie", label, nil)
		ui.Row().BaseStyle(across, s.Gap(16), s.Padding(12)).Style(filled).Children(func() {
			ui.Column().BaseStyle(s.Gap(2)).Style(rest).Children(func() {
				arrive := kit.Stagger()
				list.each(func(id string, part func() AllocationPart, at func() int) {
					item := ui.Row().BaseStyle(across, s.Gap(8), s.Padding(6, 8)).Style(filled, corners(), lit, eased).
						OnHover(points(over, id))
					arrive(item).Children(func() {
						dot(hue(at), 10)
						line(func() string { return part().Name }, 0.85).Style(rest)
						figure(func() string { return percent(part()) }, 0.85).Style(bold)
					})
				})
			})
			ring := ui.Box().BaseStyle(centered, s.Size(128)).Style(kept).Role(ui.RoleImage).Label(func() string {
				var names []string
				for _, p := range list.all.Get() {
					names = append(names, p.Name+" "+percent(p))
				}
				return strings.Join(names, ", ")
			})
			grow := drawIn(800 * time.Millisecond)
			ring.Children(func() {
				list.each(func(id string, _ func() AllocationPart, at func() int) {
					span := func() (start, part float64) {
						all := list.all.Get()
						if !list.has(id) {
							return 0, 0
						}
						for _, p := range all[:at()] {
							start += p.Share / total()
						}
						return start, all[at()].Share / total()
					}
					donutArc(span, func() bool { return over.Get() == pointed{id, true} }, at, func() bool { return list.count() > 1 }, grow)
				})
				ui.Column().BaseStyle(s.Align(s.Center), s.Gap(1)).Children(func() {
					figure(func() string { return percent(shown()) }, 1.3).Style(bold)
					line(func() string { return shown().Name }, 0.7).BaseStyle(s.MaxWidth(80)).Style(muted).ContentTransition(fading)
				})
			})
		})
	})
}

// donutArc draws a class's arc, thicker while lifted.
func donutArc(span func() (start, part float64), lifted func() bool, at func() int, gaps func() bool, grow *ui.Animated) {
	type arc struct {
		start, part, gap float32
		at               int
	}
	now := ui.NewMemo(func() arc {
		start, part := span()
		return arc{float32(start), float32(part), 0.006 * unit(gaps()), at()}
	})
	lift := ui.AnimateTo(func() float32 { return unit(lifted()) }, ui.Snappy)
	el := ui.Box().Style(s.Position(s.Absolute), s.Insets(0))
	el.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		a, k, u := now.Peek(), grow.Peek(), r.W/32
		if a.part == 0 {
			return
		}
		var path ui.Path
		path.Circle(r.X+r.W/2, r.Y+r.H/2, r.W/2-2.5*u)
		from := a.start*k + a.gap
		p.StrokePath(path.Trim(from, max(from, (a.start+a.part)*k-a.gap)), u*(3+1.5*lift.Peek()), palette(p.Theme(), a.at))
	}))
	repaint(el, now.Get)
	repaint(el, lift.Get)
	repaint(el, grow.Get)
}
