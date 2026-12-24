package devtools

import (
	"fmt"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CronJob is one scheduled job; Failed marks its last run.
type CronJob struct {
	Name, Schedule string
	Next           time.Time
	Paused, Failed bool
}

// CronOptions word the panel; Next takes a time left.
type CronOptions struct{ Title, Next, Due, Paused, Failed string }

// Cron lists scheduled jobs counting down to their next run.
func Cron[V ui.ListValue[CronJob]](jobs V, o CronOptions) ui.Element {
	def(&o.Title, "Scheduled jobs")
	read, name := listed[CronJob](jobs), func(j CronJob) string { return j.Name }
	now := checked(func() []CronJob {
		all := read()
		if len(all) == 0 {
			panic(fmt.Sprintf("devtools: Cron %q needs jobs", o.Title))
		}
		for _, j := range all {
			if strings.TrimSpace(j.Schedule) == "" || !j.Paused && j.Next.IsZero() {
				panic(fmt.Sprintf("devtools: Cron %q needs a schedule, and a next run unless paused", j.Name))
			}
		}
		unique("Cron", column(all, name))
		return all
	})
	def(&o.Next, "in %s")
	def(&o.Due, "Due now")
	def(&o.Paused, "Paused")
	def(&o.Failed, "Last run failed")
	return card(ui.RoleList).Children(func() {
		kit.CardHead("calendar-clock", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprint(len(now.Get())) }, s.Palette.Accent)
		})
		ui.Column().BaseStyle(listBase).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(now.Get, name, func(_ string, job func() CronJob) {
				arrive(hoverRow(rowBase)).Children(func() { cronRow(job, o) })
			})
		})
	})
}

// cronRow is a job's tile, schedule and time left.
func cronRow(job func() CronJob, o CronOptions) {
	tile("clock", func() s.Color {
		switch j := job(); {
		case j.Paused:
			return s.Palette.TextMuted
		case j.Failed:
			return s.Palette.Danger
		}
		return s.Palette.Accent
	}, 8)
	ui.Column().BaseStyle(wordBase).Style(flexible).Children(func() {
		ui.Text(func() string { return job().Name }).Style(mono, rem(0.8), bold, fullLine)
		ui.Box().BaseStyle(metaBase).Style(filled).Children(func() {
			kit.Muted(func() string { return job().Schedule }).BaseStyle(s.MaxWidth(112)).Style(mono, rem(0.68), kept, s.SingleLine(true))
			ui.Show(func() bool { return job().Failed }, func() {
				dot()
				ui.Text(o.Failed).Style(rem(0.68), thin, s.TextColor(s.Palette.Danger))
			})
		})
	})
	ui.Show(func() bool { return job().Paused }, func() {
		kit.Chip(o.Paused, s.Palette.TextMuted)
	}, func() {
		left := countdown(func() time.Time { return job().Next })
		tone := ui.AnimateColorTo(func() s.Color {
			if left.Get() == 0 {
				return s.Palette.Warning
			}
			return s.Palette.Text
		}, ui.Snappy)
		kit.Numeric(func() string {
			if left.Get() == 0 {
				return o.Due
			}
			return fmt.Sprintf(o.Next, span(left.Get()))
		}).Style(mono, rem(0.75), bold, kept, s.TextColor(tone.Get))
	})
}
