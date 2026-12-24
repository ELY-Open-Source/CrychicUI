package geo

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CoordinatesOptions word the fields; Sides are N, S, E, W.
type CoordinatesOptions struct {
	Lat, Lng, Invalid, Copy, Copied string
	Sides                           [4]string
	// OnCopy runs once the point is on the clipboard.
	OnCopy func()
}

// dms words v as degrees, minutes and seconds.
func dms(v float64, pos, neg string) string {
	side := pos
	if v < 0 {
		side = neg
	}
	secs := int(math.Round(math.Abs(v) * 3600))
	return fmt.Sprintf("%d°%02d′%02d″%s", secs/3600, secs/60%60, secs%60, side)
}

// degrees writes v in as few digits as it needs.
func degrees(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// axis is one of a point's two numbers.
func (p *Point) axis(i int) *float64 {
	if i == 0 {
		return &p.Lat
	}
	return &p.Lng
}

// Coordinates edits a point as numbers; Copy cues Pop.
func Coordinates(at *ui.Signal[Point], o CoordinatesOptions) ui.Element {
	def(&o.Lat, "Latitude")
	def(&o.Lng, "Longitude")
	def(&o.Invalid, "Enter a number from %s to %s")
	def(&o.Copy, "Copy")
	def(&o.Copied, "Copied")
	for i, d := range [4]string{"N", "S", "E", "W"} {
		def(&o.Sides[i], d)
	}
	if at == nil {
		panic("geo: Coordinates needs a point")
	}
	place := checked(func() Point {
		p := at.Get()
		valid("Coordinates", o.Lat, p)
		return p
	})
	root := card(s.Gap(12), s.Padding(16))
	return root.Children(func() {
		// last is the point that the fields show.
		last := place.Peek()
		texts := [2]*ui.Signal[string]{ui.NewSignal(degrees(last.Lat)), ui.NewSignal(degrees(last.Lng))}
		bad := [2]*ui.Signal[bool]{ui.NewSignal(false), ui.NewSignal(false)}
		// A point set from outside rewrites both fields.
		ui.Watch(place.Get, func(p, _ Point) {
			if p == last {
				return
			}
			last = p
			for i := range texts {
				texts[i].Set(degrees(*p.axis(i)))
				bad[i].Set(false)
			}
		})
		ui.Box().BaseStyle(row, s.Gap(12)).Style(filled, s.Wrap(true)).Children(func() {
			for i, label := range [2]string{o.Lat, o.Lng} {
				degreeField(i, label, o.Invalid, texts[i], bad[i], func(v float64) {
					*last.axis(i) = v
					if last != at.Peek() {
						at.Set(last)
						root.SetChanged()
					}
				})
			}
		})
		ui.Box().BaseStyle(row, s.Gap(8)).Style(filled).Children(func() {
			glyph("map-pin", 14).Style(accent)
			ui.Text(func() string { return dms(place.Get().Lat, o.Sides[0], o.Sides[1]) }).Style(mono, rem(0.76), kept, s.SingleLine(true))
			ui.Text(func() string { return dms(place.Get().Lng, o.Sides[2], o.Sides[3]) }).Style(mono, rem(0.76), rest, s.SingleLine(true))
			copyButton(func() string { return degrees(place.Get().Lat) + "," + degrees(place.Get().Lng) }, o)
		})
	})
}

// degreeField edits one axis; set takes a valid number.
func degreeField(axis int, label, invalid string, text *ui.Signal[string], bad *ui.Signal[bool], set func(float64)) {
	limit := [2]float64{85, 180}[axis]
	ui.Column().BaseStyle(s.Gap(4)).Style(rest, s.Basis(kit.Space(40))).Children(func() {
		kit.Muted(label).Style(rem(0.72), bold, filled, single)
		wrong := s.Of(s.BorderColor(s.Palette.Danger), s.FocusWithin(s.BorderColor(s.Palette.Danger)))
		frame := ui.Box().BaseStyle(frameBase).Style(frameLook, round(1), s.Dynamic(func() s.Attr {
			if bad.Get() {
				return wrong
			}
			return s.Of()
		}))
		var in ui.Element
		frame.Children(func() {
			in = ui.TextInputBase(text).Label(label).Style(mono, rem(0.84), rest).Invalid(bad)
		})
		in.OnChange(func() {
			v, err := strconv.ParseFloat(strings.TrimSpace(text.Peek()), 64)
			bad.Set(err != nil || !(v >= -limit && v <= limit))
			if !bad.Peek() {
				set(v)
			}
			kit.Log("Coordinates", "edited", "field", axis, "runes", utf8.RuneCountInString(text.Peek()), "valid", !bad.Peek())
		})
		in.ErrorMessage(ui.Text(fmt.Sprintf(invalid, degrees(-limit), degrees(limit))).
			Style(rem(0.7), filled, s.TextColor(s.Palette.Danger)).Hidden(func() bool { return !bad.Get() }))
	})
}

// copyButton copies value and says so for two seconds.
func copyButton(value func() string, o CoordinatesOptions) {
	c, held, stop := ui.Current(), ui.NewSignal(""), func() {}
	ui.OnCleanup(func() { stop() })
	copied := func() bool { return held.Get() == value() }
	b := kit.Press(ui.ButtonBase().BaseStyle(row, s.Gap(4), s.Padding(4, 10)).Label(o.Copy).Style(kept, pill, edge, plain))
	kit.OnClick(b, sound.Pop, func() {
		c.WriteClipboard(value())
		held.Set(value())
		stop()
		stop = c.After(2*time.Second, func() { held.Set("") })
		kit.Log("Coordinates", "copied")
		if o.OnCopy != nil {
			o.OnCopy()
		}
	}).Children(func() {
		swap(pick(copied, "check", "copy"), 12)
		capped(ui.Text(pick(copied, o.Copied, o.Copy)), 24).Style(rem(0.74), bold).ContentTransition(ui.ContentTransition{})
	})
}
