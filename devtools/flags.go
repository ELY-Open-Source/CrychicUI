package devtools

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Flag is one feature flag; Rollout is a percent.
type Flag struct {
	Key, Description string
	On               bool
	Rollout          int
}

// FlagsOptions word the panel; Count and Rollout are formats.
type FlagsOptions struct{ Title, Count, Rollout string }

// Flags toggles feature flags; cue Toggle.
func Flags(flags *ui.Signal[[]Flag], o FlagsOptions) ui.Element {
	key := func(f Flag) string { return f.Key }
	now := checked(func() []Flag {
		if flags == nil || len(flags.Get()) == 0 {
			panic("devtools: Flags needs flags")
		}
		for _, f := range flags.Get() {
			if f.Rollout < 0 || f.Rollout > 100 {
				panic(fmt.Sprintf("devtools: Flags %q rollout %d is outside 0..100", f.Key, f.Rollout))
			}
		}
		unique("Flags", column(flags.Get(), key))
		return flags.Get()
	})
	def(&o.Title, "Feature flags")
	def(&o.Count, "%d of %d on")
	def(&o.Rollout, "%d%%")
	on := func() (n int) {
		for _, f := range now.Get() {
			if f.On {
				n++
			}
		}
		return n
	}
	root := card(ui.RoleGroup)
	return root.Children(func() {
		kit.CardHead("flag", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprintf(o.Count, on(), len(now.Get())) }, s.Palette.Accent)
		})
		ui.Column().BaseStyle(s.Padding(6)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(now.Get, key, func(k string, f func() Flag) {
				at := place(flags.Get, key, k)
				row := kit.Press(ui.ButtonBase().BaseStyle(across, s.Gap(12), s.Padding(10, 8)).Style(rowLook, s.Radius(kit.Radius(1))))
				row.Label(k).Role(ui.RoleSwitch).Checked(func() bool { return f().On }).Group().OnClick(func() {
					i, all := ui.Untrack(at), slices.Clone(flags.Peek())
					if i < 0 {
						return
					}
					all[i].On = !all[i].On
					flags.Set(all)
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("Flags", "toggled", "index", i, "on", all[i].On)
				})
				arrive(row).Children(func() { flagRow(k, f, o) })
			})
		})
	})
}

// flagRow is a flag's words, rollout and switch.
func flagRow(key string, f func() Flag, o FlagsOptions) {
	ui.Column().BaseStyle(wordBase).Style(flexible).Children(func() {
		ui.Text(key).Style(mono, rem(0.8), bold, fullLine)
		about := func() string { return f().Description }
		given(about, func() { kit.Muted(about).Style(rem(0.75), filled) })
	})
	ui.Column().BaseStyle(s.Width(64), s.Gap(3), s.Align(s.End)).Style(kept).Children(func() {
		text := func() string { return fmt.Sprintf(o.Rollout, f().Rollout) }
		kit.Numeric(text).Style(rem(0.7), muted, kept)
		meter(text, func() float64 { return float64(f().Rollout) / 100 }, func() s.Color {
			if f().On {
				return s.Palette.Accent
			}
			return s.Palette.TextMuted
		}, 1)
	})
	track(func() bool { return f().On })
}

// track is a switch drawing with a sliding knob.
func track(on func() bool) {
	over := blend(s.Palette.SurfaceHover, s.Palette.Border, 0.6)
	b := ui.Box().BaseStyle(s.Width(36), s.Height(20)).Style(kept, round, snappy, s.Background(s.Palette.SurfaceHover),
		s.Dynamic(func() s.Attr { return s.GroupHover(s.Background(over())) }),
		s.When(on, s.Background(s.Palette.Accent), s.GroupHover(s.Background(s.Palette.Accent))))
	x := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Snappy)
	paints(b, 999, func() { x.Get() }, func(p *ui.Painter, r ui.Rect) {
		pad := r.H / 10
		d := r.H - 2*pad
		p.Fill(ui.Rect{X: r.X + pad + x.Peek()*(r.W-r.H), Y: r.Y + pad, W: d, H: d}, s.Palette.Background, d/2)
	})
}
