package feedback

import (
	"math"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestProgressBar(t *testing.T) {
	v, label := ui.NewSignal(0.25), ui.NewSignal("Upload")
	tt := uitest.Open(t, wide(400, func() { ProgressBar(label, v) }), 400, 100)
	change(tt, v, 0.75)
	uitest.Settles(t, tt, "ProgressBar fill")
	accent := ui.LightTheme().Accent
	if !tinted(tt, 290, 3, accent) || tinted(tt, 310, 3, accent) {
		t.Errorf("fill does not end at 75%%: 290=%v 310=%v", tinted(tt, 290, 3, accent), tinted(tt, 310, 3, accent))
	}
	change(tt, label, "Download")
	uitest.Find(t, tt, "Download")
	for _, bad := range []float64{-0.1, 1.5, math.NaN()} {
		panics(t, "feedback: ProgressBar needs a value from 0 to 1", func() { ProgressBar("x", bad) })
	}
	panics(t, "feedback: ProgressBar needs a label", func() { ProgressBar("", 0) })
}

func TestLaterBadValuesPanic(t *testing.T) {
	for name, view := range map[string]func(v *ui.Signal[float64]){
		"ProgressBar":     func(v *ui.Signal[float64]) { ProgressBar("x", v) },
		"StripedProgress": func(v *ui.Signal[float64]) { StripedProgress("x", v) },
		"ProgressRing":    func(v *ui.Signal[float64]) { ProgressRing("x", v, ProgressRingOptions{}) },
		"LevelMeter":      func(v *ui.Signal[float64]) { LevelMeter("x", v) },
		"Battery":         func(v *ui.Signal[float64]) { Battery("x", v, false) },
	} {
		panicsLater(t, "feedback: "+name+" needs a value from 0 to 1", 0.5, 1.5, view)
	}
	panicsLater(t, "feedback: Gauge needs a label and a value within finite lo < hi", 5.0, 11, func(v *ui.Signal[float64]) {
		Gauge("x", v, 0, 10, GaugeOptions{})
	})
	panicsLater(t, "feedback: QuotaBar needs a label, used >= 0 and a finite limit > 0", 5.0, -1, func(v *ui.Signal[float64]) {
		QuotaBar("x", v, 10, QuotaBarOptions{})
	})
	panicsLater(t, "feedback: SegmentProgress needs a label, n >= 1 and 0 <= done <= n", 1, 4, func(v *ui.Signal[int]) {
		SegmentProgress("x", 3, v.Get)
	})
	panicsLater(t, "feedback: StepCount needs 0 <= step <= total, total >= 1", 1, 6, func(v *ui.Signal[int]) {
		StepCount(v.Get, 5, StepCountOptions{})
	})
	panicsLater(t, "feedback: Signal needs a label and a strength from 0 to 4", 1, 5, func(v *ui.Signal[int]) { Signal("x", v.Get) })
	panicsLater(t, "feedback: Strength needs a label and a score from 0 to 4", 1, -1, func(v *ui.Signal[int]) {
		Strength("x", v.Get, StrengthOptions{})
	})
	panicsLater(t, "feedback: unknown SyncState", Synced, 9, func(v *ui.Signal[SyncState]) { SyncStatus(v.Get, SyncStatusOptions{}) })
	panicsLater(t, "feedback: unknown Connection", Online, 9, func(v *ui.Signal[Connection]) {
		ConnectionStatus(v.Get, ConnectionStatusOptions{})
	})
}

func TestStripedAndSegments(t *testing.T) {
	v := ui.NewSignal(0.5)
	tt := uitest.Open(t, wide(400, func() {
		StripedProgress("Sync", v)
		SegmentProgress("Steps", 4, func() int { return 1 })
	}), 400, 100)
	loops(t, tt, "stripes")
	r, border := uitest.Find(t, tt, "Sync"), ui.LightTheme().Border
	mid := int(r.Y + r.H/2)
	if tinted(tt, 190, mid, border) || !tinted(tt, 210, mid, border) {
		t.Error("the stripes do not end at 50%")
	}
	was := append([]uint8(nil), tt.Image().Pix...)
	tt.Advance(100 * time.Millisecond)
	if string(was) == string(tt.Image().Pix) {
		t.Error("the stripes stand still")
	}
	change(tt, v, 0.8)
	tt.Advance(2 * time.Second)
	if tinted(tt, 310, mid, border) || !tinted(tt, 330, mid, border) {
		t.Error("the stripes do not follow to 80%")
	}
	panics(t, "feedback: SegmentProgress needs a label, n >= 1 and 0 <= done <= n", func() {
		SegmentProgress("x", 3, func() int { return 4 })
	})
}

func TestSegmentProgressStaggers(t *testing.T) {
	done := ui.NewSignal(0)
	tt := uitest.Open(t, wide(400, func() { SegmentProgress("Steps", 4, done.Get) }), 400, 40)
	accent := ui.LightTheme().Accent
	change(tt, done, 4)
	tt.Advance(100 * time.Millisecond)
	first, last := count(tt, ui.Rect{W: 97, H: 6}, accent), count(tt, ui.Rect{X: 303, W: 97, H: 6}, accent)
	if first <= last {
		t.Errorf("first segment %d pixels, last %d: they fill together", first, last)
	}
	uitest.Settles(t, tt, "segments")
	if !tinted(tt, 390, 3, accent) {
		t.Errorf("last segment not filled: %v", tt.Image().RGBAAt(390, 3))
	}
}

func TestGaugeNeedleAngles(t *testing.T) {
	v := ui.NewSignal(25.0)
	tt := uitest.Open(t, func() { Gauge("Speed", v, 0, 100, GaugeOptions{}) }, 300, 200)
	tt.Advance(2 * time.Second)
	r, th := uitest.Find(t, tt, "Speed"), ui.LightTheme()
	cx, cy := r.X+r.W/2, r.Y+th.Space(19)-th.Space(1.5)
	dark := func(x float32) bool {
		p := tt.Image().RGBAAt(int(x), int(cy-23))
		return int(p.R)+int(p.G)+int(p.B) <= 3*128
	}
	if !dark(cx-23) || dark(cx+23) {
		t.Errorf("needle at 25%%: up-left %v, up-right %v", dark(cx-23), dark(cx+23))
	}
	change(tt, v, 75)
	uitest.Settles(t, tt, "needle")
	if dark(cx-23) || !dark(cx+23) {
		t.Errorf("needle at 75%%: up-left %v, up-right %v", dark(cx-23), dark(cx+23))
	}
}

func TestRingAndGauge(t *testing.T) {
	v := ui.NewSignal(0.4)
	tt := uitest.Open(t, func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			ProgressRing("Done", v, ProgressRingOptions{})
			Gauge("Speed", func() float64 { return v.Get() * 100 }, 0, 100, GaugeOptions{Format: "%.0f km/h"})
		})
	}, 400, 200)
	uitest.Find(t, tt, "40%")
	uitest.Find(t, tt, "40 km/h")
	uitest.Rests(t, tt, "first draw")
	r, accent := uitest.Find(t, tt, "Done"), ui.LightTheme().Accent
	right := ui.Rect{X: r.X + r.W/2, Y: r.Y, W: r.W / 2, H: r.H}
	left := ui.Rect{X: r.X, Y: r.Y, W: r.W / 2, H: r.H}
	// The arc starts at the top and runs clockwise.
	if count(tt, right, accent) < 200 || count(tt, left, accent) > 10 {
		t.Errorf("ring at 40%%: %d pixels right, %d left", count(tt, right, accent), count(tt, left, accent))
	}
	change(tt, v, 0.9)
	uitest.Settles(t, tt, "ring and needle")
	uitest.Find(t, tt, "90%")
	uitest.Find(t, tt, "90 km/h")
	if count(tt, left, accent) < 20 {
		t.Errorf("ring at 90%%: %d pixels left", count(tt, left, accent))
	}
	const text = "feedback: Gauge needs a label and a value within finite lo < hi"
	panics(t, text, func() { Gauge("x", 120, 0, 100, GaugeOptions{}) })
	panics(t, text, func() { Gauge("x", 0, math.Inf(-1), 1, GaugeOptions{}) })
}

func TestLoaders(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			IndeterminateBar("Connecting").Style(s.Width(80))
			Spin("Small", SpinOptions{Size: SpinSmall})
			Spin("Large", SpinOptions{Size: SpinLarge})
			DotsLoader("Dots")
			PulseLoader("Pulse")
			BarsLoader("Bars")
			OrbitLoader("Orbit")
		})
	}, 600, 100)
	names := []string{"Connecting", "Small", "Large", "Dots", "Pulse", "Bars", "Orbit"}
	for _, name := range names {
		r := uitest.Find(t, tt, name)
		if blank := count(tt, r, ui.LightTheme().Background); blank >= int(r.W)*int(r.H) {
			t.Errorf("%s draws nothing", name)
		}
	}
	before := append([]uint8(nil), tt.Image().Pix...)
	tt.Advance(170 * time.Millisecond)
	if string(before) == string(tt.Image().Pix) {
		t.Error("loaders drew the same frame twice")
	}
	loops(t, tt, "loaders")
	if r := uitest.Find(t, tt, "Large"); r.W != ui.LightTheme().Space(10) {
		t.Errorf("large spin %v", r)
	}
	panics(t, "feedback: unknown SpinSize", func() { Spin("x", SpinOptions{Size: 7}) })
	for name, view := range map[string]func(){
		"IndeterminateBar": func() { IndeterminateBar("") },
		"Spin":             func() { Spin("", SpinOptions{}) },
		"DotsLoader":       func() { DotsLoader("") },
		"PulseLoader":      func() { PulseLoader("") },
		"BarsLoader":       func() { BarsLoader("") },
		"OrbitLoader":      func() { OrbitLoader("") },
	} {
		panics(t, "feedback: "+name+" needs a label", view)
	}
}

func TestSkeletons(t *testing.T) {
	tt := uitest.Open(t, wide(320, func() {
		Skeleton()
		SkeletonText(3)
		SkeletonCard()
		SkeletonList(2)
	}), 400, 700)
	moved := false
	for range 20 {
		before := append([]uint8(nil), tt.Image().Pix...)
		tt.Advance(100 * time.Millisecond)
		moved = moved || string(before) != string(tt.Image().Pix)
	}
	if !moved {
		t.Error("sheen did not move over two seconds")
	}
	loops(t, tt, "skeletons")
	panics(t, "feedback: SkeletonText needs a line", func() { SkeletonText(0) })
	panics(t, "feedback: SkeletonList needs a row", func() { SkeletonList(0) })
}

func TestIndeterminateBarIsMirrored(t *testing.T) {
	tt := uitest.Open(t, wide(400, func() { IndeterminateBar("Connecting") }), 400, 40)
	// At 1100 of 1400 ms the segment nears its end.
	tt.Advance(100 * time.Millisecond)
	halves := func() (left, right int) {
		k := ui.LightTheme().Accent
		return count(tt, ui.Rect{W: 200, H: 6}, k), count(tt, ui.Rect{X: 200, W: 200, H: 6}, k)
	}
	if left, right := halves(); left != 0 || right == 0 {
		t.Errorf("left to right: %d pixels left, %d right", left, right)
	}
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	if left, right := halves(); left == 0 || right != 0 {
		t.Errorf("right to left: %d pixels left, %d right", left, right)
	}
}
