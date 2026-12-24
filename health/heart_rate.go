package health

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HeartRateOptions word the card; Zones name resting, fat burn, cardio.
type HeartRateOptions struct {
	Title, Unit, Range string
	Zones              [3]string
}

// pulse is the rate now over recent samples.
type pulse struct {
	bpm, lo, hi int
	values      []float64
}

// HeartRate beats at bpm over a line of recent samples.
func HeartRate[B ui.FloatValue, V ui.ListValue[int]](bpm B, samples V, o HeartRateOptions) ui.Element {
	def(&o.Title, "Heart rate")
	rate, read := whole(bpm), kit.List[int](samples)
	now := ui.NewMemoFunc(func() pulse {
		v := pulse{bpm: rate()}
		var list []int
		if read != nil {
			list = read()
		}
		if v.bpm < 20 || v.bpm > 250 || len(list) < 2 {
			panic(fmt.Sprintf("health: HeartRate %q needs 20 to 250 bpm and two or more samples, got %d", o.Title, v.bpm))
		}
		v.lo, v.hi = list[0], list[0]
		for i, n := range list {
			if n < 20 || n > 250 {
				panic(fmt.Sprintf("health: HeartRate %q sample %d is %d bpm", o.Title, i, n))
			}
			v.lo, v.hi = min(v.lo, n), max(v.hi, n)
			v.values = append(v.values, float64(n))
		}
		return v
	}, nil)
	def(&o.Unit, "bpm")
	def(&o.Range, "%d–%d bpm")
	for i, z := range [...]string{"Resting", "Fat burn", "Cardio"} {
		def(&o.Zones[i], z)
	}
	zone := func() int {
		switch n := now.Get().bpm; {
		case n >= 140:
			return 2
		case n >= 100:
			return 1
		}
		return 0
	}
	inks := [3]s.Color{s.Palette.Success, s.Palette.Warning, s.Palette.Danger}
	return card(stackBase).Role(ui.RoleGroup).Children(func() {
		ui.Box().BaseStyle(headBase).Style(filled).Children(func() {
			heart(func() int { return now.Get().bpm })
			ui.Column().BaseStyle(wordsBase).Style(flexible).Children(func() {
				kit.Muted(o.Title).Style(rem(0.72), fullLine)
				ui.Box().BaseStyle(across, s.Align(s.End), s.Gap(6)).Children(func() {
					kit.Numeric(func() string { return fmt.Sprint(now.Get().bpm) }).Style(rem(1.6), bold, kept)
					kit.Muted(o.Unit).Style(rem(0.78), kept)
				})
			})
			kit.Chip(func() string { return o.Zones[zone()] }, func() s.Color { return inks[zone()] })
		})
		trend(o.Title, func() series {
			v := now.Get()
			return series{v.values, float64(v.lo) - 5, float64(v.hi) + 5, math.NaN()}
		}, s.Palette.Danger, 20)
		kit.Muted(func() string { return fmt.Sprintf(o.Range, now.Get().lo, now.Get().hi) }).Style(rem(0.72), fullLine)
	})
}

// heart is a tile whose heart swells once a beat.
func heart(bpm func() int) {
	turn, forever := []ui.Keyframe{{}, {At: time.Minute, Value: 1}}, ui.KeyframeOptions{Repeat: ui.RepeatForever}
	minute := ui.Keyframes(turn, forever)
	ui.Watch(bpm, func(_, _ int) {
		if minute.Settled() { // less motion ended it
			minute.Jump(0)
			minute.Play(turn, forever)
		}
	})
	// beat runs from 0 to 1; new rates restart nothing.
	beat := func() float32 {
		at := minute.Get()
		if at == 1 {
			return 1 // at rest under less motion
		}
		_, part := math.Modf(float64(at) * float64(bpm()))
		return float32(part)
	}
	ui.Box().BaseStyle(centered, s.Size(44)).Style(kept, s.Radius(kit.Radius(1)), s.Background(s.Palette.Danger.Alpha(0.12)),
		s.TextColor(s.Palette.Danger)).Children(func() {
		glyph("heart", 22).Style(ui.LivePose(func() s.Transform {
			return s.Transform{Scale: 1 + 0.2*max(0, 1-beat()*5)}
		}))
	})
}
