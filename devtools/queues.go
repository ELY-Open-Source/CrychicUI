package devtools

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Queue is one job queue; Oldest is the longest wait.
type Queue struct {
	Name    string
	Depth   int64
	Workers int
	Oldest  time.Duration
}

// ink warns from warn and alarms without workers.
func (q Queue) ink(warn int64) s.Color {
	switch {
	case q.Workers == 0 && q.Depth > 0:
		return s.Palette.Danger
	case q.Depth >= warn:
		return s.Palette.Warning
	}
	return s.Palette.Accent
}

// QueuesOptions word the panel; Warn is the depth that warns.
type QueuesOptions struct {
	Title, Worker, Workers, Oldest, Waiting string
	Warn                                    int64
}

// backlog is the queues with their total and greatest depth.
type backlog struct {
	queues         []Queue
	total, deepest int64
}

// Queues lists job queues with their depth.
func Queues[V ui.ListValue[Queue]](queues V, o QueuesOptions) ui.Element {
	def(&o.Title, "Queues")
	read, name := listed[Queue](queues), func(q Queue) string { return q.Name }
	now := checked(func() backlog {
		v := backlog{queues: read()}
		if len(v.queues) == 0 || o.Warn < 0 {
			panic(fmt.Sprintf("devtools: Queues %q needs queues and a non-negative warning depth", o.Title))
		}
		for _, q := range v.queues {
			if q.Depth < 0 || q.Workers < 0 || q.Oldest < 0 {
				panic(fmt.Sprintf("devtools: Queues %q needs non-negative depth, workers and wait", q.Name))
			}
			if q.Depth > math.MaxInt64-v.total {
				panic(fmt.Sprintf("devtools: Queues %q total depth overflows", o.Title))
			}
			v.total += q.Depth
			v.deepest = max(v.deepest, q.Depth)
		}
		unique("Queues", column(v.queues, name))
		return v
	})
	def(&o.Worker, "%d worker")
	def(&o.Workers, "%d workers")
	def(&o.Oldest, "oldest %s")
	def(&o.Waiting, "%s waiting")
	if o.Warn == 0 {
		o.Warn = 1000
	}
	number := numbers()
	return card(ui.RoleList).Children(func() {
		kit.CardHead("inbox", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprintf(o.Waiting, number(now.Get().total)) }, s.Palette.Accent)
		})
		ui.Column().BaseStyle(listBase).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(func() []Queue { return now.Get().queues }, name, func(k string, q func() Queue) {
				arrive(hoverRow(rowBase)).Children(func() {
					queueWords(k, q, o)
					ui.Column().BaseStyle(s.Width(96), s.Gap(4), s.Align(s.End)).Style(kept).Children(func() {
						ink := func() s.Color { return q().ink(o.Warn) }
						kit.Numeric(func() string { return number(q().Depth) }).BaseStyle(s.MaxWidth(96)).
							Style(rem(0.95), bold, kept, s.SingleLine(true), s.TextColor(ui.AnimateColorTo(ink, ui.Snappy).Get))
						meter(k, func() float64 { return part(float64(q().Depth), float64(now.Get().deepest)) }, ink, 1.25)
					})
				})
			})
		})
	})
}

// queueWords is a queue's name, workers and longest wait.
func queueWords(name string, q func() Queue, o QueuesOptions) {
	ui.Column().BaseStyle(wordBase).Style(flexible).Children(func() {
		ui.Text(name).Style(mono, rem(0.8), bold, fullLine)
		ui.Box().BaseStyle(metaBase).Style(filled).Children(func() {
			ui.Text(func() string {
				if q().Workers == 1 {
					return fmt.Sprintf(o.Worker, 1)
				}
				return fmt.Sprintf(o.Workers, q().Workers)
			}).Style(rem(0.7), muted, kept, s.When(func() bool { return q().Workers == 0 }, s.TextColor(s.Palette.Danger)))
			ui.Show(func() bool { return q().Depth > 0 }, func() {
				dot()
				kit.Muted(func() string { return fmt.Sprintf(o.Oldest, wait(q().Oldest)) }).Style(rem(0.7), thin)
			})
		})
	})
}

// wait formats a queue wait in fitting units.
func wait(d time.Duration) string {
	if d < time.Minute {
		return took(d)
	}
	return span(int64(d / time.Second))
}
