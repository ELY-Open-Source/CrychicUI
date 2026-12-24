package finance

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CardControlsOptions word the card; notes sit under each switch.
type CardControlsOptions struct{ Title, Freeze, FreezeNote, Online, OnlineNote, Limit, Frozen string }

// CardControls switches freeze and online, sets a limit; cue Toggle.
func CardControls(frozen, online *ui.Signal[bool], limit *ui.Signal[float64], currency string, o CardControlsOptions) ui.Element {
	const bad = "finance: CardControls needs states, a 0–10000 limit and a currency"
	if frozen == nil || online == nil || limit == nil || currency == "" {
		panic(bad)
	}
	most := checked(func() float64 {
		v := limit.Get()
		if !(v >= 0 && v <= 10000) {
			panic(bad)
		}
		return v
	})
	def(&o.Title, "Card controls")
	def(&o.Freeze, "Freeze card")
	def(&o.FreezeNote, "Block all new payments")
	def(&o.Online, "Online payments")
	def(&o.OnlineNote, "Allow web and in-app purchases")
	def(&o.Limit, "Spending limit")
	def(&o.Frozen, "Frozen")
	root := card(8)
	return root.Children(func() {
		kit.CardHead("credit-card", o.Title, func() {
			ui.Show(frozen, func() { kit.Arrive(kit.Chip(o.Frozen, s.Palette.Accent), popping, 0) })
		})
		ui.Column().BaseStyle(s.Gap(4), s.Padding(8)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			for i, item := range []struct {
				name, note, mark string
				value            *ui.Signal[bool]
			}{{o.Freeze, o.FreezeNote, "snowflake", frozen}, {o.Online, o.OnlineNote, "globe", online}} {
				b := kit.Press(ui.ButtonBase().BaseStyle(across, s.Gap(12), s.Padding(8)).Style(filled, corners(), lit)).
					Label(item.name).Checked(item.value).OnClick(func() {
					item.value.Set(!item.value.Peek())
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("CardControls", "toggled", "control", i, "value", item.value.Peek())
				})
				arrive(b).Children(func() {
					tile(item.mark, hue(always(i)), 10)
					stack(2, func() {
						line(item.name, 0.85).Style(bold, filled)
						line(item.note, 0.75).Style(muted, filled)
					})
					toggle(item.value.Get)
				})
			}
			ui.Column().BaseStyle(s.Gap(8), s.Padding(8)).Style(filled).Children(func() {
				row(12, func() {
					tile("gauge", hue(always(2)), 10)
					line(o.Limit, 0.85).Style(bold, rest)
					money(most.Get, currency, 1).Style(bold, kept)
				})
				kit.OnChange(ui.Slider(limit, 0, 10000).Label(o.Limit).Style(filled).OnChange(func() {
					root.SetChanged()
					kit.Log("CardControls", "limit", "value", limit.Peek())
				}), sound.Tick)
			})
		})
	})
}

// toggle draws a switch track whose knob slides.
func toggle(on func() bool) {
	c := ui.Current()
	track := ui.Box().BaseStyle(s.Size(36, 20)).Style(kept, pill)
	x := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Snappy)
	ink := ui.AnimateColorTo(func() s.Color {
		t := c.Theme()
		return t.Resolve(pick(on, t.Accent, t.SurfaceHover)())
	}, ui.Snappy)
	track.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, ink.Peek(), 999)
		in := r.H / 10
		d := r.H - 2*in
		p.Fill(ui.Rect{X: r.X + in + (r.W-r.H)*x.Peek(), Y: r.Y + in, W: d, H: d}, s.Palette.Background, 999)
	}))
	repaint(track, x.Get)
	repaint(track, ink.Get)
}
