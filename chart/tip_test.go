package chart

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

// tipOf is the text of the tip shown, if any.
func tipOf(tt *ui.Tester) string {
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleTooltip {
			return a.Name
		}
	}
	return ""
}

func TestWheelTips(t *testing.T) {
	runAll(t, wheelCases(), wheelCase.title, func(t *testing.T, k wheelCase) {
		tt := uitest.Open(t, func() { k.view(none()) }, 500, 500)
		uitest.Settles(t, tt, "chart")
		r := uitest.Find(t, tt, "x")
		p := pt(r.X+r.W*k.x, r.Y+r.H*k.y)
		tt.MoveTo(p)
		tt.Advance(500 * time.Millisecond)
		if got := tipOf(tt); got != "" {
			t.Errorf("tip %q before its delay", got)
		}
		tt.Advance(200 * time.Millisecond)
		first := tipOf(tt)
		if first == "" {
			t.Fatal("no tip under a resting pointer")
		}
		tt.ClickAt(p)
		tt.Advance(time.Second)
		if got := tipOf(tt); got != "" {
			t.Errorf("tip %q after a click", got)
		}
		tt.MoveTo(pt(499, 499))
		tt.Advance(time.Second)
		tt.MoveTo(p)
		tt.Advance(time.Second)
		if got := tipOf(tt); got != first {
			t.Errorf("tip %q on return, want %q", got, first)
		}
		tt.MoveTo(pt(499, 499))
		tt.Advance(time.Second)
		if got := tipOf(tt); got != "" {
			t.Errorf("tip %q with the pointer away", got)
		}
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyEscape)
		tt.Key(0, ui.KeyRight)
		one := tipOf(tt)
		tt.Key(0, ui.KeyRight)
		if two := tipOf(tt); one == "" || two == "" || one == two {
			t.Errorf("keys tip %q, then %q", one, two)
		}
		tt.Key(0, ui.KeyEscape)
		if got := tipOf(tt); got != "" {
			t.Errorf("tip %q after Escape", got)
		}
	})
}

func TestSparkTips(t *testing.T) {
	vs := []float64{1, 4, 2, 5}
	for name, view := range map[string]func(){
		"Sparkline": func() { Sparkline("x", vs, SparklineOptions{}) },
		"SparkBars": func() { SparkBars("x", vs, SparkBarsOptions{}) },
	} {
		tt := uitest.Open(t, view, 300, 200)
		uitest.Settles(t, tt, name)
		r := uitest.Find(t, tt, "x")
		at := func(k float32) {
			tt.MoveTo(pt(r.X+r.W*k, r.Y+r.H/2))
			tt.Advance(time.Second)
		}
		at(0.3)
		first := tipOf(tt)
		at(0.9)
		if second := tipOf(tt); first != "4" || second != "5" {
			t.Errorf("%s tips %q, then %q", name, first, second)
		}
		tt.MoveTo(pt(299, 199))
		tt.Advance(time.Second)
		if got := tipOf(tt); got != "" {
			t.Errorf("%s tip %q with the pointer away", name, got)
		}
	}
}

func TestTipsStayWarmBetweenParts(t *testing.T) {
	tt := uitest.Open(t, func() { Pie("x", []string{"iOS", "Web"}, []float64{6, 4}, none(), PieOptions{}) }, 500, 500)
	uitest.Settles(t, tt, "pie")
	r := uitest.Find(t, tt, "x")
	on, gap := pt(r.X+r.W/2+30, r.Y+r.H/2), pt(r.X+1, r.Y+1)
	tt.MoveTo(on)
	tt.Advance(time.Second)
	tt.MoveTo(gap)
	tt.Advance(100 * time.Millisecond)
	if got := tipOf(tt); got != "" {
		t.Errorf("tip %q over no part", got)
	}
	tt.MoveTo(on)
	if got := tipOf(tt); got != "iOS: 6 (60%)" {
		t.Errorf("tip %q right after a gap", got)
	}
}
