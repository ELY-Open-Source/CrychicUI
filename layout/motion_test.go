package layout

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// eases checks that read eases between from and to.
func eases(t *testing.T, tt *ui.Tester, from, to float32, read func() float32) {
	t.Helper()
	tt.Frame()
	if got := read(); abs(got-from) > abs(to-from)/20 {
		t.Errorf("starts at %v, want %v", got, from)
	}
	tt.Advance(50 * time.Millisecond)
	if got := read(); got <= min(from, to) || got >= max(from, to) {
		t.Errorf("at %v on the way from %v to %v", got, from, to)
	}
	tt.Advance(time2s)
	if got := read(); abs(got-to) > 0.5 {
		t.Errorf("rests at %v, want %v", got, to)
	}
}

func body() { ui.Box().Label("Body").Style(filled) }

func TestSizesEaseWithTheirHost(t *testing.T) {
	ran := 0
	for _, tc := range []struct {
		name  string
		inset float32
		view  func()
	}{
		{"Grouped", 26, func() {
			Grouped([]string{"a"}, same[string], func(string) { ui.Box().Label("Body").Style(s.Width(s.Fill), s.Height(20)) })
		}},
		{"Dock", 26, func() { Dock(func() DockSide { return DockTop }, true, body) }},
		{"HolyGrail", 24, func() { HolyGrail(func() HolyGrailSlots { return HolyGrailSlots{Main: body} }) }},
		{"Breakpoint", 0, func() { Breakpoint(body, body, body) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			wide := ui.NewSignal(300.0)
			tt := uitest.Open(t, func() {
				ui.Box().Style(s.Width(wide), s.Height(300)).Children(tc.view)
			}, 700, 400)
			tt.Advance(time2s)
			wide.Set(600)
			eases(t, tt, 300-tc.inset, 600-tc.inset, func() float32 { return uitest.Find(t, tt, "Body").W })
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestDockHeightEases(t *testing.T) {
	high := ui.NewSignal(200.0)
	tt := uitest.Open(t, func() {
		ui.Box().Style(s.Width(400), s.Height(high)).Children(func() { Dock(func() DockSide { return DockRight }, true, body) })
	}, 500, 500)
	tt.Advance(time2s)
	high.Set(400)
	eases(t, tt, 174, 374, func() float32 { return uitest.Find(t, tt, "Body").H })
}

func TestGroupedMakesRoomSmoothly(t *testing.T) {
	high := ui.NewSignal(20.0)
	tt := uitest.Open(t, func() {
		Grouped([]string{"First", "Second"}, same[string], func(v string) {
			if v == "First" {
				ui.Box().Style(s.Height(high))
				return
			}
			ui.Text(v)
		})
	}, 300, 300)
	tt.Advance(time2s)
	from := uitest.Find(t, tt, "Second").Y
	high.Set(100)
	eases(t, tt, from, from+80, func() float32 { return uitest.Find(t, tt, "Second").Y })
}

func TestHolyGrailMainKeepsItsEnd(t *testing.T) {
	nav := ui.NewSignal(true)
	tt := uitest.Open(t, func() {
		HolyGrail(func() HolyGrailSlots {
			all := HolyGrailSlots{Main: body}
			if nav.Get() {
				all.Nav = text("Nav")
			}
			return all
		})
	}, 600, 300)
	tt.Advance(time2s)
	from := uitest.Find(t, tt, "Body").X
	nav.Set(false)
	end := func() {
		t.Helper()
		if r := uitest.Find(t, tt, "Body"); abs(r.X+r.W-588) > 1 {
			t.Errorf("main at %v ends at %v, want 588", r, r.X+r.W)
		}
	}
	eases(t, tt, from, 12, func() float32 {
		end()
		return uitest.Find(t, tt, "Body").X
	})
}

func TestSurfacesEaseToTheTheme(t *testing.T) {
	light, dark := ui.LightTheme(), ui.DarkTheme()
	ran := 0
	for _, tc := range []struct {
		name     string
		y        int
		from, to s.Color
		view     func()
	}{
		{"Dock", 100, light.Resolve(light.Background), dark.Resolve(dark.Background), func() { Dock(func() DockSide { return DockLeft }, true, none) }},
		{"HolyGrail header", 5, light.Resolve(light.Surface), dark.Resolve(dark.Surface), func() {
			HolyGrail(func() HolyGrailSlots { return HolyGrailSlots{Header: text("Head"), Main: none} })
		}},
		{"HolyGrail footer", 195, light.Resolve(light.Surface), dark.Resolve(dark.Surface), func() {
			HolyGrail(func() HolyGrailSlots { return HolyGrailSlots{Footer: text("Foot"), Main: none} })
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			tt := uitest.Open(t, func() { ui.Box().Style(filled).Children(tc.view) }, 300, 200)
			tt.Advance(time2s)
			tt.SetDark(true)
			if p := tt.Image().RGBAAt(200, tc.y); apart(p, tc.from) >= apart(p, tc.to) {
				t.Errorf("jumped to %v", p)
			}
			tt.Advance(time2s)
			if !near(tt.Image(), 200, tc.y, tc.to) {
				t.Errorf("rests at %v, want %v", tt.Image().RGBAAt(200, tc.y), tc.to)
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestGapsFollow(t *testing.T) {
	ran := 0
	for _, tc := range []struct {
		name string
		view func(gap *ui.Signal[float64], content func()) ui.Element
		size func(r ui.Rect) float32
	}{
		{"Stack", func(gap *ui.Signal[float64], content func()) ui.Element { return Stack(gap, content) },
			func(r ui.Rect) float32 { return r.H }},
		{"Inline", func(gap *ui.Signal[float64], content func()) ui.Element { return Inline(gap, content) },
			func(r ui.Rect) float32 { return r.W }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			gap := ui.NewSignal(2.0)
			var root ui.Element
			tt := uitest.Open(t, func() {
				ui.Column().Style(s.Align(s.Start)).Children(func() {
					root = tc.view(gap, func() {
						ui.Box().Style(s.Size(40, 40), s.NoShrink(true))
						ui.Box().Style(s.Size(40, 40), s.NoShrink(true))
					})
				})
			}, 300, 200)
			tt.Advance(time2s)
			gap.Set(12)
			eases(t, tt, 88, 128, func() float32 { return tc.size(root.LayoutBounds()) })
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestStageFollowsItsSize(t *testing.T) {
	w := ui.NewSignal(200.0)
	tt := uitest.Open(t, func() {
		ui.Box().Style(s.Size(400, 300)).Children(func() { Stage(w, 100, body) })
	}, 400, 300)
	tt.Advance(time2s)
	if r := uitest.Find(t, tt, "Body"); abs(r.W-400) > 0.5 {
		t.Errorf("content %v, want 400 wide", r)
	}
	w.Set(100)
	eases(t, tt, 200, 300, func() float32 { return uitest.Find(t, tt, "Body").W })
}

func TestMasonryFollowsItsColumns(t *testing.T) {
	n := ui.NewSignal(3)
	tt := uitest.Open(t, func() {
		Masonry(n.Get, []string{"I0", "I1", "I2"}, same[string], func(v string) { block(v, func() float32 { return 20 }) })
	}, 400, 400)
	tt.Advance(time2s)
	from := uitest.Find(t, tt, "I1").X
	n.Set(2)
	eases(t, tt, from, 206, func() float32 { return uitest.Find(t, tt, "I1").X })
	if a, c := uitest.Find(t, tt, "I0"), uitest.Find(t, tt, "I2"); c.X != a.X || c.Y != a.Y+32 {
		t.Errorf("third item at %v, want under %v", c, a)
	}
}

func TestSubtitleComesAndGoes(t *testing.T) {
	sub := ui.NewSignal("")
	tt := uitest.Open(t, func() { PageHeader("Projects", PageHeaderOptions{Subtitle: sub.Get}) }, 400, 200)
	tt.Advance(time2s)
	sub.Set("All projects")
	tt.Frame()
	if x := uitest.Find(t, tt, "All projects").X; abs(x+8) > 0.5 {
		t.Errorf("subtitle starts at %v, want -8", x)
	}
	uitest.Settles(t, tt, "Subtitle arrival")
	if x := uitest.Find(t, tt, "All projects").X; x != 0 {
		t.Errorf("subtitle rests at %v", x)
	}
	sub.Set("")
	tt.Frame()
	if tt.HasText("All projects") {
		t.Error("empty subtitle remains")
	}
}

func TestDividerLabelFollows(t *testing.T) {
	word := ui.NewSignal("")
	tt := uitest.Open(t, func() { Divider(DividerOptions{Label: word.Get}) }, 300, 200)
	tt.Advance(time2s)
	word.Set("or")
	tt.Frame()
	if inked(tt, 295, 0, 59) {
		t.Error("the second line did not start from its center")
	}
	uitest.Settles(t, tt, "Divider label")
	r := uitest.Find(t, tt, "or")
	if !inked(tt, 295, 0, 59) || inked(tt, int(r.X)-6, 0, 59) {
		t.Errorf("label at %v is not between two lines", r)
	}
	word.Set("")
	tt.Frame()
	if tt.HasText("or") || !inked(tt, 150, 0, 59) {
		t.Error("the line is not whole again")
	}
}

func TestDockChangesSides(t *testing.T) {
	side, open := ui.NewSignal(DockLeft), ui.NewSignal(true)
	tt := uitest.Open(t, func() {
		ui.Box().Style(s.Size(400, 300)).Children(func() { Dock(side.Get, open, body) })
	}, 400, 300)
	tt.Advance(time2s)
	from := uitest.Find(t, tt, "Body")
	side.Set(DockBottom)
	eases(t, tt, from.W, 374, func() float32 { return uitest.Find(t, tt, "Body").W })
	rest := uitest.Find(t, tt, "Body")
	if rest.Y <= from.Y {
		t.Errorf("panel at %v, want at the bottom", rest)
	}
	open.Set(false)
	tt.Frame()
	tt.Advance(time2s)
	open.Set(true)
	tt.Frame()
	if r := uitest.Find(t, tt, "Body"); r.Y < rest.Y+50 || r.X != rest.X {
		t.Errorf("panel enters from %v, rests at %v", r, rest)
	}
}
