package feedback

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestLoadingVeilAndBusy(t *testing.T) {
	loading := ui.NewSignal(false)
	tt := uitest.Open(t, uitest.Padded(func() {
		LoadingVeil(loading, LoadingVeilOptions{}, func() { ui.Text("Report").Style(s.Padding(40)) })
		Busy(loading, "Saving draft", "Draft saved")
	}), 400, 300)
	uitest.Find(t, tt, "Draft saved")
	tt.Advance(time.Second)
	if tt.Animating() || tt.FrameRequested() || tt.HasText("Loading") {
		t.Fatal("idle veil animates or shows")
	}
	named := func(want string) {
		t.Helper()
		if _, ok := tt.AccessByRole(ui.RoleStatus, want); !ok {
			t.Errorf("Busy is not named %q", want)
		}
	}
	named("Draft saved")
	change(tt, loading, true)
	uitest.Find(t, tt, "Loading")
	uitest.Find(t, tt, "Saving draft")
	named("Saving draft")
	loops(t, tt, "veil spinner")
	change(tt, loading, false)
	uitest.Settles(t, tt, "veil fade out")
	if tt.HasText("Loading") {
		t.Error("veil stayed")
	}
	uitest.Find(t, tt, "Draft saved")
	panics(t, "feedback: LoadingVeil needs content", func() { LoadingVeil(false, LoadingVeilOptions{}, nil) })
	panics(t, "feedback: Busy needs working and done text", func() { Busy(false, "", "x") })
}

func TestUploadProgress(t *testing.T) {
	ups := ui.NewSignalFunc([]Upload{{"a", "a.png", 0.2}, {"b", "b.pdf", 1}}, nil)
	tt := uitest.Open(t, func() { UploadProgress(ups) }, 400, 300)
	uitest.Find(t, tt, "20%")
	uitest.Find(t, tt, "100%")
	uitest.Rests(t, tt, "arrival")
	first := uitest.Find(t, tt, "a.png").Y
	change(tt, ups, []Upload{{"a", "a.png", 0.6}, {"b", "b.pdf", 1}})
	uitest.Find(t, tt, "60%")
	uitest.Settles(t, tt, "bar fill")
	change(tt, ups, []Upload{{"b", "b.pdf", 1}})
	uitest.Settles(t, tt, "row exit")
	if tt.HasText("a.png") {
		t.Error("removed row stayed")
	}
	if y := uitest.Find(t, tt, "b.pdf").Y; y != first {
		t.Errorf("the row left sits at %v, want %v", y, first)
	}
	change(tt, ups, nil)
	uitest.Rests(t, tt, "last row exit")
	if tt.HasText("b.pdf") {
		t.Error("last row stayed")
	}
	panics(t, "feedback: UploadProgress needs distinct file names", func() {
		UploadProgress([]Upload{{"1", "a", 0}, {"2", "a", 0}})
	})
	panics(t, "feedback: UploadProgress duplicate key 1 (keys must be unique)", func() {
		UploadProgress([]Upload{{"1", "a", 0}, {"1", "b", 0}})
	})
	panics(t, "feedback: UploadProgress needs a value from 0 to 1", func() { UploadProgress([]Upload{{"1", "a", 2}}) })
}

func TestStepCount(t *testing.T) {
	step := ui.NewSignal(2)
	tt := uitest.Open(t, wide(300, func() { StepCount(step.Get, 5, StepCountOptions{}) }), 300, 120)
	uitest.Find(t, tt, "Step 2 of 5")
	change(tt, step, 3)
	uitest.Find(t, tt, "Step 3 of 5")
	uitest.Settles(t, tt, "step fill")
	bar, ok := tt.AccessByRole(ui.RoleProgress, "Step 3 of 5")
	if !ok {
		t.Fatal("the bar is not named by the step")
	}
	y, accent := int(bar.Bounds.Y+bar.Bounds.H/2), ui.LightTheme().Accent
	if !tinted(tt, 170, y, accent) || tinted(tt, 190, y, accent) {
		t.Error("the bar does not end at 3 of 5")
	}
	panics(t, "feedback: StepCount needs 0 <= step <= total, total >= 1", func() {
		StepCount(func() int { return 6 }, 5, StepCountOptions{})
	})
}

func TestTimeLeftBar(t *testing.T) {
	ends := ui.NewSignal(time.Time{})
	tt := uitest.Open(t, func() {
		now := ui.Current().Now()
		ui.Column().Style(s.Width(400)).Children(func() {
			TimeLeftBar("Session", func() time.Time {
				if e := ends.Get(); !e.IsZero() {
					return e
				}
				return now.Add(2 * time.Second)
			}, 2*time.Second)
		})
	}, 400, 40)
	th := ui.LightTheme()
	r := uitest.Find(t, tt, "Session")
	at := func(f float32, k s.Color) bool { return tinted(tt, int(r.X+r.W*f), int(r.Y+r.H/2), k) }
	if !at(0.9, th.Accent) {
		t.Error("fresh bar not full")
	}
	tt.Advance(time.Second)
	if !at(0.25, th.Accent) || at(0.75, th.Accent) {
		t.Errorf("half drained: 25%%=%v 75%%=%v", at(0.25, th.Accent), at(0.75, th.Accent))
	}
	if !tt.FrameRequested() {
		t.Error("bar stopped draining")
	}
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	if at(0.25, th.Accent) || !at(0.75, th.Accent) {
		t.Errorf("right to left: 25%%=%v 75%%=%v", at(0.25, th.Accent), at(0.75, th.Accent))
	}
	tt.SetDirection(ui.LeftToRight)
	tt.Advance(2 * time.Second)
	if tt.FrameRequested() || !at(0.05, th.Border) {
		t.Errorf("drained bar: pending %v, empty %v", tt.FrameRequested(), at(0.05, th.Border))
	}
	if n := tt.Timers(); n != 0 {
		t.Errorf("%d timers after the end", n)
	}
	change(tt, ends, tt.Now().Add(2*time.Second))
	if !at(0.9, th.Accent) || !tt.FrameRequested() {
		t.Error("a new end does not fill the bar")
	}
	panics(t, "feedback: TimeLeftBar needs a label and a positive total", func() {
		TimeLeftBar("x", func() time.Time { return time.Time{} }, 0)
	})
}

func TestRetryIn(t *testing.T) {
	at := ui.NewSignal(time.Time{})
	clicks := 0
	tt := uitest.Open(t, func() {
		now := ui.Current().Now()
		RetryIn(func() time.Time {
			if a := at.Get(); !a.IsZero() {
				return a
			}
			return now.Add(2500 * time.Millisecond)
		}, func() { clicks++ }, RetryInOptions{})
	}, 300, 100)
	uitest.Find(t, tt, "Retry in 3 s")
	tt.Advance(600 * time.Millisecond)
	uitest.Find(t, tt, "Retry in 2 s")
	if err := tt.Click("Retry in 2 s"); err == nil && clicks > 0 {
		t.Error("disabled button clicked")
	}
	tt.Advance(2 * time.Second)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Retry")
	if clicks != 1 {
		t.Fatalf("clicks %d", clicks)
	}
	uitest.Cues(t, before, sound.Tap)
	change(tt, at, tt.Now().Add(5*time.Second))
	uitest.Find(t, tt, "Retry in 5 s")
	tt.Advance(6 * time.Second)
	uitest.Click(t, tt, "Retry")
	if n := tt.Timers(); clicks != 2 || n != 0 {
		t.Errorf("clicks %d, %d timers after the wait", clicks, n)
	}
	far := uitest.Open(t, func() {
		end := ui.Current().Now().AddDate(300, 0, 0)
		RetryIn(func() time.Time { return end }, func() {}, RetryInOptions{})
	}, 300, 100)
	if _, ok := far.Find("Retry in 9223372037 s"); !ok {
		t.Errorf("far deadline shows %q", far.Texts())
	}
}

func TestAttentionKeepsContent(t *testing.T) {
	on, v := ui.NewSignal(false), ui.NewSignal("")
	tt := uitest.Open(t, func() {
		Attention(on, func() { ui.TextInput(v).Label("Name") })
	}, 300, 100)
	uitest.Click(t, tt, "Name")
	for _, now := range []bool{false, true, false} {
		change(tt, on, now)
		if !tt.Focused("Name") {
			t.Fatalf("on=%v: content lost focus", now)
		}
		tt.Advance(time.Second)
		if tt.Animating() != now && !now {
			t.Error("the ring pulses while off")
		}
	}
	panics(t, "feedback: Attention needs content", func() { Attention(true, nil) })
}

func TestErrorListAndFieldError(t *testing.T) {
	a, b, msg := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	errs, title := ui.NewSignalFunc[[]FormError](nil, nil), ui.NewSignal("")
	var field ui.Element
	tt := uitest.Open(t, uitest.Padded(func() {
		name := ui.TextInput(a).Label("Name")
		email := ui.TextInput(b).Label("Email")
		field = name
		first := []FormError{{"name", "Name is required", name}, {"email", "Email is invalid", email}}
		ErrorList(func() []FormError {
			if l := errs.Get(); l != nil {
				return l
			}
			return first
		}, ErrorListOptions{Title: title.Get})
		FieldError(msg)
	}), 400, 400)
	uitest.Find(t, tt, "Fix these fields")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Email is invalid")
	tt.Frame()
	if !tt.Focused("Email") {
		t.Error("click did not focus the field")
	}
	uitest.Cues(t, before, sound.Tap)
	uitest.Rests(t, tt, "list")
	change(tt, title, "One field to fix")
	uitest.Find(t, tt, "One field to fix")
	shakes := func(text string) {
		t.Helper()
		change(tt, msg, text)
		r, moved := uitest.Find(t, tt, text), false
		for range 8 {
			tt.Advance(50 * time.Millisecond)
			moved = moved || uitest.Find(t, tt, text).X != r.X
		}
		if !moved {
			t.Errorf("%q did not shake", text)
		}
		uitest.Rests(t, tt, "shake")
	}
	shakes("Too short")
	shakes("Too long")
	change(tt, msg, "")
	uitest.Settles(t, tt, "message exit")
	if tt.HasText("Too long") {
		t.Error("the message stayed")
	}
	listed := []FormError{{"name", "Name is taken", field}}
	change(tt, errs, listed)
	uitest.Find(t, tt, "Name is taken")
	if _, ok := tt.AccessByRole(ui.RoleButton, "Name is taken"); !ok {
		t.Error("the row is not named by its new message")
	}
	errs.Set([]FormError{})
	tt.Frame()
	if tt.HasText("Name is taken") {
		t.Error("the errors stayed")
	}
	const text = "feedback: ErrorList errors need a message and a field"
	panics(t, text, func() { ErrorList([]FormError{{"x", "x", ui.Element{}}}, ErrorListOptions{}) })
	panics(t, "feedback: ErrorList needs errors", func() { ErrorList([]FormError{}, ErrorListOptions{}) })
}

func TestHintAttentionBeacon(t *testing.T) {
	toggles := 0
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Gap(12), s.Padding(20)).Children(func() {
			Hint("Use 8 characters or more.")
			Attention(true, func() { ui.Button("New") })
			Beacon("What is new", "Charts now export to PNG.").OnChange(func() { toggles++ })
		})
	}, 400, 400)
	uitest.Find(t, tt, "Use 8 characters or more.")
	loops(t, tt, "attention and beacon")
	before := uitest.Baseline()
	uitest.Click(t, tt, "What is new")
	uitest.Find(t, tt, "Charts now export to PNG.")
	uitest.Cues(t, before, sound.Open)
	tt.Key(0, ui.KeyEscape)
	if toggles != 1 {
		t.Errorf("one click and Escape reported %d toggles", toggles)
	}
	if !tt.HasExactText("New") {
		t.Error("attention lost its content")
	}
	panics(t, "feedback: Hint needs text", func() { Hint("") })
	panics(t, "feedback: Beacon needs a label and a tip", func() { Beacon("x", "") })
}

func TestLoadingVeilBlocksItsContent(t *testing.T) {
	loading, clicks := ui.NewSignal(false), 0
	tt := uitest.Open(t, func() {
		LoadingVeil(loading, LoadingVeilOptions{}, func() { ui.Button("Go").OnClick(func() { clicks++ }) })
	}, 300, 200)
	r := uitest.Find(t, tt, "Go")
	for _, step := range []struct {
		on   bool
		want int
	}{{false, 1}, {true, 1}, {false, 2}} {
		change(tt, loading, step.on)
		tt.Advance(time.Second)
		tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		if clicks != step.want {
			t.Errorf("loading %v: %d clicks, want %d", step.on, clicks, step.want)
		}
	}
}

func TestRetryInKeepsTheFocus(t *testing.T) {
	at, retries := ui.NewSignal(time.Time{}), 0
	var c *ui.Context
	tt := uitest.Open(t, func() {
		c = ui.Current()
		RetryIn(at.Get, func() {
			retries++
			at.Set(c.Now().Add(2 * time.Second))
		}, RetryInOptions{})
	}, 300, 100)
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a, _ := tt.AccessNamed("Retry in 2 s"); !a.Disabled || !tt.Focused("Retry in 2 s") {
		t.Errorf("waiting: disabled %v, focused %v", a.Disabled, tt.Focused("Retry in 2 s"))
	}
	tt.Key(0, ui.KeyEnter)
	uitest.Cues(t, before, sound.Tap)
	tt.Advance(3 * time.Second)
	if a, _ := tt.AccessNamed("Retry"); a.Disabled || !tt.Focused("Retry") {
		t.Errorf("waited: disabled %v, focused %v", a.Disabled, tt.Focused("Retry"))
	}
	tt.Key(0, ui.KeyEnter)
	if retries != 2 {
		t.Errorf("retries %d, want 2", retries)
	}
}

func TestRetryInLooksDisabledWhileItWaits(t *testing.T) {
	at := ui.NewSignal(time.Time{})
	tt := uitest.Open(t, func() { RetryIn(at.Get, func() {}, RetryInOptions{Wait: "Wait %d"}) }, 300, 100)
	r := uitest.Find(t, tt, "Retry")
	face := func() s.Color {
		tt.Advance(time.Second)
		p := tt.Image().RGBAAt(int(r.X)+5, int(r.Y+r.H/2))
		return s.RGB(p.R, p.G, p.B)
	}
	ready := face()
	change(tt, at, tt.Now().Add(time.Minute))
	waiting := face()
	mid := ui.Point{X: r.X + 5, Y: r.Y + r.H/2}
	tt.MoveTo(mid)
	if ready == waiting || face() != waiting {
		t.Errorf("ready %v, waiting %v, waiting under the pointer %v", ready, waiting, face())
	}
	high := uitest.Find(t, tt, "Wait 58").H
	tt.Press(mid, 0)
	tt.Advance(time.Second)
	if h := uitest.Find(t, tt, "Wait 57").H; h != high {
		t.Errorf("pressed in the wait it is %v high, want %v", h, high)
	}
	tt.Release(mid)
	change(tt, at, time.Time{})
	if face() == ready {
		t.Error("the hover did not come back")
	}
}
