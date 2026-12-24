package devtools

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestServiceMap(t *testing.T) {
	services := []Service{{Name: "web"}, {Name: "api"}, {Name: "db", State: HealthDown}}
	calls := []Call{{From: "web", To: "api", Rate: "40/s"}, {From: "api", To: "db", Rate: "90/s", Failing: true}}
	selected := ui.NewSignal("")
	tt := open(t, func() { ServiceMap(services, calls, selected, ServiceMapOptions{}) }, 520, 400)
	shows(t, tt, "Pick a service to see its calls")
	before := uitest.Baseline()
	uitest.Click(t, tt, "api")
	uitest.Cues(t, before, sound.Select)
	uitest.Settles(t, tt, "the change")
	if selected.Peek() != "api" {
		t.Errorf("selected %q", selected.Peek())
	}
	shows(t, tt, "40/s", "90/s", "Healthy")
	panics(t, `devtools: ServiceMap "Service map" calls form a loop`, func() {
		ServiceMap(services, append(calls, Call{From: "db", To: "web"}), ui.NewSignal(""), ServiceMapOptions{})
	})
	panics(t, `devtools: ServiceMap call "web" to "cache" needs two known services`, func() {
		ServiceMap(services, []Call{{From: "web", To: "cache"}}, ui.NewSignal(""), ServiceMapOptions{})
	})
}

func TestHealthCounts(t *testing.T) {
	runs := make([]bool, 60)
	for i := range runs {
		runs[i] = i != 7
	}
	checks := []Check{{Endpoint: "GET /a", History: runs}, {Endpoint: "GET /b", State: HealthDegraded, History: []bool{true}}}
	tt := open(t, func() { Health(checks, HealthOptions{}) }, 500, 300)
	shows(t, tt, "1 of 2 healthy", "98.3% passed", "100.0% passed")
	tt = open(t, func() { Health(checks[:1], HealthOptions{}) }, 500, 300)
	shows(t, tt, "All healthy")
	panics(t, `devtools: Health "x" needs a non-negative latency and at most 60 checks`, func() {
		Health([]Check{{Endpoint: "x", History: make([]bool, 61)}}, HealthOptions{})
	})
}

func TestQueuesDepth(t *testing.T) {
	qs := []Queue{{Name: "emails", Depth: 1500, Workers: 1, Oldest: 4 * time.Minute}, {Name: "hooks", Depth: 3}}
	tt := open(t, func() { Queues(qs, QueuesOptions{}) }, 500, 300)
	shows(t, tt, "1,503 waiting", "1 worker", "0 workers", "oldest 4m 0s")
	panics(t, `devtools: Queues "Queues" total depth overflows`, func() {
		Queues([]Queue{{Name: "a", Depth: math.MaxInt64}, {Name: "b", Depth: 1}}, QueuesOptions{})
	})
}

func TestCronCountsDown(t *testing.T) {
	tt := uitest.Open(t, uitest.Padded(func() {
		start := ui.Current().Now()
		Cron([]CronJob{{Name: "sync", Schedule: "*/5 * * * *", Next: start.Add(2*time.Minute + 14*time.Second)},
			{Name: "prune", Schedule: "@hourly", Paused: true},
			{Name: "far", Schedule: "@yearly", Next: time.Date(2500, 1, 1, 0, 0, 0, 0, time.UTC)}}, CronOptions{})
	}), 500, 400)
	tt.Frame()
	shows(t, tt, "in 2m 14s", "Paused")
	tt.Advance(1500 * time.Millisecond)
	shows(t, tt, "in 2m 13s")
	tt.Advance(3 * time.Minute)
	shows(t, tt, "Due now")
	for _, s := range tt.Texts() {
		if strings.HasPrefix(s, "in -") {
			t.Errorf("far job reads %q", s)
		}
	}
}

func TestWebhooksRetry(t *testing.T) {
	ds := []Delivery{{ID: "a", Event: "order.created", URL: "https://x", Status: 200, Attempts: 1},
		{ID: "b", Event: "payment.failed", URL: "https://y", Attempts: 3}}
	retry := ui.NewSignal("")
	tt := open(t, func() { Webhooks(ds, retry, WebhooksOptions{}) }, 500, 300)
	shows(t, tt, "1 failing", "Timeout", "1 attempt", "3 attempts")
	if _, ok := tt.Find("Retry order.created"); ok {
		t.Error("a delivered hook offers retry")
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Retry payment.failed")
	uitest.Cues(t, before, sound.Send)
	if retry.Peek() != "b" {
		t.Errorf("retry = %q", retry.Peek())
	}
	panics(t, `devtools: Webhooks "c" needs an event, URL, one attempt and a status of 0 or 100-599`, func() {
		Webhooks([]Delivery{{ID: "c", Event: "e", URL: "u", Status: 42, Attempts: 1}}, ui.NewSignal(""), WebhooksOptions{})
	})
}

func TestSecretsReveal(t *testing.T) {
	secrets := list(Secret{Name: "API_KEY", Value: "abc123"}, Secret{Name: "DB_URL", Value: "postgres://x"})
	tt := open(t, func() { Secrets(secrets, SecretsOptions{}) }, 500, 300)
	all := func() string { return strings.Join(tt.Texts(), "|") }
	if strings.Contains(all(), "abc123") || strings.Contains(all(), "postgres") {
		t.Fatalf("hidden secret shown: %q", tt.Texts())
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Reveal API_KEY")
	uitest.Cues(t, before, sound.Toggle)
	uitest.Settles(t, tt, "the change")
	if !tt.HasExactText("abc123") || strings.Contains(all(), "postgres://x") {
		t.Errorf("reveal one: %q", tt.Texts())
	}
	swap(secrets)
	uitest.Settles(t, tt, "the change")
	if !tt.HasExactText("abc123") || strings.Contains(all(), "postgres://x") {
		t.Errorf("reveal followed position, not name: %q", tt.Texts())
	}
	uitest.Click(t, tt, "Hide API_KEY")
	uitest.Settles(t, tt, "the change")
	if strings.Contains(all(), "abc123") {
		t.Error("hide left the value shown")
	}
}

func TestRateLimitRounding(t *testing.T) {
	cases := []struct {
		used, limit int64
		want        []string
	}{
		{999, 1000, []string{"99%", "1 left"}},
		{1000, 1000, []string{"100%", "Limited"}},
		{math.MaxInt64, 1, []string{"100%", "Limited"}},
		{0, 10, []string{"0%", "10 left"}},
	}
	for _, k := range cases {
		tt := open(t, func() { RateLimit(fixed(k.used), fixed(k.limit), nil, RateLimitOptions{}) }, 420, 300)
		shows(t, tt, k.want...)
	}
	tt := uitest.Open(t, uitest.Padded(func() {
		until := ui.Current().Now().Add(3 * time.Second)
		RateLimit(fixed(int64(5)), fixed(int64(10)), fixed(until), RateLimitOptions{})
	}), 420, 300)
	tt.Frame()
	shows(t, tt, "Resets in 3s")
	tt.Advance(4 * time.Second)
	shows(t, tt, "Window reset")
}

func TestErrorsGroups(t *testing.T) {
	groups := list(ErrorGroup{ID: "a", Type: "TypeError", Message: "x", Count: 1, Users: 1, Trend: []float64{1, 3}},
		ErrorGroup{ID: "b", Type: "RangeError", Message: "y", Count: 1200, Users: 40, Resolved: true})
	selected := ui.NewSignal("")
	tt := open(t, func() { Errors(groups, selected, ErrorsOptions{}) }, 520, 300)
	shows(t, tt, "1,201 events", "1 user", "40 users", "Resolved")
	swapUnderPress(t, tt, "TypeError: x", func() { swap(groups) })
	if selected.Peek() == "b" {
		t.Error("a press on a picked b after the swap")
	}
	panics(t, `devtools: Errors "Errors" total count overflows`, func() {
		Errors([]ErrorGroup{{ID: "a", Type: "T", Count: math.MaxInt64}, {ID: "b", Type: "T", Count: 1}}, selected, ErrorsOptions{})
	})
	panics(t, `devtools: Errors "a" trend has a negative count`, func() {
		Errors([]ErrorGroup{{ID: "a", Type: "T", Count: 1, Trend: []float64{-1, 2}}}, selected, ErrorsOptions{})
	})
}

func TestPingSummary(t *testing.T) {
	ms := time.Millisecond
	hosts := []PingHost{
		{Name: "api", Seq: 4, Samples: []PingSample{{RTT: 10 * ms}, {RTT: 30 * ms}, {Lost: true}, {RTT: 20 * ms}}},
		{Name: "down", Seq: 2, Samples: []PingSample{{Lost: true}, {Lost: true}}},
		{Name: "huge", Seq: 2, Samples: []PingSample{{RTT: math.MaxInt64}, {RTT: math.MaxInt64 - 1}}},
	}
	tt := open(t, func() { Ping(hosts, PingOptions{}) }, 480, 400)
	shows(t, tt, "20 ms avg", "25% loss", "No replies")
	for _, s := range tt.Texts() {
		if strings.HasPrefix(s, "-") {
			t.Errorf("huge average reads %q", s)
		}
	}
	panics(t, `devtools: Ping "x" needs at most 120 samples and a count at least that`, func() {
		Ping([]PingHost{{Name: "x", Seq: 0, Samples: []PingSample{{}}}}, PingOptions{})
	})
}

func TestBuildLogFolds(t *testing.T) {
	steps := []BuildStep{{Name: "Checkout", State: StepDone, Duration: time.Second, Lines: []string{"cloned"}},
		{Name: "Lint", State: StepDone, Duration: time.Second},
		{Name: "Test", State: StepFailed, Duration: 2 * time.Second, Lines: []string{"--- FAIL: TestTotals"}}}
	tt := open(t, func() { BuildLog(steps, BuildLogOptions{}) }, 500, 400)
	shows(t, tt, "--- FAIL: TestTotals", "Failed", "4 s")
	lacks(t, tt, "cloned")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Checkout")
	uitest.Cues(t, before, sound.Toggle)
	uitest.Settles(t, tt, "the change")
	shows(t, tt, "cloned")
	// Lint has no output, so clicking it toggles nothing.
	_ = tt.Click("Lint")
	tt.Frame()
	uitest.Cues(t, before, sound.Toggle)
	panics(t, `devtools: BuildLog "Build" total time overflows`, func() {
		BuildLog([]BuildStep{{Name: "a", Duration: math.MaxInt64}, {Name: "b", Duration: 1}}, BuildLogOptions{})
	})
}

func TestCacheRate(t *testing.T) {
	cases := []struct {
		s    CacheStats
		want string
	}{
		{CacheStats{Hits: 99999, Misses: 1, Capacity: 1}, "99.9%"},
		{CacheStats{Hits: 1, Misses: 99999, Capacity: 1}, "0.1%"},
		{CacheStats{Hits: 3, Misses: 1, Capacity: 1}, "75.0%"},
		{CacheStats{Capacity: 1}, "No requests"},
	}
	for _, k := range cases {
		tt := open(t, func() { Cache(fixed(k.s), CacheOptions{}) }, 460, 400)
		shows(t, tt, k.want)
	}
	panics(t, `devtools: Cache "Cache" needs non-negative counts and a size within a positive capacity`, func() {
		Cache(fixed(CacheStats{Size: 2, Capacity: 1}), CacheOptions{})
	})
}

func TestTogglesReportAndFit(t *testing.T) {
	stamp := "2026-10-25T10:35:16.123456789-04:00 (America/New_York)"
	changes := 0
	tt := open(t, func() {
		Secrets([]Secret{{Name: "API_KEY", Value: "abc123", Updated: stamp}}, SecretsOptions{}).OnChange(func() { changes++ })
	}, 320, 300)
	name, eye, when := uitest.Find(t, tt, "API_KEY"), uitest.Find(t, tt, "Reveal API_KEY"), uitest.Find(t, tt, stamp)
	if name.W <= 0 || name.X+name.W > eye.X || when.X+when.W > eye.X {
		t.Errorf("name %v and time %v crowd the reveal button %v", name, when, eye)
	}
	uitest.Click(t, tt, "Reveal API_KEY")
	if changes != 1 {
		t.Errorf("reveal reported %d changes", changes)
	}
	changes = 0
	tt = open(t, func() {
		BuildLog([]BuildStep{{Name: "Checkout", State: StepDone, Lines: []string{"cloned"}}}, BuildLogOptions{}).OnChange(func() { changes++ })
	}, 500, 300)
	uitest.Click(t, tt, "Checkout")
	if changes != 1 {
		t.Errorf("a fold reported %d changes", changes)
	}
}
