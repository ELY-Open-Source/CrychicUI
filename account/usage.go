package account

import (
	"fmt"
	"math"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Resource is one metered account resource; Icon is optional.
type Resource struct {
	ID, Name, Unit, Icon string
	Used, Limit          float64
}

// UsageOptions word the card; Format takes used, limit and unit.
type UsageOptions struct{ Title, Format, Over string }

// Usage shows usage meters by resource.
func Usage[V ui.ListValue[Resource]](resources V, o UsageOptions) ui.Element {
	const bad = "account: Usage needs resources"
	read := kit.List[Resource](resources)
	if read == nil {
		panic(bad)
	}
	all := listed("Usage", read, func(r Resource) string { return r.ID }, func(list []Resource) {
		if len(list) == 0 {
			panic(bad)
		}
		for _, r := range list {
			r.check()
		}
		unique("Usage", column(list, func(r Resource) string { return r.Name }))
	})
	def(&o.Title, "Usage this month")
	def(&o.Format, "%s of %s %s")
	def(&o.Over, "Over limit")
	return card().Role(ui.RoleGroup).Children(func() {
		kit.CardHead("gauge", o.Title, nil)
		ui.Column().BaseStyle(s.Gap(14), s.Padding(16)).Style(filled).Children(func() {
			stagger := kit.Stagger()
			all.each(func(_ string, item func() Resource) {
				stagger(ui.Column().BaseStyle(s.Gap(6)).Style(filled)).Children(func() { usage(item, o) })
			})
		})
	})
}

func (r Resource) share() float64 { return r.Used / r.Limit }

// check panics on amounts that no meter shows.
func (r Resource) check() {
	if r.Unit == "" || r.Used < 0 || r.Limit <= 0 || !finite(r.Used) || !finite(r.Limit) {
		panic(fmt.Sprintf("account: Usage %q needs a unit, a used amount of at least 0 and a positive limit", r.Name))
	}
	if !finite(r.share()) {
		panic(fmt.Sprintf("account: Usage %q share overflows", r.Name))
	}
	if !finite(math.Round(r.share() * 100)) {
		panic(fmt.Sprintf("account: Usage %q percent overflows", r.Name))
	}
}

// percent rounds, but reads 100% only at the limit.
func (r Resource) percent() string {
	pct := math.Round(r.share() * 100)
	if r.share() < 1 {
		pct = min(pct, 99)
	}
	return strconv.FormatFloat(pct, 'f', 0, 64) + "%"
}

func (r Resource) ink() s.Color {
	switch share := r.share(); {
	case share >= 1:
		return s.Palette.Danger
	case share >= 0.8:
		return s.Palette.Warning
	}
	return s.Palette.Accent
}

// usage is a resource's name and amounts over its meter.
func usage(item func() Resource, o UsageOptions) {
	ink := func() s.Color { return item().ink() }
	ui.Row().BaseStyle(row, s.Gap(8)).Style(filled).Children(func() {
		ui.Icon(func() *ui.SVG {
			mark := item().Icon
			def(&mark, "gauge")
			return icon.Must(mark)
		}).Style(s.Size(16), kept, muted)
		ui.Text(func() string { return item().Name }).BaseStyle(s.MinWidth(80)).Style(size(0.85), bold, s.Grow(1), s.SingleLine(true))
		kit.Numeric(func() string {
			r := item()
			used, limit := strconv.FormatFloat(r.Used, 'g', -1, 64), strconv.FormatFloat(r.Limit, 'g', -1, 64)
			return fmt.Sprintf(o.Format, used, limit, r.Unit)
		}).Style(size(0.78), muted, single)
	})
	meter(func() float32 { return float32(min(1, item().share())) }, ink)
	ui.Row().BaseStyle(row, s.Gap(8)).Style(filled).Children(func() {
		kit.Numeric(func() string { return item().percent() }).Style(size(0.72), bold, s.Grow(1), eased, s.TextColor(ink))
		ui.Show(func() bool { return item().share() > 1 }, func() { kit.Chip(o.Over, s.Palette.Danger) })
	})
}
