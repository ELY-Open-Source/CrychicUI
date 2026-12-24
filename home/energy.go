package home

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EnergyUse is the use of one period, a bar.
type EnergyUse struct {
	ID, Label string
	Value     float64
}

// EnergyOptions word the chart.
type EnergyOptions struct{ Title, Unit, Peak string }

var (
	chartBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(3), s.Height(104))
	peakBase  = s.Of(row, s.Padding(1, 8), s.MaxWidth(160))
)

// energyTotals sums a list; peak is its highest use.
type energyTotals struct {
	peak EnergyUse
	sum  float64
}

// Energy charts energy use per period; hover reads a bar.
func Energy[V ui.ListValue[EnergyUse]](use V, o EnergyOptions) ui.Element {
	def(&o.Title, "Energy today")
	def(&o.Unit, "kWh")
	def(&o.Peak, "Peak %s")
	short := fmt.Sprintf("home: Energy %q needs 2 to 48 values, each with a label", o.Title)
	read := kit.List[EnergyUse](use)
	if read == nil {
		panic(short)
	}
	label := func(u EnergyUse) string { return u.Label }
	list := listed(read, func(u EnergyUse) string { return u.ID }, fmt.Sprintf("home: Energy %q", o.Title), func(all []EnergyUse) {
		if len(all) < 2 || len(all) > 48 {
			panic(short)
		}
		unique("Energy", column(all, label))
		for _, u := range all {
			if !(u.Value >= 0 && u.Value <= 1e6) {
				panic(fmt.Sprintf("home: Energy %q value %q must be 0 to 1e6", o.Title, u.Label))
			}
		}
	})
	totals := ui.NewMemo(func() energyTotals {
		all := list.all.Get()
		t := energyTotals{peak: all[0]}
		for _, u := range all {
			if u.Value > t.peak.Value {
				t.peak = u
			}
			t.sum += u.Value
		}
		return t
	})
	return card().Role(ui.RoleGroup).Children(func() {
		kit.CardHead("zap", o.Title, func() {
			// A bounded chip: long labels truncate, the title keeps room.
			ui.Row().BaseStyle(peakBase).Style(s.MinWidth(0), pill, s.Background(s.Palette.Warning.Alpha(0.12))).Children(func() {
				line(func() string { return fmt.Sprintf(o.Peak, totals.Get().peak.Label) }, 0.7).
					Style(bold, s.TextColor(s.Palette.Warning))
			})
		})
		ui.Column().BaseStyle(s.Gap(4), s.Padding(12)).Style(filled).Children(func() {
			over := ui.NewSignal(hovered{})
			energyBars(o.Title, list, totals, over)
			energyAxis(list)
			energyReading(list, totals, over, o)
		})
	})
}

// hovered is the bar under the pointer, if any.
type hovered struct {
	id string
	on bool
}

func energyBars(title string, list rows[EnergyUse], totals *ui.Memo[energyTotals], over *ui.Signal[hovered]) {
	rise := ui.Keyframes([]ui.Keyframe{{}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	ui.Row().BaseStyle(chartBase).Style(filled).Role(ui.RoleImage).Label(title).Children(func() {
		list.each(func(id string, item func() EnergyUse) {
			h := ui.AnimateTo(func() float32 { return float32(item().Value / math.Max(totals.Get().peak.Value, 1e-9)) }, ui.Smooth)
			ink := ui.AnimateColorTo(func() s.Color {
				base := s.Palette.Accent
				if totals.Get().peak.ID == id {
					base = s.Palette.Warning
				}
				return base.Alpha(0.5 + 0.5*unit(over.Get() == hovered{id, true}))
			}, ui.Snappy)
			leave := func() {
				if over.Peek().id == id {
					over.Set(hovered{})
				}
			}
			ui.OnCleanup(leave) // a removed bar hears no OnHover(false)
			bar := ui.Box().Style(share, s.Height(s.Fill)).OnHover(func(in bool) {
				if in {
					over.Set(hovered{id, true})
				} else {
					leave()
				}
			})
			bar.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				least := r.H / 52
				bh := max(least, r.H*h.Peek()*rise.Peek())
				p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - bh, W: r.W, H: bh}, ink.Peek(), least)
			}))
			repaint(bar, h.Get)
			repaint(bar, rise.Get)
			repaint(bar, ink.Get)
		})
	})
}

// energyAxis names the first, middle and last bar.
func energyAxis(list rows[EnergyUse]) {
	ui.Row().BaseStyle(row, s.Gap(4)).Style(filled).Children(func() {
		for i, align := range [...]s.Alignment{s.Start, s.Center, s.End} {
			line(func() string {
				all := list.all.Get()
				return all[[...]int{0, len(all) / 2, len(all) - 1}[i]].Label
			}, 0.62).Style(muted, share, s.TextAlign(align))
		}
	})
}

// energyReading is the hovered bar's use, else the total.
func energyReading(list rows[EnergyUse], totals *ui.Memo[energyTotals], over *ui.Signal[hovered], o EnergyOptions) {
	reading := ui.NewMemo(func() EnergyUse {
		if at := over.Get(); at.on {
			if u, ok := list.find(at.id); ok {
				return u
			}
		}
		return EnergyUse{Label: o.Title, Value: totals.Get().sum}
	})
	ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(6), s.PaddingTop(8)).Style(filled).Children(func() {
		kit.Numeric(func() string { return strconv.FormatFloat(reading.Get().Value, 'f', 1, 64) }).
			Style(s.FontSize(kit.Rem(1.4)), bold, kept)
		word(o.Unit, 0.74).Style(muted)
		ui.Spacer()
		line(func() string { return reading.Get().Label }, 0.74).Style(muted).ContentTransition(ui.ContentTransition{})
	})
}
