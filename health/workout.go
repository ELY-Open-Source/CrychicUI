package health

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Session is one workout; zero Kilometers or HeartRate hide them.
type Session struct {
	Kind, Icon        string
	When              time.Time
	Minutes, Calories int
	Kilometers        float64
	HeartRate         int
}

// WorkoutOptions word the stats; Units are min to bpm.
type WorkoutOptions struct {
	Date, Time, Distance, Energy, Heart, Pace string
	Units                                     [6]string
}

// workoutStat is a tile, told apart by its icon.
type workoutStat struct{ name, value, unit, mark string }

// Workout shows a finished workout with its stats.
func Workout(session func() Session, o WorkoutOptions) ui.Element {
	now := ui.NewMemo(func() (v Session) {
		if session != nil {
			v = session()
		}
		if strings.TrimSpace(v.Kind) == "" || v.Icon == "" || v.When.IsZero() || v.Minutes < 1 || v.Calories < 0 || v.HeartRate < 0 ||
			!(v.Kilometers == 0 || v.Kilometers >= 0.01 && v.Kilometers < 1e4) || v.Minutes > 24*60 {
			panic(fmt.Sprintf("health: Workout %q needs an icon, a time, 1 to 1440 minutes and stats of 0 or more", v.Kind))
		}
		return v
	})
	def(&o.Date, "Mon, Jan 2 · 15:04")
	def(&o.Time, "Time")
	def(&o.Distance, "Distance")
	def(&o.Energy, "Energy")
	def(&o.Heart, "Avg heart rate")
	def(&o.Pace, "Pace")
	for i, u := range [...]string{"min", "h", "km", "/km", "kcal", "bpm"} {
		def(&o.Units[i], u)
	}
	number := grouped()
	stats := func() []workoutStat { return workoutStats(now.Get(), o, number) }
	return card(stackBase).Role(ui.RoleGroup).Children(func() {
		ui.Box().BaseStyle(headBase).Style(filled).Children(func() {
			mark := tile(func() string { return now.Get().Icon }, always(s.Palette.Success), 11)
			kit.Arrive(mark, kit.From{Scale: 0.6, Fade: 1}, 0)
			ui.Column().BaseStyle(wordsBase).Style(flexible).Children(func() {
				ui.Text(func() string { return now.Get().Kind }).Style(rem(0.95), bold, fullLine)
				kit.Muted(func() string { return now.Get().When.Format(o.Date) }).Style(rem(0.72), fullLine)
			})
		})
		ui.Box().BaseStyle(s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(8)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(stats, func(v workoutStat) string { return v.mark }, func(mark string, stat func() workoutStat) {
				cell := ui.Column().BaseStyle(s.Gap(4), s.Padding(10)).
					Style(s.MinWidth(0), s.Radius(kit.Radius(1)), s.Background(s.Palette.SurfaceHover.Alpha(0.6)))
				arrive(cell).Children(func() {
					ui.Box().BaseStyle(pillBase).Style(filled, s.TextColor(s.Palette.TextMuted)).Children(func() {
						glyph(mark, 14)
						ui.Text(func() string { return stat().name }).Style(rem(0.68), restLine)
					})
					ui.Box().BaseStyle(across, s.Align(s.End), s.Gap(4)).Style(filled).Children(func() {
						kit.Numeric(func() string { return stat().value }).Style(rem(1.1), bold, s.MinWidth(0), s.SingleLine(true))
						kit.Muted(func() string { return stat().unit }).BaseStyle(s.MaxWidth(48)).Style(rem(0.68), kept, s.SingleLine(true))
					})
				})
			})
		})
	})
}

// workoutStats lists what v has, time first.
func workoutStats(v Session, o WorkoutOptions, number func(int) string) []workoutStat {
	all := []workoutStat{{o.Time, fmt.Sprint(v.Minutes), o.Units[0], "timer"}}
	if v.Minutes >= 60 {
		all[0] = workoutStat{o.Time, fmt.Sprintf("%d:%02d", v.Minutes/60, v.Minutes%60), o.Units[1], "timer"}
	}
	if v.Kilometers > 0 {
		pace := int(math.Round(float64(v.Minutes) * 60 / v.Kilometers))
		all = append(all, workoutStat{o.Distance, fmt.Sprintf("%.2f", v.Kilometers), o.Units[2], "route"},
			workoutStat{o.Pace, fmt.Sprintf("%d'%02d\"", pace/60, pace%60), o.Units[3], "gauge"})
	}
	all = append(all, workoutStat{o.Energy, number(v.Calories), o.Units[4], "flame"})
	if v.HeartRate > 0 {
		all = append(all, workoutStat{o.Heart, fmt.Sprint(v.HeartRate), o.Units[5], "heart"})
	}
	return all
}
