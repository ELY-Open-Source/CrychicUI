package motion

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSweep(t *testing.T) {
	run := ui.NewSignal[uint64](0)
	tt := uitest.Open(t, padded(func() { Sweep(run.Get, "Mark this phrase") }), 400, 200)
	r := uitest.Find(t, tt, "Mark this phrase")
	marked := func() int { return inked(tt, r) - darks(tt, r) }
	start := marked()
	uitest.Settles(t, tt, "sweep")
	full := marked()
	if full <= start+100 {
		t.Errorf("marker did not grow: %d to %d", start, full)
	}
	if darks(tt, r) < 50 {
		t.Error("marker hides the text")
	}
	run.Set(1)
	tt.Frame()
	tt.Advance(20 * time.Millisecond)
	if marked() >= full {
		t.Error("run change did not replay")
	}
	panics(t, "motion: Sweep needs text", func() { Sweep(never, "") })
	panics(t, "motion: Sweep requires non-nil run", func() { Sweep(nil, "x") })
}

func TestUnderlineGrow(t *testing.T) {
	tt := uitest.Open(t, padded(func() { UnderlineGrow("Read more") }), 300, 200)
	accent := ui.LightTheme().Accent
	r := uitest.Find(t, tt, "Read more")
	line := ui.Rect{X: r.X, Y: r.Y + r.H, W: r.W, H: 6}
	if pixels(tt, line, accent) != 0 {
		t.Error("underline before hover")
	}
	tt.MoveTo(at(r.X+5, r.Y+5))
	uitest.Settles(t, tt, "grow")
	if pixels(tt, line, accent) < int(r.W) {
		t.Error("underline did not span the text")
	}
	tt.MoveTo(at(290, 190))
	uitest.Settles(t, tt, "shrink")
	if pixels(tt, line, accent) != 0 {
		t.Error("underline stayed after hover")
	}
	panics(t, "motion: UnderlineGrow needs text", func() { UnderlineGrow("") })
}

func TestWipe(t *testing.T) {
	run := ui.NewSignal[uint64](0)
	tt := uitest.Open(t, func() { Wipe(run.Get, "Revealed") }, 300, 60)
	r := ui.Rect{W: 300, H: 60}
	if inked(tt, r) != 0 {
		t.Error("text shows before the wipe")
	}
	tt.Advance(300 * time.Millisecond)
	mid := inked(tt, r)
	uitest.Settles(t, tt, "wipe")
	if full := inked(tt, r); !(0 < mid && mid < full) || !looks(tt, "Revealed") {
		t.Errorf("ink %d then %d", mid, full)
	}
	run.Set(1)
	tt.Frame()
	tt.Advance(20 * time.Millisecond)
	if looks(tt, "Revealed") {
		t.Error("run change did not replay")
	}
	panics(t, "motion: Wipe needs text", func() { Wipe(never, "") })
	panics(t, "motion: Wipe requires non-nil run", func() { Wipe(nil, "x") })
}

func TestIconSwap(t *testing.T) {
	name := ui.NewSignal("sun")
	tt := uitest.Open(t, func() { IconSwap(name) }, 100, 100)
	r := ui.Rect{W: 100, H: 100}
	sun := inkRows(tt, r)
	name.Set("moon")
	tt.Frame()
	uitest.Settles(t, tt, "swap")
	if moon := inkRows(tt, r); len(moon) != len(sun) || inked(tt, r) == 0 || slices.Equal(sun, moon) {
		t.Error("the moon does not show")
	}
	uitest.Panics(t, unknownIcon, func() {
		name.Set("no-such-icon")
		tt.Frame()
	})
	panics(t, unknownIcon, func() { IconSwap("no-such-icon") })
	var none *ui.Signal[string]
	panics(t, "motion: IconSwap requires non-nil name", func() { IconSwap(none) })
}

func TestIconSwapSitsWhereItsParentPutsIt(t *testing.T) {
	ink := func(view func()) (left, top bool) {
		tt := uitest.Open(t, view, 100, 100)
		return inked(tt, ui.Rect{W: 24, H: 100}) == inked(tt, ui.Rect{W: 100, H: 100}), inked(tt, ui.Rect{W: 100, H: 24}) > 0
	}
	if left, top := ink(func() { ui.Column().Children(func() { IconSwap("sun") }) }); !left || !top {
		t.Error("a stretching column does not start with the icon")
	}
	row := s.Of(s.Height(100), s.Align(s.Center))
	if left, top := ink(func() { ui.Row().Style(row).Children(func() { IconSwap("sun") }) }); !left || top {
		t.Error("a centering row does not center the icon")
	}
}

func TestDrawCheck(t *testing.T) {
	run := ui.NewSignal[uint64](0)
	before := uitest.Baseline()
	tt := uitest.Open(t, padded(func() { DrawCheck("Saved", run.Get) }), 200, 200)
	success := ui.LightTheme().Success
	r := uitest.Find(t, tt, "Saved")
	if inMotion(tt) || pixels(tt, r, success) != 0 {
		t.Error("draws before its run changes")
	}
	uitest.Cues(t, before)
	run.Set(1)
	tt.Frame()
	tt.Advance(150 * time.Millisecond)
	mid := pixels(tt, r, success)
	uitest.Settles(t, tt, "check")
	if full := pixels(tt, r, success); !(0 < mid && mid < full) {
		t.Errorf("check ink %d then %d", mid, full)
	}
	uitest.Cues(t, before, sound.Success)
	panics(t, "motion: DrawCheck needs a label", func() { DrawCheck("", never) })
	panics(t, "motion: DrawCheck requires non-nil run", func() { DrawCheck("x", nil) })
}

func TestTextShimmer(t *testing.T) {
	tt := uitest.Open(t, padded(func() { TextShimmer("Loading the feed") }), 400, 200)
	r := uitest.Find(t, tt, "Loading the feed")
	moves(t, tt, "shimmer", func() float32 {
		img, sum := tt.Image(), 0
		for x := int(r.X); x < int(r.X+r.W); x++ {
			for y := int(r.Y); y < int(r.Y+r.H); y++ {
				if p := img.RGBAAt(x, y); p.R < 60 {
					sum += x
				}
			}
		}
		return float32(sum)
	})
	stillUnderReduceMotion(t, tt, "shimmer")
	panics(t, "motion: TextShimmer needs text", func() { TextShimmer("") })
}

func TestMagnify(t *testing.T) {
	picked, changes := ui.NewSignal(""), 0
	items := []MagnifyItem{{"1", "house", "Home"}, {"2", "mail", "Mail"}, {"3", "camera", "Camera"}, {"4", "music", "Music"}, {"5", "settings", "Settings"}}
	tt := uitest.Open(t, padded(func() { Magnify(items, picked).OnChange(func() { changes++ }) }), 500, 200)
	home, last := uitest.Find(t, tt, "Home"), uitest.Find(t, tt, "Settings")
	tt.MoveTo(home.Center())
	uitest.Settles(t, tt, "magnify")
	if w := uitest.Find(t, tt, "Home").W; w < home.W*1.5 || uitest.Find(t, tt, "Settings").W != last.W {
		t.Errorf("near %v, far %v", w, uitest.Find(t, tt, "Settings").W)
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Mail")
	if picked.Peek() != "2" || changes != 1 {
		t.Errorf("picked %q, changes %d", picked.Peek(), changes)
	}
	uitest.Cues(t, before, sound.Tap)
	uitest.Click(t, tt, "Mail")
	if changes != 1 {
		t.Errorf("picking the same item again made %d changes", changes)
	}
	for want, view := range map[string]func(){
		unknownIcon: func() { Magnify([]MagnifyItem{{"1", "no-such-icon", "x"}}, picked) },
		"motion: Magnify needs items and a picked pointer": func() { Magnify(items, nil) },
		"motion: Magnify items need labels":                func() { Magnify([]MagnifyItem{{"1", "mail", ""}}, picked) },
		"motion: Magnify requires non-empty item ID":       func() { Magnify([]MagnifyItem{{"", "mail", "x"}}, picked) },
		"motion: Magnify duplicate key 1 (keys must be unique)": func() {
			Magnify([]MagnifyItem{{"1", "mail", "x"}, {"1", "mail", "y"}}, picked)
		},
	} {
		panics(t, want, view)
	}
}

func TestMagnifyFollowsAPress(t *testing.T) {
	items := []MagnifyItem{{"1", "house", "Home"}, {"2", "mail", "Mail"}, {"3", "camera", "Camera"}, {"4", "music", "Music"}, {"5", "settings", "Settings"}}
	tt := uitest.Open(t, padded(func() { Magnify(items, ui.NewSignal("")) }), 500, 200)
	home, last := uitest.Find(t, tt, "Home"), uitest.Find(t, tt, "Settings")
	swollen := func(when, name string, near, far ui.Rect) {
		t.Helper()
		tt.Advance(time.Second)
		other := map[string]string{"Home": "Settings", "Settings": "Home"}[name]
		if n, f := uitest.Find(t, tt, name).W, uitest.Find(t, tt, other).W; n < near.W*1.5 || f != far.W {
			t.Errorf("%s: %s %v wide, %s %v", when, name, n, other, f)
		}
	}
	tt.MoveTo(home.Center())
	swollen("hover", "Home", home, last)
	tt.Press(home.Center(), 0)
	tt.MoveTo(last.Center())
	swollen("pressed", "Settings", last, home)
	tt.MoveTo(at(490, 190))
	tt.Advance(time.Second)
	if w := uitest.Find(t, tt, "Settings").W; w != last.W {
		t.Errorf("pressed, outside: Settings %v wide, want %v", w, last.W)
	}
	tt.MoveTo(last.Center())
	swollen("pressed, back inside", "Settings", last, home)
	tt.Release(last.Center())
	swollen("released", "Settings", last, home)
}

func TestMagnifyRightToLeft(t *testing.T) {
	items := []MagnifyItem{{"1", "house", "Home"}, {"2", "mail", "Mail"}, {"3", "camera", "Camera"}}
	tt := uitest.Open(t, spaced(ui.NewSignal[float32](6), func() { Magnify(items, ui.NewSignal("")) }), 500, 200)
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	rest := uitest.Find(t, tt, "Home")
	tt.MoveTo(rest.Center())
	tt.Advance(time.Second)
	if h, c := uitest.Find(t, tt, "Home").W, uitest.Find(t, tt, "Camera").W; h < rest.W*1.5 || c >= h {
		t.Errorf("under the pointer %v wide, the far end %v", h, c)
	}
}
