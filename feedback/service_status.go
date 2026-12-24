package feedback

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ServiceState is operational, degraded or down.
type ServiceState uint8

// The three service states.
const (
	Operational ServiceState = iota
	Degraded
	Down
)

// Service is a name, state and uptime, 0 to 1.
type Service struct {
	// ID stays the same for the life of a service.
	ID, Name string
	State    ServiceState
	Uptime   float64
}

// ServiceStatusOptions tune a ServiceStatus.
type ServiceStatusOptions struct {
	// States name the three states; English when zero.
	States [3]string
	// Uptime writes the uptime percent; "%.2f%%" when empty.
	Uptime string
}

var (
	serviceBase  = s.Of(across, s.Gap(12), s.Padding(10, 12))
	serviceTints = [3]s.Color{s.Palette.Success, s.Palette.Warning, s.Palette.Danger}
)

func serviceID(v Service) string { return v.ID }

// ServiceStatus is service rows with status dots and uptime.
func ServiceStatus[V ui.ListValue[Service]](services V, o ServiceStatusOptions) ui.Element {
	needed("ServiceStatus", "", "services", services)
	all := tabled(services, "feedback: ServiceStatus", serviceID, func(list []Service) {
		names := make([]string, len(list))
		for i, v := range list {
			inUnit("ServiceStatus", v.Uptime)
			if v.Name == "" || slices.Contains(names[:i], v.Name) || v.State > Down {
				panic("feedback: ServiceStatus needs distinct names and known states")
			}
			names[i] = v.Name
		}
	})
	if len(all.Peek().ids) == 0 {
		panic("feedback: ServiceStatus needs services")
	}
	if o.States == ([3]string{}) {
		o.States = [3]string{"Operational", "Degraded", "Down"}
	}
	def(&o.Uptime, "%.2f%%")
	root := kit.Card().Style(filled, s.Gap(1)).Dividers(s.Rule{Width: 1, Color: s.Palette.Border})
	return root.Children(func() {
		rows(all, func(id string, now *ui.Memo[Service]) {
			name := func() string { return now.Get().Name }
			small := s.FontSize(kit.Rem(0.85))
			row := ui.Box().BaseStyle(serviceBase).Role(ui.RoleStatus).Label(name)
			delay := time.Duration(slices.Index(all.Peek().ids, id)) * 40 * time.Millisecond
			kit.Arrive(row, kit.From{Y: 8, Fade: 1}, delay).Children(func() {
				ui.Box().BaseStyle(s.Size(8, 8)).
					Style(s.Radius(999), eased, s.Background(func() s.Color { return serviceTints[now.Get().State] }))
				ui.Text(name).Style(s.Grow(1))
				kit.Muted(func() string { return o.States[now.Get().State] }).ContentTransition(ui.ContentTransition{}).Style(small)
				kit.Numeric(func() string { return fmt.Sprintf(o.Uptime, now.Get().Uptime*100) }).
					BaseStyle(s.MinWidth(64)).Style(small, s.TextAlign(s.End))
			})
		})
	})
}
