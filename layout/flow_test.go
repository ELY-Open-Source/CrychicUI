package layout

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCollapse(t *testing.T) {
	open := ui.NewSignal(true)
	var root ui.Element
	tt := uitest.Open(t, func() {
		root = Collapse(open, func() { ui.Box().Label("Body").Style(s.Size(100, 100)) })
	}, 300, 200)
	height := func() float32 { return root.LayoutBounds().H }
	uitest.Rests(t, tt, "Collapse")
	if height() != 100 {
		t.Fatalf("open height %v", height())
	}
	open.Set(false)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	if h := height(); h <= 0 || h >= 100 {
		t.Errorf("closing height jumped to %v", h)
	}
	uitest.Settles(t, tt, "Collapse exit")
	if tt.HasText("Body") {
		t.Error("closed content remains")
	}
	open.Set(true)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	if h := height(); h <= 0 || h >= 100 {
		t.Errorf("opening height jumped to %v", h)
	}
	uitest.Settles(t, tt, "Collapse enter")
	uitest.Find(t, tt, "Body")
}

func TestReveal(t *testing.T) {
	tt := uitest.Open(t, func() { Reveal(text("Revealed")) }, 300, 200)
	uitest.Settles(t, tt, "Reveal")
	r := uitest.Find(t, tt, "Revealed")
	if ink(tt.Image(), r) < 1500000 {
		t.Error("content never faded in")
	}
}

func TestDivider(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Column().Children(func() {
			Divider(DividerOptions{Label: func() string { return "or" }})
			Divider(DividerOptions{})
		})
	}, 300, 200)
	uitest.Settles(t, tt, "Divider growth")
	if !tt.HasText("or") {
		t.Error("label missing")
	}
}

func TestVDivider(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Row().Style(s.Height(30)).Children(func() {
			ui.Text("Left")
			VDivider()
			ui.Text("Right")
		})
	}, 300, 200)
	uitest.Settles(t, tt, "VDivider growth")
	if uitest.Find(t, tt, "Right").X <= uitest.Find(t, tt, "Left").X {
		t.Error("divider disturbed the row")
	}
}

func TestGutter(t *testing.T) {
	n := ui.NewSignal(2.0)
	var c *ui.Context
	tt := uitest.Open(t, func() {
		c = ui.Current()
		ui.Row().Children(func() {
			ui.Text("Left")
			Gutter(n)
			ui.Text("Right")
		})
	}, 300, 200)
	check := func(want float32) {
		t.Helper()
		l, r := uitest.Find(t, tt, "Left"), uitest.Find(t, tt, "Right")
		if got := r.X - (l.X + l.W); abs(got-want) > 0.5 {
			t.Errorf("gap %v, want %v", got, want)
		}
	}
	check(8)
	n.Set(6)
	tt.Frame()
	uitest.Settles(t, tt, "Gutter resize")
	check(24)
	spaced(tt, c.SetTheme, 5)
	check(30)
}

func TestBar(t *testing.T) {
	tt := uitest.Open(t, func() { Bar(text("Start"), text("Center"), text("End")) }, 400, 200)
	uitest.Settles(t, tt, "Bar slots")
	start, center, end := uitest.Find(t, tt, "Start"), uitest.Find(t, tt, "Center"), uitest.Find(t, tt, "End")
	if !(start.X < center.X && center.X < end.X) {
		t.Errorf("slot order %v %v %v", start, center, end)
	}
	if got := center.X + center.W/2; abs(got-200) > 1 {
		t.Errorf("center at %v", got)
	}
}

func TestPageHeader(t *testing.T) {
	clicked := false
	tt := uitest.Open(t, func() {
		PageHeader("Projects", PageHeaderOptions{
			Subtitle: func() string { return "All projects" },
			Actions:  func() { ui.Button("New").OnClick(func() { clicked = true }) },
		})
	}, 500, 200)
	uitest.Settles(t, tt, "PageHeader")
	uitest.Find(t, tt, "Projects")
	uitest.Find(t, tt, "All projects")
	uitest.Click(t, tt, "New")
	if !clicked {
		t.Error("action slot did not click")
	}
}

func TestPageFooter(t *testing.T) {
	tt := uitest.Open(t, func() { PageFooter(text("Terms")) }, 300, 200)
	uitest.Settles(t, tt, "PageFooter")
	uitest.Find(t, tt, "Terms")
}

func TestPaneShowsItsState(t *testing.T) {
	open := ui.NewSignal(true)
	tt := uitest.Open(t, func() { Pane("Properties", open, text("Width")) }, 300, 200)
	// The chevron sits 13 DIP in, before the title.
	look := func(expanded bool) string {
		t.Helper()
		tt.Frame()
		tt.Advance(time2s)
		if n, ok := tt.AccessByRole(ui.RoleButton, "Properties"); !ok || n.Expanded != expanded {
			t.Errorf("head %+v, want expanded %v", n, expanded)
		}
		title := uitest.Find(t, tt, "Properties")
		return crop(tt.Image(), ui.Rect{X: 13, Y: title.Y, W: 16, H: title.H})
	}
	down := look(true)
	open.Set(false)
	if look(false) == down {
		t.Error("the chevron did not turn")
	}
	open.Set(true)
	if look(true) != down {
		t.Error("the chevron did not turn back")
	}
}

func TestPane(t *testing.T) {
	open, changed, before := ui.NewSignal(true), 0, uitest.Baseline()
	var root ui.Element
	tt := uitest.Open(t, func() {
		root = Pane("Properties", open, func() { ui.Box().Label("Width").Style(s.Size(100, 100)) }).
			OnChange(func() { changed++ })
	}, 300, 200)
	uitest.Rests(t, tt, "Pane")
	height := func() float32 { return root.LayoutBounds().H }
	opened := height()
	header := uitest.Find(t, tt, "Properties")
	closed := header.Y + header.H
	between := func(what string) {
		t.Helper()
		tt.Advance(50 * time.Millisecond)
		if h := height(); h <= closed || h >= opened {
			t.Errorf("%s pane height jumped to %v, want %v to %v", what, h, closed, opened)
		}
	}
	uitest.Click(t, tt, "Properties")
	between("closing")
	uitest.Settles(t, tt, "Pane close")
	if open.Peek() || changed != 1 || tt.HasText("Width") {
		t.Errorf("open %v, changed %d", open.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Toggle)
	uitest.Click(t, tt, "Properties")
	between("opening")
	uitest.Settles(t, tt, "Pane open")
	if !open.Peek() || changed != 2 {
		t.Errorf("reopen: open %v, changed %d", open.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Toggle, sound.Toggle)
	uitest.Find(t, tt, "Width")
	open.Set(false)
	tt.Frame()
	uitest.Settles(t, tt, "Pane closed from outside")
	if changed != 2 || tt.HasText("Width") {
		t.Errorf("closed from outside: changed %d, texts %q", changed, tt.Texts())
	}
	uitest.Cues(t, before, sound.Toggle, sound.Toggle)
}
