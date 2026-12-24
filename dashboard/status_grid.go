package dashboard

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Service is one service and status; Detail is a reading.
type Service struct {
	ID, Name, Detail string
	Status           Status
}

// StatusGridOptions word the card; States name each status.
type StatusGridOptions struct {
	Title, AllUp, Issue, Issues string
	States                      [3]string
}

var (
	servicesBase = s.Of(halves, s.Gap(8), s.Padding(12))
	serviceBase  = s.Of(across, s.Gap(10), s.Padding(10))
)

// StatusGrid shows services as colored cells under an overall state.
func StatusGrid[V ui.ListValue[Service]](services V, o StatusGridOptions) ui.Element {
	def(&o.Title, "Services")
	def(&o.AllUp, "All systems operational")
	def(&o.Issue, "%d issue")
	def(&o.Issues, "%d issues")
	nameStates(&o.States)
	list := listed(items[Service](services), func(v Service) string { return v.ID }, fmt.Sprintf("dashboard: StatusGrid %q", o.Title), func(all []Service) {
		if len(all) == 0 {
			panic("dashboard: StatusGrid needs services")
		}
		for _, v := range all {
			if v.Status > Down {
				panic(fmt.Sprintf("dashboard: StatusGrid service %q has an unknown status", v.Name))
			}
		}
		unique("StatusGrid", column(all, func(v Service) string { return v.Name }))
	})
	issues := ui.NewMemo(func() int {
		n := 0
		for _, v := range list.all.Get() {
			if v.Status != Up {
				n++
			}
		}
		return n
	})
	return card().Children(func() {
		kit.CardHead("server", o.Title, func() {
			kit.Chip(func() string {
				switch n := issues.Get(); n {
				case 0:
					return o.AllUp
				case 1:
					return fmt.Sprintf(o.Issue, n)
				default:
					return fmt.Sprintf(o.Issues, n)
				}
			}, func() s.Color { return statusInk(Status(min(issues.Get(), 2))) })
		})
		ui.Box().BaseStyle(servicesBase).Style(filled).Children(func() {
			arrive := kit.Stagger()
			list.each(func(_ string, service func() Service, _ func() int) {
				ink := func() s.Color { return statusInk(service().Status) }
				cell := ui.Box().BaseStyle(serviceBase).Style(s.MinWidth(0), s.Radius(kit.Radius(1)), eased, s.Dynamic(func() s.Attr {
					return s.Of(s.Background(ink().Alpha(0.08)), s.Hover(s.Background(ink().Alpha(0.14))))
				}))
				arrive(cell).Children(func() {
					glyph(func() string { return statusGlyph(service().Status) }, 16).ContentTransition(ui.ContentTransition{}).
						Style(s.TextColor(ink))
					ui.Column().BaseStyle(s.Gap(1)).Style(flexible).Children(func() {
						ui.Text(func() string { return service().Name }).Style(rem(0.85), bold, fullLine)
						kit.Muted(func() string {
							v := service()
							if v.Detail == "" {
								return o.States[v.Status]
							}
							return o.States[v.Status] + " · " + v.Detail
						}).ContentTransition(ui.ContentTransition{}).Style(rem(0.75), fullLine)
					})
				})
			})
		})
	})
}
