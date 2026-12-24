package feedback

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestNilParametersAreNamed(t *testing.T) {
	var text func() string
	var on func() bool
	var number func() float64
	var step func() int
	var at func() time.Time
	open := ui.NewSignal(true)
	for _, tc := range []struct {
		component, label, what string
		view                   func()
	}{
		{"Alert", "", "title", func() { Alert(ToneInfo, text, "x") }},
		{"Alert", "x", "body", func() { Alert(ToneInfo, "x", text) }},
		{"Attention", "", "on", func() { Attention(on, func() {}) }},
		{"Banner", "x", "onAction", func() { Banner("x", "Do", nil, open, BannerOptions{}) }},
		{"Battery", "x", "level", func() { Battery("x", number, true) }},
		{"Battery", "x", "charging", func() { Battery("x", 1, on) }},
		{"Busy", "x", "busy", func() { Busy(on, "x", "y") }},
		{"ConnectionStatus", "", "state", func() { ConnectionStatus(nil, ConnectionStatusOptions{}) }},
		{"EmptyState", "x", "onAction", func() { EmptyState("inbox", "x", "", "Do", nil) }},
		{"ErrorList", "", "errors", func() { ErrorList((func() []FormError)(nil), ErrorListOptions{}) }},
		{"ErrorState", "Something went wrong", "onRetry", func() { ErrorState("x", nil, ErrorStateOptions{}) }},
		{"FieldError", "", "message", func() { FieldError(text) }},
		{"Gauge", "x", "value", func() { Gauge("x", number, 0, 1, GaugeOptions{}) }},
		{"LevelMeter", "x", "level", func() { LevelMeter("x", number) }},
		{"LoadingVeil", "Loading", "loading", func() { LoadingVeil(on, LoadingVeilOptions{}, func() {}) }},
		{"NotFound", "Page not found", "onHome", func() { NotFound(nil, NotFoundOptions{}) }},
		{"OfflineState", "You are offline", "onRetry", func() { OfflineState(nil, OfflineStateOptions{}) }},
		{"ProgressBar", "", "label", func() { ProgressBar(text, 1) }},
		{"ProgressBar", "x", "value", func() { ProgressBar("x", number) }},
		{"ProgressRing", "x", "value", func() { ProgressRing("x", number, ProgressRingOptions{}) }},
		{"QuotaBar", "x", "used", func() { QuotaBar("x", number, 1, QuotaBarOptions{}) }},
		{"RetryIn", "Retry", "at", func() { RetryIn(nil, func() {}, RetryInOptions{}) }},
		{"RetryIn", "Retry", "onRetry", func() { RetryIn(func() time.Time { return time.Time{} }, nil, RetryInOptions{}) }},
		{"SaveStatus", "", "saving", func() { SaveStatus(on, SaveStatusOptions{}) }},
		{"SegmentProgress", "x", "done", func() { SegmentProgress("x", 1, step) }},
		{"ServiceStatus", "", "services", func() { ServiceStatus((func() []Service)(nil), ServiceStatusOptions{}) }},
		{"Signal", "x", "strength", func() { Signal("x", step) }},
		{"Snackbar", "x", "onAction", func() { Snackbar("x", "Do", nil, open) }},
		{"StepCount", "", "step", func() { StepCount(step, 1, StepCountOptions{}) }},
		{"StorageBar", "x", "parts", func() { StorageBar("x", (func() []StoragePart)(nil), 1, StorageBarOptions{}) }},
		{"Strength", "x", "score", func() { Strength("x", step, StrengthOptions{}) }},
		{"StripedProgress", "x", "value", func() { StripedProgress("x", number) }},
		{"SuccessState", "x", "onAction", func() { SuccessState("x", "", "Do", nil) }},
		{"SyncStatus", "", "state", func() { SyncStatus(nil, SyncStatusOptions{}) }},
		{"TimeLeftBar", "x", "ends", func() { TimeLeftBar("x", at, time.Second) }},
		{"ToastCard", "x", "onClose", func() { ToastCard(ToneInfo, "x", "", nil, ToastCardOptions{}) }},
		{"UndoToast", "x", "onUndo", func() { UndoToast("x", open, nil, UndoToastOptions{}) }},
		{"UploadProgress", "", "uploads", func() { UploadProgress((func() []Upload)(nil)) }},
	} {
		panics(t, missing(tc.component, tc.label, tc.what), tc.view)
	}
}

func TestMetricsFollowAnotherSpacing(t *testing.T) {
	var c *ui.Context
	tt := uitest.Open(t, func() {
		c = ui.Current()
		ui.Column().Style(s.Width(500), s.Gap(8)).Children(func() {
			ToastCard(ToneInfo, "Card", "", func() {}, ToastCardOptions{})
			ProgressBar("Bar", 0.5)
			Spin("Spin", SpinOptions{})
			Battery("Battery", 1, false)
			Gauge("Gauge", 5, 0, 10, GaugeOptions{})
			SkeletonList(1)
		})
	}, 600, 600)
	fill := func() int { return count(tt, uitest.Find(t, tt, "Battery"), ui.LightTheme().Success) }
	was := map[string]ui.Rect{}
	names := []string{"Card", "Bar", "Spin", "Battery", "Gauge"}
	for _, name := range names {
		was[name] = uitest.Find(t, tt, name)
	}
	before := fill()
	th := *ui.LightTheme()
	th.Spacing = 6
	c.SetTheme(&th)
	tt.Frame()
	tt.Advance(time.Second)
	for name, want := range map[string]ui.Rect{"Card": {W: 540}, "Bar": {H: 9}, "Spin": {W: 36, H: 36}, "Battery": {H: 24}, "Gauge": {W: 216}} {
		r := uitest.Find(t, tt, name)
		if want.W != 0 && r.W != want.W || want.H != 0 && r.H != want.H {
			t.Errorf("%s is %v at Spacing 6 (%v at 4), want %v", name, r, was[name], want)
		}
	}
	if n := fill(); n < before*2 {
		t.Errorf("battery fill %d pixels at Spacing 6, %d at 4", n, before)
	}
}

func TestLaterListsAreChecked(t *testing.T) {
	ink := ui.LightTheme().Accent
	field := func() (f ui.Element) {
		at := ui.NewTester(func() { f = ui.Box() }, 10, 10)
		t.Cleanup(at.Close)
		return f
	}()
	errs := func(v *ui.Signal[[]FormError]) { ErrorList(v, ErrorListOptions{}) }
	parts := func(v *ui.Signal[[]StoragePart]) { StorageBar("x", v, 5, StorageBarOptions{}) }
	services := func(v *ui.Signal[[]Service]) { ServiceStatus(v, ServiceStatusOptions{}) }
	ups := func(v *ui.Signal[[]Upload]) { UploadProgress(v) }

	e, p, v, u := []FormError{{"a", "A", field}}, []StoragePart{{"a", "A", 1, ink}}, []Service{{"a", "A", 0, 1}}, []Upload{{"a", "A", 0}}
	panicsLater(t, "feedback: ErrorList duplicate key a (keys must be unique)", e, append(e, FormError{"a", "B", field}), errs)
	panicsLater(t, "feedback: ErrorList errors need a message and a field", e, []FormError{{"a", "", field}}, errs)
	panicsLater(t, `feedback: StorageBar "x" duplicate key a (keys must be unique)`, p, append(p, StoragePart{"a", "B", 1, ink}), parts)
	panicsLater(t, "feedback: StorageBar parts need distinct names and finite sizes", p, []StoragePart{{"a", "A", -1, ink}}, parts)
	panicsLater(t, "feedback: StorageBar needs a label, parts and a finite total over their sum", p, []StoragePart{{"a", "A", 6, ink}}, parts)
	panicsLater(t, "feedback: ServiceStatus duplicate key a (keys must be unique)", v, append(v, Service{"a", "B", 0, 1}), services)
	panicsLater(t, "feedback: ServiceStatus needs distinct names and known states", v, []Service{{"a", "A", 7, 1}}, services)
	panicsLater(t, "feedback: ServiceStatus needs a value from 0 to 1", v, []Service{{"a", "A", 0, 2}}, services)
	panicsLater(t, "feedback: UploadProgress duplicate key a (keys must be unique)", u, append(u, Upload{"a", "B", 0}), ups)
	panicsLater(t, "feedback: UploadProgress needs distinct file names", u, []Upload{{"a", "", 0}}, ups)
	panicsLater(t, "feedback: UploadProgress needs a value from 0 to 1", u, []Upload{{"a", "A", 2}}, ups)
}

func TestTimersEndWithTheirComponent(t *testing.T) {
	soon := func() func() time.Time {
		at := ui.Current().Now().Add(time.Minute)
		return func() time.Time { return at }
	}
	for name, view := range map[string]func(){
		"AnnouncementBar": func() { AnnouncementBar([]string{"One", "Two"}, AnnouncementBarOptions{}) },
		"RetryIn":         func() { RetryIn(soon(), func() {}, RetryInOptions{}) },
		"TimeLeftBar":     func() { TimeLeftBar("x", soon(), time.Minute) },
		"UndoToast":       func() { UndoToast("x", ui.NewSignal(true), func() {}, UndoToastOptions{}) },
	} {
		on := ui.NewSignal(true)
		tt := uitest.Open(t, func() { ui.Show(on, view) }, 500, 200)
		if n := tt.Timers(); n != 1 {
			t.Errorf("%s: %d timers, want 1", name, n)
		}
		change(tt, on, false)
		tt.Advance(time.Second)
		if n := tt.Timers(); n != 0 {
			t.Errorf("%s: %d timers once gone", name, n)
		}
	}
}

func TestReduceMotionKeepsTheFades(t *testing.T) {
	for name, view := range map[string]func(){
		"Attention":        func() { Attention(true, func() { ui.Text("New") }) },
		"Battery":          func() { Battery("x", 0.5, true) },
		"Beacon":           func() { Beacon("x", "y") },
		"ConnectionStatus": func() { ConnectionStatus(func() Connection { return Reconnecting }, ConnectionStatusOptions{}) },
		"LiveDot":          func() { LiveDot(LiveDotOptions{}) },
		"OfflineState":     func() { OfflineState(func() {}, OfflineStateOptions{}) },
	} {
		tt := uitest.Open(t, func() { ui.Box().Style(s.Padding(20)).Children(view) }, 400, 300)
		tt.SetReduceMotion(true)
		loops(t, tt, name)
		last, moved := string(tt.Image().Pix), 0
		for range 5 {
			tt.Advance(170 * time.Millisecond)
			if now := string(tt.Image().Pix); now != last {
				last, moved = now, moved+1
			}
		}
		if moved < 3 {
			t.Errorf("%s: %d of 5 frames differ under Reduce Motion", name, moved)
		}
	}
}
