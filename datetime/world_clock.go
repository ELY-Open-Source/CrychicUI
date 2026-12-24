package datetime

import (
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Zone is a named place and its location.
type Zone struct {
	ID, Name string
	Location *time.Location
}

// WorldClockOptions tune a WorldClock.
type WorldClockOptions struct {
	// Same, Ahead and Behind describe offsets; two take hours.
	Same, Ahead, Behind string
}

var zoneRow = s.Of(line, s.Gap(12), s.Padding(8, 0))

// WorldClock lists zones with their local times and offsets.
func WorldClock[V ui.ListValue[Zone]](zones V, o WorldClockOptions) ui.Element {
	const bad = "datetime: WorldClock needs zones"
	read, id := kit.List[Zone](zones), func(z Zone) string { return z.ID }
	if read == nil {
		panic(bad)
	}
	list := ui.NewMemoFunc(func() []Zone {
		all := read()
		if len(all) == 0 {
			panic(bad)
		}
		for _, z := range all {
			if z.Name == "" || z.Location == nil {
				panic(fmt.Sprintf("datetime: WorldClock zone %q needs a name and a location", z.Name))
			}
		}
		kit.Unique(all, id, "datetime: WorldClock")
		return all
	}, nil)
	def(&o.Same, "Same time")
	def(&o.Ahead, "%s h ahead")
	def(&o.Behind, "%s h behind")
	where, now := regional(), every(time.Minute)
	return ui.Column().BaseStyle(s.Gap(4)).Style(wide).Children(func() {
		ui.For(list, id, func(z Zone) {
			at := func() time.Time { return now().In(z.Location) }
			i := slices.IndexFunc(list.Peek(), func(x Zone) bool { return x.ID == z.ID })
			row := ui.Row().BaseStyle(zoneRow).Style(wide)
			kit.Arrive(row, kit.From{Y: 8, Fade: 1}, time.Duration(i)*40*time.Millisecond).Children(func() {
				ui.Icon(func() *ui.SVG {
					if hour := at().Hour(); hour >= 6 && hour < 18 {
						return icon.Must("sun")
					}
					return icon.Must("moon")
				}).ContentTransition(ui.ContentTransition{}).Style(small, s.TextColor(s.Palette.TextMuted))
				ui.Column().Style(s.Grow(1)).Children(func() {
					ui.Text(z.Name).Style(s.FontWeight(500))
					kit.Muted(func() string {
						_, here := now().Zone()
						_, there := at().Zone()
						hours := strconv.FormatFloat(float64(there-here)/3600, 'f', -1, 64)
						switch {
						case there > here:
							return fmt.Sprintf(o.Ahead, hours)
						case there < here:
							return fmt.Sprintf(o.Behind, hours[1:])
						}
						return o.Same
					})
				})
				kit.Numeric(func() string { return where().write(at(), "jm") }).Style(s.FontWeight(600))
			})
		})
	})
}
