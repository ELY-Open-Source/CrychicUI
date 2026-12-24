package desktop

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BatteryItemOptions mark charging and format the percent.
type BatteryItemOptions struct {
	// Charging follows; nil is on battery.
	Charging func() bool
	Percent  string
}

var batteryBase = s.Of(across, s.Gap(6), s.Padding(4, 8))

// BatteryItem is a menu bar battery with its charge.
func BatteryItem[V ui.FloatValue](level V, o BatteryItemOptions) ui.Element {
	def(&o.Percent, "%d%%")
	at, charging := shared("BatteryItem", o.Percent, level), optional(o.Charging)
	charge := func() string { return fmt.Sprintf(o.Percent, percent(at.Get())) }
	fill := ui.AnimateTo(at.Get, ui.Smooth)
	ink := ui.AnimateColorTo(func() s.Color {
		switch v := at.Get(); {
		case charging():
			return s.Palette.Success
		case v < 0.2:
			return s.Palette.Danger
		}
		return s.Palette.Text
	}, ui.Snappy)
	root := ui.Box().BaseStyle(batteryBase).Style(rounded(1)).Role(ui.RoleMeter).Label(charge).
		Range(0, 1, func() float64 { return float64(at.Get()) })
	kit.Arrive(root, kit.From{Y: -4, Fade: 1}, 0)
	return root.Children(func() {
		ui.Text(charge).ContentTransition(fades).BaseStyle(s.MaxWidth(80)).Style(rem(0.76), hugging)
		cell := ui.Box().BaseStyle(middle, size(7, 3.5)).Style(kept)
		cell.Draw(func(p *ui.Painter, r ui.Rect) {
			t := p.Theme()
			shell := s.Palette.TextMuted.Alpha(0.5)
			body := ui.Rect{X: r.X, Y: r.Y, W: r.W - t.Space(0.75), H: r.H}
			p.Fill(body, shell, t.Space(0.75))
			p.Fill(ui.Rect{X: body.X + 1, Y: body.Y + 1, W: body.W - 2, H: body.H - 2}, s.Palette.Background, t.Space(0.5))
			p.Fill(ui.Rect{X: body.X + 2, Y: body.Y + 2, W: (body.W - 4) * fill.Peek(), H: body.H - 4}, ink.Peek(), t.Space(0.25))
			p.Fill(ui.Rect{X: r.X + r.W - t.Space(0.5), Y: r.Y + r.H*0.3, W: t.Space(0.5), H: r.H * 0.4}, shell, t.Space(0.25))
		})
		repaint(cell, func() { fill.Get(); ink.Get() })
		cell.Children(func() {
			ui.Show(charging, func() {
				kit.Arrive(glyph("zap", 10).Style(s.TextColor(s.Palette.Text)), kit.From{Scale: 0.5, Fade: 1}, 0)
			})
		})
	})
}

// percent is never 100 before full, never 0 above empty.
func percent(level float32) int {
	p := int(math.Round(float64(level) * 100))
	if level < 1 {
		p = min(p, 99)
	}
	if level > 0 {
		p = max(p, 1)
	}
	return p
}
