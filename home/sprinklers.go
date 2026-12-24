package home

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Zone is one sprinkler zone and its run length.
type Zone struct {
	ID, Name string
	Minutes  int
}

// SprinklersOptions word the zones; Run and Stop take the name.
type SprinklersOptions struct{ Title, Run, Stop, Length, Left string }

var (
	zoneBase = s.Of(s.Gap(8), s.Padding(10, 12))
	runBase  = s.Of(row, s.Justify(s.Center), s.Padding(6, 12))
	runLook  = s.Of(kept, pill, s.BorderWidth(1), s.BorderColor(s.Palette.Border))
)

// Sprinklers runs one zone with a countdown; cue Toggle.
func Sprinklers[V ui.ListValue[Zone]](zones V, running *ui.Signal[string], o SprinklersOptions) ui.Element {
	def(&o.Title, "Sprinklers")
	def(&o.Run, "Run %s")
	def(&o.Stop, "Stop %s")
	def(&o.Length, "%d min")
	def(&o.Left, "%s left")
	text := fmt.Sprintf("home: Sprinklers %q needs zones and a running name among them", o.Title)
	read := kit.List[Zone](zones)
	if read == nil || running == nil {
		panic(text)
	}
	id := func(z Zone) string { return z.ID }
	list := listed(read, id, fmt.Sprintf("home: Sprinklers %q", o.Title), func(all []Zone) {
		for _, z := range all {
			if z.Minutes < 1 || z.Minutes > 120 {
				panic(fmt.Sprintf("home: Sprinklers zone %q needs 1 to 120 minutes", z.Name))
			}
		}
		ids, now := column(all, id), running.Get()
		if len(all) == 0 || now != "" && !slices.Contains(ids, now) {
			panic(text)
		}
		unique("Sprinklers", column(all, func(z Zone) string { return z.Name }))
		if slices.Contains(ids, "") {
			unique("Sprinklers", ids) // blank stands for no zone
		}
	})
	index := func(id string) int {
		return slices.IndexFunc(list.all.Peek(), func(z Zone) bool { return z.ID == id })
	}
	root := card().Role(ui.RoleList)
	left := countdown(running, func(id string) time.Duration {
		return time.Duration(list.all.Peek()[index(id)].Minutes) * time.Minute
	}, func(id string) {
		running.Set("")
		root.SetChanged()
		kit.Log("Sprinklers", "finished", "zone", index(id))
	})
	return root.Children(func() {
		kit.CardHead("sprout", o.Title, nil)
		ui.Column().BaseStyle(s.Padding(6, 0)).Style(filled).Children(func() {
			stagger := kit.Stagger()
			list.each(func(id string, zone func() Zone) {
				on := func() bool { return running.Get() == id }
				line := ui.Column().BaseStyle(zoneBase).Role(ui.RoleListItem).
					Style(filled, eased, s.Background(pick(on, s.Palette.Accent.Alpha(0.06), s.Palette.Accent.Alpha(0))))
				stagger(line).Children(func() {
					zoneRow(zone, on, left, o, func() {
						if on := running.Peek() == id; on {
							running.Set("")
						} else {
							running.Set(id)
						}
						root.SetChanged()
						kit.Log("Sprinklers", "run", "zone", index(id), "on", running.Peek() == id)
					})
					ui.Show(on, func() {
						meter(func() float32 { return float32(left.Get()) / float32(zone().Minutes*60) })
					})
				})
			})
		})
	})
}

// zoneRow is a zone's name, time and button.
func zoneRow(zone func() Zone, on func() bool, left *ui.Signal[int64], o SprinklersOptions, act func()) {
	ui.Row().BaseStyle(lineBase).Style(filled).Children(func() {
		tile(always("droplets"), always(s.Palette.Accent), 9, on)
		heading(func() string { return zone().Name }, 0.84, 1, func() {
			kit.Numeric(func() string {
				if !on() {
					return fmt.Sprintf(o.Length, zone().Minutes)
				}
				return fmt.Sprintf(o.Left, fmt.Sprintf("%d:%02d", left.Get()/60, left.Get()%60))
			}).Style(s.FontSize(kit.Rem(0.72)), filled, s.MinWidth(0), s.SingleLine(true),
				s.TextColor(pick(on, s.Palette.Accent, s.Palette.TextMuted)))
		})
		b := kit.Press(ui.ButtonBase().BaseStyle(runBase).Label(func() string { return fmt.Sprintf(pick(on, o.Stop, o.Run)(), zone().Name) }).
			Style(runLook, s.TextColor(pick(on, s.Palette.AccentText, s.Palette.Text)),
				fill(s.Palette.Background, s.Palette.SurfaceHover, 1, on, 1)))
		kit.OnClick(b, sound.Toggle, act).Children(func() { swap(pick(on, "square", "play"), 14) })
	})
}

// countdown is the seconds left; done hears its end.
func countdown(running *ui.Signal[string], length func(id string) time.Duration, done func(id string)) *ui.Signal[int64] {
	c, left, cancel := ui.Current(), ui.NewSignal(int64(0)), func() {}
	ui.OnCleanup(func() { cancel() })
	ui.Watch(running.Get, func(id, _ string) {
		cancel()
		if id == "" {
			return
		}
		end := c.Now().Add(length(id))
		var tick func()
		tick = func() {
			rest := end.Sub(c.Now())
			if rest <= 0 {
				done(id)
				return
			}
			secs := int64((rest + time.Second - 1) / time.Second)
			left.Set(secs)
			cancel = c.After(rest-time.Duration(secs-1)*time.Second+time.Millisecond, tick)
		}
		tick()
	})
	return left
}
