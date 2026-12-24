package gallery

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestFeedbackDemosLog(t *testing.T) {
	click := func(names ...string) func(*testing.T, *ui.Tester) {
		return func(t *testing.T, tt *ui.Tester) {
			for _, name := range names {
				uitest.Click(t, tt, name)
				tt.Advance(500 * time.Millisecond)
			}
		}
	}
	wait := func(d time.Duration) func(*testing.T, *ui.Tester) {
		return func(_ *testing.T, tt *ui.Tester) { tt.Advance(d) }
	}
	typed := func(field, text string) func(*testing.T, *ui.Tester) {
		return func(t *testing.T, tt *ui.Tester) {
			uitest.Click(t, tt, field)
			tt.Type(text)
		}
	}
	type act = func(*testing.T, *ui.Tester)
	steps := []string{"value: 0.75", "value: 1.00", "value: 0.75"}
	cases := map[string]struct {
		do   []act
		want []string
	}{
		"DismissibleAlert": {[]act{click("Dismiss", "Show again")}, []string{"dismissed", "shown"}},
		"Banner":           {[]act{click("Update", "Dismiss", "Show again")}, []string{"update", "closed", "shown"}},
		"Toaster": {[]act{click("Toast info", "Undo", "Toast success", "Close", "Toast error"), wait(5 * time.Second)},
			[]string{"added 1", "undo 1", "closed 1", "added 2", "closed 2", "added 3", "closed 3"}},
		"ToastCard":        {[]act{click("Copy link", "Close")}, []string{"copy link", "close"}},
		"Snackbar":         {[]act{click("Undo", "Archive")}, []string{"undo", "archived"}},
		"ProgressBar":      {[]act{click("More", "More", "More", "Less")}, steps},
		"StripedProgress":  {[]act{click("More", "More", "More", "Less")}, steps},
		"SegmentProgress":  {[]act{click("More", "More", "More", "Less")}, steps},
		"ProgressRing":     {[]act{click("More", "Less")}, []string{"value: 1.00", "value: 0.75"}},
		"Gauge":            {[]act{click("More", "More", "More", "Less")}, steps},
		"EmptyState":       {[]act{click("Compose")}, []string{"compose"}},
		"ErrorState":       {[]act{click("Retry")}, []string{"retry"}},
		"SuccessState":     {[]act{click("View order")}, []string{"view order"}},
		"NotFound":         {[]act{click("Go home")}, []string{"home"}},
		"OfflineState":     {[]act{click("Retry")}, []string{"retry"}},
		"LoadingVeil":      {[]act{click("Reload", "Reload"), wait(2 * time.Second), click("Reload")}, []string{"reloading", "reloading"}},
		"Busy":             {[]act{click("Toggle", "Toggle")}, []string{"busy: true", "busy: false"}},
		"UploadProgress":   {[]act{click("Advance", "Add", "Clear done")}, []string{"advanced", "added", "cleared"}},
		"StepCount":        {[]act{click("Next", "Next", "Next", "Next")}, []string{"step: 3", "step: 4", "step: 5"}},
		"TimeLeftBar":      {[]act{click("Start 5 s")}, []string{"started"}},
		"RetryIn":          {[]act{click("Retry", "Fail", "Retry in 5 s"), wait(5 * time.Second), click("Retry")}, []string{"retry", "failed", "retry"}},
		"ErrorList":        {[]act{click("Email is invalid", "Name is required"), typed("Name", "Ada")}, []string{"focused: email", "focused: name", "name length: 3"}},
		"FieldError":       {[]act{typed("Username", "c")}, []string{"length: 3"}},
		"Attention":        {[]act{click("Try the new editor")}, []string{"clicked"}},
		"Beacon":           {[]act{click("What is new")}, []string{"tip toggled"}},
		"SaveStatus":       {[]act{click("Edit")}, []string{"saving"}},
		"SyncStatus":       {[]act{click("Syncing", "Failed")}, []string{"state: Syncing", "state: Failed"}},
		"ConnectionStatus": {[]act{click("Set Offline", "Set Online")}, []string{"state: Offline", "state: Online"}},
		"QuotaBar":         {[]act{click("Add seat")}, []string{"seats: 7"}},
		"Strength":         {[]act{typed("Password", "2")}, []string{"length: 7"}},
		"LevelMeter":       {[]act{click("Level")}, []string{"level: 0.50"}},
		"Battery":          {[]act{click("Charging", "Level")}, []string{"charging: true", "level: 0.50"}},
		"Signal":           {[]act{click("Weaker", "Stronger", "Stronger", "Stronger")}, []string{"bars: 2", "bars: 3", "bars: 4"}},
		"AnnouncementBar":  {[]act{wait(5500 * time.Millisecond)}, []string{"rotated", "rotated"}},
		"UndoToast": {[]act{click("Delete message", "Undo", "Delete message", "Close", "Delete message"), wait(6 * time.Second)},
			[]string{"deleted", "undo", "deleted", "closed", "deleted", "closed"}},
		"UnlockToast": {[]act{click("Finish lesson")}, []string{"unlocked"}},
	}
	quiet := []string{"Alert", "Callout", "InlineMessage", "Notice", "IndeterminateBar", "Spin", "DotsLoader", "PulseLoader", "BarsLoader",
		"OrbitLoader", "Skeleton", "SkeletonText", "SkeletonCard", "SkeletonList", "Maintenance", "Hint", "LiveDot", "StorageBar", "ServiceStatus"}
	ran := 0
	for _, e := range Entries() {
		if e.Category != "feedback" {
			continue
		}
		t.Run(e.Name, func(t *testing.T) {
			ran++
			tc, ok := cases[e.Name]
			if ok == slices.Contains(quiet, e.Name) {
				t.Fatal("must be either a case or quiet")
			}
			var logs []string
			tt := uitest.Open(t, uitest.Padded(func() { e.Demo(func(l string) { logs = append(logs, l) }) }), 600, 500)
			tt.Advance(time.Second)
			for _, do := range tc.do {
				do(t, tt)
			}
			if !slices.Equal(logs, tc.want) {
				t.Errorf("logs %q, want %q", logs, tc.want)
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

// openFeedback shows a demo alone, one second in.
func openFeedback(t *testing.T, demo func(func(string))) *ui.Tester {
	t.Helper()
	tt := uitest.Open(t, uitest.Padded(func() { demo(func(string) {}) }), 600, 400)
	tt.Advance(time.Second)
	return tt
}

func TestFeedbackDemosFollowTheirState(t *testing.T) {
	ran := 0
	for _, tc := range []struct {
		name, press, now, later string
		demo                    func(func(string))
		after                   time.Duration
	}{
		{"SaveStatus", "Edit", "Saving…", "Saved", demoSaveStatus, 1500 * time.Millisecond},
		{"LoadingVeil", "Reload", "Loading", "", demoLoadingVeil, 2 * time.Second},
		{"RetryIn", "Fail", "Retry in 5 s", "Retry", demoRetryIn, 5 * time.Second},
		{"UploadProgress", "Advance", "60%", "", demoUploadProgress, 0},
		{"StepCount", "Next", "Step 3 of 5", "", demoStepCount, 0},
		{"Gauge", "More", "75%", "", demoGauge, 0},
		{"QuotaBar", "Add seat", "7 of 10", "", demoQuotaBar, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			tt := openFeedback(t, tc.demo)
			if _, ok := tt.Find(tc.now); ok {
				t.Fatalf("%q shown before the press", tc.now)
			}
			uitest.Click(t, tt, tc.press)
			tt.Advance(400 * time.Millisecond)
			uitest.Find(t, tt, tc.now)
			if tc.after == 0 {
				return
			}
			tt.Advance(tc.after)
			if _, ok := tt.Find(tc.now); ok {
				t.Errorf("%q still shown", tc.now)
			}
			if tc.later != "" {
				uitest.Find(t, tt, tc.later)
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}
