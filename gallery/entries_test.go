package gallery

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Demos that move for ever; repeated names key by category.
var continuous = map[string]bool{"social/Live": true, "LessonPath": true, "TerminalWindow": true, "HeartRate": true, "DeadlineBadge": true, "PullRequest": true, "Checks": true, "LoadingDots": true, "ShimmerButton": true, "PulseButton": true, "Streak": true,
	"IndeterminateBar": true, "StripedProgress": true, "Spin": true, "DotsLoader": true, "PulseLoader": true,
	"BarsLoader": true, "OrbitLoader": true, "Skeleton": true, "SkeletonText": true, "SkeletonCard": true, "SkeletonList": true, "LoadingTable": true,
	"OfflineState": true, "Maintenance": true, "Attention": true, "Beacon": true, "LiveDot": true, "AnnouncementBar": true,
	"Typewriter": true, "WaveText": true, "Marquee": true, "VerticalMarquee": true, "Bob": true,
	"motion/Breathe": true, "Beat": true, "Spinning": true, "Orbit": true, "motion/Rings": true, "KeyPath": true, "TextShimmer": true,
	"GridBackdrop": true, "DotBackdrop": true, "GradientBackdrop": true, "Aurora": true, "Starfield": true, "Particles": true,
	"Snowfall": true, "Rainfall": true, "Bubbles": true, "Meteors": true, "Sparkles": true, "BorderBeam": true,
	"ConicBorder": true, "ShineBorder": true, "FlowingText": true, "ShinyText": true, "RetroGrid": true, "RippleBackdrop": true,
	"Waves": true, "Blob": true, "OrbitRings": true, "DotGlobe": true, "Beam": true, "ShimmerSurface": true, "Grain": true,
	"Vignette": true, "Frosted": true, "Scanlines": true, "Halftone": true, "Pattern": true, "MatrixRain": true, "Caret": true,
	"LightRays": true, "ConicSpin": true, "Plasma": true, "Flicker": true, "Mesh": true, "AnalogClock": true, "Slideshow": true, "Stories": true, "Typing": true, "ChatEmpty": true, "CallBanner": true, "StreamText": true, "Thinking": true, "ToolCall": true, "Plan": true, "TaskProgress": true, "VoiceOrb": true, "RunTimeline": true, "AgentAvatar": true, "AgentStatus": true, "AgentBoard": true, "SearchSteps": true, "StopButton": true, "ImageGenerating": true, "StreamCode": true, "code/Terminal": true, "files/SyncRow": true, "finance/TickerTape": true, "dashboard/Anomaly": true, "mail/IncomingCall": true, "mail/ScreenShare": true, "home/Camera": true, "home/Fan": true, "home/Speaker": true, "marketing/LogoCloud": true}

// Demos whose text follows the clock.
var updating = map[string]bool{"LiveClock": true, "CountdownTo": true, "WordRotate": true, "DigitalClock": true, "FlashSale": true, "MarketStatus": true, "Realtime": true, "ServerLoad": true, "NextEvent": true, "NowLine": true, "CallScreen": true, "Lockout": true, "Cron": true, "RateLimit": true, "Ping": true, "TurnTimer": true, "LaunchCountdown": true}

// entryFaults opens e's page and says what is wrong.
func entryFaults(t testing.TB, e Entry, dark, loops, updates bool) []string {
	t.Helper()
	var faults []string
	fault := func(format string, args ...any) { faults = append(faults, fmt.Sprintf(format, args...)) }
	if _, _, ok := find("/c/" + e.Category); !ok {
		fault("unknown category %q", e.Category)
	}
	if !strings.Contains(e.Code(), "func "+funcName(e.Demo)+"(") {
		fault("code panel lacks its demo")
	}
	a, tt := open(t, e.Path())
	tt.SetDark(dark)
	tt.Advance(3 * time.Second)
	moving := func() bool { return tt.Animating() || tt.FrameRequested() }
	texts := func() string { return strings.Join(tt.Texts(), "\n") }
	switch {
	case updates:
		before := texts()
		if tt.Advance(1500 * time.Millisecond); texts() == before {
			fault("time text did not update")
		}
	case loops:
		if !moving() {
			fault("loop stopped")
		}
	case moving():
		if tt.Advance(time.Second); moving() {
			fault("never settled")
		}
	}
	if got := a.Snapshot(); got.Shown != e.Path() || got.Demo.W == 0 || !tt.HasText(e.Name) {
		fault("page %+v", got)
	}
	return faults
}

// One category: -tags demos_button -run 'TestEveryEntry/^button$'.
func TestEveryEntry(t *testing.T) { everyEntry(t) }

// everyEntry fails when -run asks for entries this build lacks.
func everyEntry(t *testing.T) {
	asked, opened := flag.Lookup("test.run").Value.String(), 0
	for _, e := range Entries() {
		t.Run(e.Category+"/"+e.Name, func(t *testing.T) {
			opened++
			listed := func(m map[string]bool) bool { return m[e.Name] || m[e.Category+"/"+e.Name] }
			for _, dark := range []bool{false, true} {
				for _, f := range entryFaults(t, e, dark, listed(continuous), listed(updating)) {
					t.Errorf("dark=%v: %s", dark, f)
				}
			}
		})
	}
	for _, k := range Categories {
		if len(inCategory(k.Key)) > 0 {
			continue
		}
		t.Run(k.Key, func(t *testing.T) {
			if strings.Contains(asked, "/") {
				t.Fatalf("no entries: build with -tags demos_%s", k.Key)
			}
			t.Skipf("no entries without -tags demos_%s", k.Key)
		})
	}
	if asked != "" && opened == 0 {
		t.Errorf("-run %s opened no entry", asked)
	}
}

// The child process knows only PingBox, or no entry.
func TestEveryEntryNeedsEntries(t *testing.T) {
	const env = "CRYCHIC_ENTRIES"
	if known := os.Getenv(env); known != "" {
		withEntry(t)
		if known == "none" {
			entries = nil
		}
		everyEntry(t)
		return
	}
	for _, tc := range []struct{ known, pick, want string }{
		{"one", "", ""},
		{"none", "", "opened no entry"},
		{"one", "/^layout$", ""},
		{"one", "/^button$", "no entries: build with -tags demos_button"},
		{"one", "/^(layout|button)$", "no entries: build with -tags demos_button"},
		{"one", "/^layuot$", "opened no entry"},
		{"one", "/^layout$/^PingBx$", "opened no entry"},
	} {
		cmd := exec.Command(os.Args[0], "-test.v", "-test.run=^TestEveryEntryNeedsEntries$"+tc.pick)
		cmd.Env = append(os.Environ(), env+"="+tc.known)
		out, err := cmd.CombinedOutput()
		var exit *exec.ExitError
		if err != nil && !errors.As(err, &exit) {
			t.Fatal(err)
		}
		said := "--- PASS: TestEveryEntryNeedsEntries/layout/PingBox"
		if tc.want != "" {
			said = tc.want
		}
		if (err != nil) != (tc.want != "") || !strings.Contains(string(out), said) {
			t.Errorf("%s known, -run %q: %v, want %q in:\n%s", tc.known, tc.pick, err, said, out)
		}
	}
}

func spinDemo(func(string)) {
	turn := ui.Keyframes([]ui.Keyframe{{}, {At: time.Second, Value: 360, Ease: ui.Linear}}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
	ui.Box().Style(s.Size(20, 20), ui.LivePose(ui.AnimatedPose{Rotate: turn}))
}

func clockDemo(func(string)) {
	c := ui.Current()
	now, stop := ui.NewSignal(c.Now().Unix()), func() {}
	var tick func()
	tick = func() {
		now.Set(c.Now().Unix())
		stop = c.After(time.Second, tick)
	}
	stop = c.After(time.Second, tick)
	ui.OnCleanup(func() { stop() })
	ui.Textf("%d", now)
}

func TestEntryFaults(t *testing.T) {
	still, ran := pingEntry, 0
	spin, clock, lost, blank := still, still, still, still
	spin.Demo, clock.Demo, lost.Category = spinDemo, clockDemo, "nowhere"
	blank.Name = "Unregistered"
	for _, tc := range []struct {
		name           string
		e              Entry
		loops, updates bool
		want           []string
	}{
		{"still", still, false, false, nil},
		{"still listed as loop", still, true, false, []string{"loop stopped"}},
		{"still listed as clock", still, false, true, []string{"time text did not update"}},
		{"loop", spin, true, false, nil},
		{"loop not listed", spin, false, false, []string{"never settled"}},
		{"clock", clock, false, true, nil},
		{"unknown category", lost, false, false, []string{"unknown category \"nowhere\"", "page {"}},
		{"page not found", blank, false, false, []string{"page {"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			withEntry(t)
			name := funcName(tc.e.Demo)
			if _, ok := codes[name]; !ok {
				t.Cleanup(func() { delete(codes, name) })
			}
			codes[name] = "func " + name + "() {}\n"
			entries[0].Demo = tc.e.Demo
			for _, dark := range []bool{false, true} {
				got := entryFaults(t, tc.e, dark, tc.loops, tc.updates)
				if !slices.EqualFunc(got, tc.want, strings.HasPrefix) {
					t.Errorf("dark=%v: faults %q, want %q", dark, got, tc.want)
				}
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestTablesNeedACase(t *testing.T) {
	for _, p := range []struct {
		run, want string
		fails     bool
	}{
		{"^TestEntryFaults$/^still$", "--- PASS: TestEntryFaults/still", false},
		{"^TestEntryFaults$/^no_such_case$", "ran no case", true},
	} {
		out, err := exec.Command(os.Args[0], "-test.v", "-test.run="+p.run).CombinedOutput()
		if (err != nil) != p.fails || !strings.Contains(string(out), p.want) {
			t.Errorf("-run %s: %v, want %q in:\n%s", p.run, err, p.want, out)
		}
	}
}
