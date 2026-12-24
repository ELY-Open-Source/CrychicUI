package feedback

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// toasts opens a Toaster, whose toasts add and end change.
func toasts(t *testing.T, o ToasterOptions) (tt *ui.Tester, add func(ui.Toast), end func(id string)) {
	t.Helper()
	var c *ui.Context
	tt = uitest.Open(t, func() {
		c = ui.Current()
		Toaster(o)
	}, 600, 500)
	add = func(toast ui.Toast) {
		c.AddToast(toast)
		tt.Frame()
	}
	return tt, add, func(id string) {
		c.CloseToast(id)
		tt.Frame()
	}
}

func TestToaster(t *testing.T) {
	acted := 0
	var actions, closes, order []string
	tt, show, _ := toasts(t, ToasterOptions{
		OnAction: func(id string) { actions = append(actions, id) },
		OnClose:  func(id string) { closes = append(closes, id) },
	})
	add := func() {
		show(ui.Toast{ID: "up", Title: "Uploaded", Description: "report.pdf", Type: "success", Timeout: -1,
			Action: "Open", OnAction: func() { acted++; order = append(order, "acted") }, OnClose: func() { order = append(order, "closed") }})
	}
	before := uitest.Baseline()
	add()
	uitest.Find(t, tt, "report.pdf")
	tt.Frame()
	uitest.Cues(t, before, sound.Notify)
	uitest.Settles(t, tt, "toast entry")
	uitest.Click(t, tt, "Open")
	if acted != 1 || !slices.Equal(actions, []string{"up"}) || closes != nil {
		t.Fatalf("action ran %d times, OnAction %q, OnClose %q", acted, actions, closes)
	}
	if !slices.Equal(order, []string{"acted", "closed"}) {
		t.Errorf("order %q", order)
	}
	add()
	uitest.Click(t, tt, "Close")
	tt.Advance(2 * time.Second)
	if tt.HasText("report.pdf") {
		t.Error("toast not closed")
	}
	if !slices.Equal(closes, []string{"up"}) || acted != 1 {
		t.Errorf("OnClose %q, action ran %d times", closes, acted)
	}
	uitest.Cues(t, before, sound.Notify, sound.Tap, sound.Notify, sound.Close)
}

func TestToasterUnknownType(t *testing.T) {
	uitest.Panics(t, "feedback: unknown toast type odd", func() {
		var c *ui.Context
		tt := ui.NewTester(func() {
			c = ui.Current()
			Toaster(ToasterOptions{})
		}, 200, 200)
		c.AddToast(ui.Toast{Title: "x", Type: "odd"})
		tt.Frame()
	})
}

func TestToasterEscapeAndFirstBuild(t *testing.T) {
	var closes []string
	tt := uitest.Open(t, func() {
		c := ui.Current()
		c.Post(func() { c.AddToast(ui.Toast{ID: "a", Title: "Hello", Timeout: -1, Action: "Go"}) })
		Toaster(ToasterOptions{OnClose: func(id string) { closes = append(closes, id) }})
	}, 500, 300)
	tt.Frame()
	if !tt.Animating() {
		t.Error("first toast did not slide in")
	}
	tt.Advance(time.Second)
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if tt.HasText("Hello") {
		t.Fatal("Escape left the toast")
	}
	uitest.Cues(t, before, sound.Close)
	if !slices.Equal(closes, []string{"a"}) {
		t.Errorf("OnClose %q", closes)
	}
}

func TestToasterTimeIsNoUserClose(t *testing.T) {
	closes := 0
	tt, show, _ := toasts(t, ToasterOptions{OnClose: func(string) { closes++ }})
	before := uitest.Baseline()
	show(ui.Toast{ID: "a", Title: "Saved"})
	uitest.Find(t, tt, "Saved")
	tt.Advance(6 * time.Second)
	if tt.HasText("Saved") || closes != 0 {
		t.Errorf("shown %v, OnClose ran %d times", tt.HasText("Saved"), closes)
	}
	uitest.Cues(t, before, sound.Notify)
}

func TestToasterHiddenToasts(t *testing.T) {
	for _, still := range []bool{false, true} {
		tt, show, end := toasts(t, ToasterOptions{})
		tt.SetReduceMotion(still)
		add := func(ids ...string) {
			for _, id := range ids {
				show(ui.Toast{ID: id, Title: "Toast " + id, Timeout: -1})
			}
		}
		n := sound.Notify
		before := uitest.Baseline()
		add("A", "B", "C")
		add("D")
		tt.Advance(time.Second)
		if tt.HasText("Toast A") {
			t.Fatal("oldest toast not hidden")
		}
		end("D")
		tt.Advance(time.Second)
		if !tt.HasText("Toast A") {
			t.Fatal("hidden toast did not come back")
		}
		uitest.Cues(t, before, n, n, n, n)
		end("A")
		add("A")
		uitest.Cues(t, before, n, n, n, n, n)
		tt.Advance(time.Second)
		end("A")
		add("A")
		uitest.Cues(t, before, n, n, n, n, n, n)
	}
}

func TestToasterClosedByTheUserIsNotHidden(t *testing.T) {
	tt, show, _ := toasts(t, ToasterOptions{})
	add := func(id string) {
		show(ui.Toast{ID: id, Title: "Toast " + id, Timeout: -1, Action: "Do " + id})
	}
	n := sound.Notify
	before := uitest.Baseline()
	add("A")
	add("B")
	add("C")
	tt.Advance(time.Second)
	uitest.Click(t, tt, "Do A")
	add("D")
	tt.Advance(time.Second)
	add("A")
	uitest.Cues(t, before, n, n, n, sound.Tap, n, n)
}

func TestToasterClosedAndAddedInOneClick(t *testing.T) {
	var show func(ui.Toast)
	toast := ui.Toast{ID: "a", Title: "Saved", Timeout: -1}
	tt, show, _ := toasts(t, ToasterOptions{OnClose: func(string) { show(toast) }})
	before := uitest.Baseline()
	show(toast)
	tt.Advance(time.Second)
	uitest.Click(t, tt, "Close")
	tt.Advance(time.Second)
	uitest.Find(t, tt, "Saved")
	uitest.Cues(t, before, sound.Notify, sound.Close, sound.Notify)
}
