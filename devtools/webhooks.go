package devtools

import (
	"fmt"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Delivery is one webhook send; Status 0 means no response.
type Delivery struct {
	ID, Event, URL, When string
	Status, Attempts     int
}

// WebhooksOptions word the panel; Retry takes the event name.
type WebhooksOptions struct{ Title, Retry, Again, Attempt, Attempts, Timeout, Failing, Delivered string }

// Webhooks lists deliveries; Retry sets retry; cue Send.
func Webhooks[V ui.ListValue[Delivery]](deliveries V, retry *ui.Signal[string], o WebhooksOptions) ui.Element {
	def(&o.Title, "Webhooks")
	read, id := listed[Delivery](deliveries), func(d Delivery) string { return d.ID }
	now := checked(func() []Delivery {
		all := read()
		if retry == nil || len(all) == 0 {
			panic(fmt.Sprintf("devtools: Webhooks %q needs deliveries and a retry target", o.Title))
		}
		for _, d := range all {
			if d.Event == "" || d.URL == "" || d.Attempts < 1 || d.Status != 0 && (d.Status < 100 || d.Status > 599) {
				panic(fmt.Sprintf("devtools: Webhooks %q needs an event, URL, one attempt and a status of 0 or 100-599", d.ID))
			}
		}
		unique("Webhooks", column(all, id))
		return all
	})
	def(&o.Retry, "Retry %s")
	def(&o.Again, "Retry")
	def(&o.Attempt, "%d attempt")
	def(&o.Attempts, "%d attempts")
	def(&o.Timeout, "Timeout")
	def(&o.Failing, "%d failing")
	def(&o.Delivered, "All delivered")
	failing := func() (n int) {
		for _, d := range now.Get() {
			if failed(d) {
				n++
			}
		}
		return n
	}
	root := card(ui.RoleList)
	return root.Children(func() {
		kit.CardHead("webhook", o.Title, func() {
			kit.Chip(func() string {
				if failing() > 0 {
					return fmt.Sprintf(o.Failing, failing())
				}
				return o.Delivered
			}, func() s.Color {
				if failing() > 0 {
					return s.Palette.Danger
				}
				return s.Palette.Success
			})
		})
		ui.Column().BaseStyle(listBase).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(now.Get, id, func(k string, d func() Delivery) {
				at, bad := place(now.Get, id, k), func() bool { return failed(d()) }
				tint := s.Background(s.Palette.Danger.Alpha(0.05))
				arrive(hoverRow(rowBase).Style(s.When(bad, tint, s.Hover(tint)))).Children(func() {
					deliveryWords(d)
					deliveryStatus(d, bad, o)
					ui.Show(bad, func() {
						outline(func() string { return fmt.Sprintf(o.Retry, d().Event) }, o.Again, "rotate-cw", s.Palette.Accent, func() {
							retry.Set(k)
							root.SetChanged()
							sound.Play(sound.Send)
							kit.Log("Webhooks", "retry", "index", ui.Untrack(at), "attempts", ui.Untrack(d).Attempts)
						})
					})
				})
			})
		})
	})
}

// deliveryWords is a delivery's event, time and URL.
func deliveryWords(d func() Delivery) {
	ui.Column().BaseStyle(s.Gap(3)).Style(flexible).Children(func() {
		ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			tag(func() string { return d().Event }, always(s.Palette.Accent), 0.1, 0.7, 128)
			when := func() string { return d().When }
			given(when, func() { kit.Muted(when).Style(rem(0.68), thin) })
		})
		kit.Muted(func() string { return d().URL }).Style(mono, rem(0.7), fullLine)
	})
}

// deliveryStatus is the status chip over the attempts.
func deliveryStatus(d func() Delivery, bad func() bool, o WebhooksOptions) {
	ui.Column().BaseStyle(s.Gap(3), s.Align(s.End)).Style(kept).Children(func() {
		kit.Chip(func() string {
			if d().Status == 0 {
				return o.Timeout
			}
			return strconv.Itoa(d().Status)
		}, func() s.Color {
			if bad() {
				return s.Palette.Danger
			}
			return s.Palette.Success
		})
		kit.Muted(func() string {
			if d().Attempts == 1 {
				return fmt.Sprintf(o.Attempt, 1)
			}
			return fmt.Sprintf(o.Attempts, d().Attempts)
		}).Style(rem(0.65), kept)
	})
}

// failed says a delivery got no 2xx reply.
func failed(d Delivery) bool { return d.Status < 200 || d.Status > 299 }
