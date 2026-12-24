package files

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QuotaWarningOptions word the banner.
type QuotaWarningOptions struct {
	// Format words fullness, "%.0f" taking the percent.
	Format, Title, Of, Upgrade, Upgraded string
}

// QuotaWarning is a near-full storage banner with Upgrade; cue Warning.
func QuotaWarning(used, total func() int64, upgraded *ui.Signal[bool], o QuotaWarningOptions) ui.Element {
	const bad = "files: QuotaWarning needs usage within a positive total and bound state"
	if used == nil || total == nil || upgraded == nil {
		panic(bad)
	}
	type quota struct{ used, total int64 }
	now := checked(func() quota { return quota{used(), total()} }, func(q quota) bool {
		return q.used >= 0 && q.total > 0 && q.used <= q.total
	}, bad)
	def(&o.Format, "%.0f%% full")
	def(&o.Title, "Storage almost full")
	def(&o.Of, "of")
	def(&o.Upgrade, "Upgrade")
	def(&o.Upgraded, "Plan upgraded")
	share := func() float64 { return float64(now.Get().used) / float64(now.Get().total) }
	ink := func() s.Color {
		if upgraded.Get() {
			return s.Palette.Success
		}
		return s.Palette.Warning
	}
	faded := func(a float32) func() s.Color { return func() s.Color { return ink().Alpha(a) } }
	root := ui.Column().BaseStyle(s.Gap(10), s.Padding(12)).Role(ui.RoleStatus).Label(o.Title).
		Style(filled, smooth, s.Radius(kit.Radius(1)), s.Background(faded(0.08)), s.BorderWidth(1), s.BorderColor(faded(0.4)))
	return kit.Arrive(root, kit.From{Y: -8, Fade: 1}, 0).Children(func() {
		ui.Box().BaseStyle(across, s.Gap(10)).Style(filled).Children(func() {
			ui.Box().BaseStyle(center, s.Size(36, 36)).Style(round, s.Background(faded(0.16)), s.TextColor(ink)).Children(func() {
				swap(func() string {
					if upgraded.Get() {
						return "circle-check"
					}
					return "triangle-alert"
				}, 18)
			})
			ui.Column().BaseStyle(s.Gap(2)).Style(grown).Children(func() {
				ui.Text(func() string {
					if upgraded.Get() {
						return o.Upgraded
					}
					return o.Title
				}).Style(bold).ContentTransition(ui.ContentTransition{})
				ui.Box().BaseStyle(across, s.Gap(4)).Children(func() {
					sizeText(func() int64 { return now.Get().used }, 0.8)
					muted(o.Of, 0.8)
					sizeText(func() int64 { return now.Get().total }, 0.8)
					between(0.8)
					muted(func() string { return fmt.Sprintf(o.Format, 100*share()) }, 0.8, whole)
				})
			})
			ui.Show(func() bool { return !upgraded.Get() }, func() {
				b := press(o.Upgrade, s.Padding(6, 12), upgradeLook(), func() {
					if upgraded.Peek() {
						return
					}
					upgraded.Set(true)
					root.SetChanged()
					sound.Play(sound.Warning)
					kit.Log("QuotaWarning", "upgraded")
				})
				b.Style(kit.Pop).Children(func() { ui.Text(o.Upgrade).Style(bold, whole) })
			})
		})
		progressBar(fixed(o.Title), share, ink)
	})
}

// upgradeLook darkens the warning color toward the text on hover.
func upgradeLook() s.Attr {
	c := ui.Current()
	return s.Dynamic(func() s.Attr {
		t := c.Theme()
		return s.Of(s.Background(s.Palette.Warning), s.TextColor(s.Palette.Background),
			s.Hover(s.Background(t.Resolve(t.Warning).Mix(t.Resolve(t.Text), 0.15))))
	})
}
