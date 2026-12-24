package layout

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestStackGapsAndResizes(t *testing.T) {
	more := ui.NewSignal(false)
	var c *ui.Context
	tt := uitest.Open(t, func() {
		c = ui.Current()
		Stack(4, func() {
			ui.Text("Alpha")
			ui.Text("Beta")
			ui.Show(more, text("Gamma"))
		})
	}, 300, 300)
	gap := func(want float32) {
		t.Helper()
		a, b := uitest.Find(t, tt, "Alpha"), uitest.Find(t, tt, "Beta")
		if got := b.Y - (a.Y + a.H); abs(got-want) > 0.5 {
			t.Errorf("gap %v, want %v", got, want)
		}
	}
	gap(16)
	more.Set(true)
	tt.Frame()
	uitest.Settles(t, tt, "Stack size")
	uitest.Find(t, tt, "Gamma")
	spaced(tt, c.SetTheme, 5)
	gap(20)
}

func TestInlineWraps(t *testing.T) {
	var c *ui.Context
	tt := uitest.Open(t, func() {
		c = ui.Current()
		Inline(2, func() {
			for _, v := range []string{"Alpha", "Beta", "Gamma", "Delta", "Epsilon"} {
				ui.Text(v)
			}
		})
	}, 160, 300)
	gap := func(want float32) {
		t.Helper()
		a, b := uitest.Find(t, tt, "Alpha"), uitest.Find(t, tt, "Beta")
		if got := b.X - (a.X + a.W); abs(got-want) > 0.5 {
			t.Errorf("gap %v, want %v", got, want)
		}
	}
	gap(8)
	if a, e := uitest.Find(t, tt, "Alpha"), uitest.Find(t, tt, "Epsilon"); e.Y <= a.Y {
		t.Error("items did not wrap")
	}
	spaced(tt, c.SetTheme, 5)
	gap(10)
}

func TestLayersOverlapAndFade(t *testing.T) {
	tt := uitest.Open(t, func() { Layers([]string{"Back", "Front"}, same[string], label) }, 300, 200)
	uitest.Settles(t, tt, "Layers fade")
	if b, f := uitest.Find(t, tt, "Back"), uitest.Find(t, tt, "Front"); b.X != f.X || b.Y != f.Y {
		t.Errorf("layers apart: %v %v", b, f)
	}
	rejects(t, "layout: Layers needs a layer", func() { Layers([]string{}, same[string], label) })
}

func TestCentered(t *testing.T) {
	tt := uitest.Open(t, func() { Centered(text("Mid")) }, 300, 200)
	uitest.Settles(t, tt, "Centered scale")
	r := uitest.Find(t, tt, "Mid")
	if abs(r.X+r.W/2-150) > 1 || abs(r.Y+r.H/2-100) > 1 {
		t.Errorf("Mid at %v, not centered", r)
	}
}

func TestContainerWidth(t *testing.T) {
	width := ui.NewSignal[float32](400)
	tt := uitest.Open(t, func() { Container(ContainerOptions{MaxWidth: width.Get}, text("Edge")) }, 1200, 200)
	if x := uitest.Find(t, tt, "Edge").X; abs(x-((1200-400)/2+24)) > 0.5 {
		t.Errorf("content at %v", x)
	}
	width.Set(0)
	tt.Frame()
	uitest.Settles(t, tt, "Container width")
	if x := uitest.Find(t, tt, "Edge").X; abs(x-((1200-ui.LightTheme().Rem(64))/2+24)) > 0.5 {
		t.Errorf("default width puts content at %v", x)
	}
	rejects(t, "layout: Container MaxWidth must be finite and non-negative", func() {
		Container(ContainerOptions{MaxWidth: func() float32 { return -1 }}, none)
	})
}

func TestSectionDividerGrows(t *testing.T) {
	tt := uitest.Open(t, func() { Section("Title", text("Body")) }, 300, 200)
	title, body := uitest.Find(t, tt, "Title"), uitest.Find(t, tt, "Body")
	if body.Y <= title.Y {
		t.Fatal("body above title")
	}
	if inked(tt, 280, title.Y+title.H, body.Y-1) {
		t.Error("divider drawn before it grew")
	}
	uitest.Settles(t, tt, "Section divider")
	if !inked(tt, 280, title.Y+title.H, body.Y-1) {
		t.Error("divider never reached the right edge")
	}
}

func TestSurfaces(t *testing.T) {
	blank := func() { ui.Box().Style(s.Size(100, 40)) }
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Gap(10)).Children(func() {
			Panel(blank)
			Inset(blank)
			Well(blank)
		})
	}, 300, 300)
	tt.Advance(time.Second)
	light, dark := ui.LightTheme(), ui.DarkTheme()
	for _, p := range [][2]int{{60, 30}, {60, 100}, {60, 170}} {
		if !near(tt.Image(), p[0], p[1], light.Resolve(light.Surface)) {
			t.Errorf("pixel %v is not Surface", p)
		}
	}
	tt.SetDark(true)
	if !tt.Animating() {
		t.Error("Inset color did not animate to the dark theme")
	}
	tt.Advance(time2s)
	if !near(tt.Image(), 60, 100, dark.Resolve(dark.Surface)) {
		t.Error("Inset did not settle on the dark surface")
	}
}

func TestCardLifts(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() { Card(func() { ui.Box().Style(s.Size(100, 60)) }) })
	}, 300, 200)
	uitest.Rests(t, tt, "Card")
	tt.MoveTo(at(70, 50))
	uitest.Settles(t, tt, "Card lift")
}

func TestFrameClips(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Padding(20), s.Align(s.Start)).Children(func() { Frame(func() { solid(60, s.Palette.Accent) }) })
	}, 300, 200)
	uitest.Settles(t, tt, "Frame fade")
	th := ui.LightTheme()
	accent := th.Resolve(th.Accent)
	if img := tt.Image(); near(img, 20, 20, accent) || !near(img, 70, 50, accent) {
		t.Error("Frame did not clip its corner")
	}
}

func TestAspectBox(t *testing.T) {
	ratio := ui.NewSignal(2.0)
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Width(300)).Children(func() {
			AspectBox(ratio, func() { ui.Box().Style(filled, s.Background(s.Palette.Accent)) })
		})
	}, 300, 300)
	tt.Advance(time2s)
	th := ui.LightTheme()
	accent := th.Resolve(th.Accent)
	if img := tt.Image(); !near(img, 150, 140, accent) || near(img, 150, 160, accent) {
		t.Error("AspectBox is not 300x150")
	}
	ratio.Set(1.5)
	tt.Frame()
	uitest.Settles(t, tt, "AspectBox ratio")
	if img := tt.Image(); !near(img, 150, 190, accent) || near(img, 150, 210, accent) {
		t.Error("AspectBox is not 300x200")
	}
	rejects(t, "layout: AspectBox ratio must be finite and positive", func() { AspectBox(0, none) })
}

func TestAppFrame(t *testing.T) {
	tt := uitest.Open(t, func() { AppFrame(text("Top"), text("Body"), text("Status")) }, 400, 300)
	top, body, st := uitest.Find(t, tt, "Top"), uitest.Find(t, tt, "Body"), uitest.Find(t, tt, "Status")
	if !(top.Y < body.Y && body.Y < st.Y) {
		t.Errorf("order %v %v %v", top, body, st)
	}
	// The first picture is one frame into the top's fade.
	top0, st0 := ink(tt.Image(), top), ink(tt.Image(), st)
	uitest.Settles(t, tt, "AppFrame bars")
	top1, st1 := ink(tt.Image(), uitest.Find(t, tt, "Top")), ink(tt.Image(), uitest.Find(t, tt, "Status"))
	if top0*3 > top1 || st0 != 0 {
		t.Errorf("bars shown before they slid in: ink %d of %d, %d of %d", top0, top1, st0, st1)
	}
	if top1 < 1500000 || st1 < 1500000 {
		t.Errorf("bars never arrived: ink %d, %d", top1, st1)
	}
}

func TestHolyGrail(t *testing.T) {
	aside := ui.NewSignal(true)
	tt := uitest.Open(t, func() {
		HolyGrail(func() HolyGrailSlots {
			all := HolyGrailSlots{Header: text("Head"), Nav: text("Nav"), Main: area("Main"), Footer: text("Foot")}
			if aside.Get() {
				all.Aside = text("Aside")
			}
			return all
		})
	}, 600, 400)
	nav, main, side := uitest.Find(t, tt, "Nav"), uitest.Find(t, tt, "Main"), uitest.Find(t, tt, "Aside")
	if !(nav.X < main.X && main.X < side.X) || uitest.Find(t, tt, "Head").Y >= main.Y || uitest.Find(t, tt, "Foot").Y <= main.Y {
		t.Error("slots out of place")
	}
	uitest.Rests(t, tt, "HolyGrail")
	aside.Set(false)
	tt.Frame()
	tt.Advance(20 * time.Millisecond)
	if w := uitest.Find(t, tt, "Main").W; w <= main.W+5 || w >= 600-main.X-5 {
		t.Errorf("main jumped from %v to %v wide", main.W, w)
	}
	uitest.Settles(t, tt, "HolyGrail aside exit")
	if tt.HasText("Aside") {
		t.Error("aside still shown")
	}
	aside.Set(true)
	tt.Frame()
	uitest.Settles(t, tt, "HolyGrail aside enter")
	uitest.Find(t, tt, "Aside")
	rejects(t, "layout: HolyGrail needs Main", func() { HolyGrail(func() HolyGrailSlots { return HolyGrailSlots{} }) })
}
