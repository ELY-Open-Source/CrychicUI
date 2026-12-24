package gallery

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

// openMotion shows a demo alone and collects its log.
func openMotion(t *testing.T, demo func(func(string))) (*ui.Tester, *[]string) {
	t.Helper()
	var logs []string
	tt := uitest.Open(t, uitest.Padded(func() { demo(func(l string) { logs = append(logs, l) }) }), 600, 400)
	tt.Advance(1500 * time.Millisecond)
	return tt, &logs
}

// pull drags from name's middle in eight steps.
func pull(t *testing.T, tt *ui.Tester, name string, dx, dy float32) {
	t.Helper()
	from := uitest.Find(t, tt, name).Center()
	tt.Press(from, 0)
	for i := 1; i <= 8; i++ {
		tt.Advance(16 * time.Millisecond)
		tt.MoveTo(ui.Point{X: from.X + dx*float32(i)/8, Y: from.Y + dy*float32(i)/8})
	}
	tt.Release(ui.Point{X: from.X + dx, Y: from.Y + dy})
}

func TestMotionClickDemos(t *testing.T) {
	ran := 0
	for _, tc := range []struct {
		name   string
		demo   func(func(string))
		clicks []string
		want   string
		shows  string
	}{
		{"FadeIn", demoFadeIn, []string{"Fade again", "Fade again"}, "run 1|run 2", "Hello again"},
		{"SlideIn", demoSlideIn, []string{"Next edge", "Next edge", "Next edge", "Next edge"}, "from top|from start|from end|from bottom", "From the bottom"},
		{"ScaleIn", demoScaleIn, []string{"Replay", "Replay"}, "replay 1|replay 2", "Scaled in"},
		{"Stagger", demoStagger, []string{"Add row"}, "rows 5", "Row 5"},
		{"Typewriter", demoTypewriter, []string{"Next line"}, "line 2", "Every part moves."},
		{"Scramble", demoScramble, []string{"Next word"}, "word MOTION", "MOTION"},
		{"NumberTicker", demoNumberTicker, []string{"Add 250", "Reset", "Add 250"}, "value 1530|value 0|value 250", "250"},
		{"RollingDigits", demoRollingDigits, []string{"−1", "+1", "+1"}, "value 127|value 128|value 129", ""},
		{"FlipCard", demoFlipCard, []string{"Flip card", "Flip card"}, "flipped: true|flipped: false", ""},
		{"Shake", demoShake, []string{"Wrong code"}, "run 1", "PIN"},
		{"Morph", demoMorph, []string{"Expand"}, "open: true", "Now a card."},
		{"SharedMove", demoSharedMove, []string{"Drafts"}, "open: 1", "7 messages."},
		{"SharedMove back", demoSharedMove, []string{"Sent", "Back"}, "open: 2|open: -1", "Inbox"},
		{"Shuffle", demoShuffle, []string{"Shuffle"}, "shuffled", "Ada"},
		{"ArriveList", demoArriveList, []string{"New message"}, "messages 3", "Message 3"},
		{"Presence", demoMotionPresence, []string{"Toggle", "Toggle"}, "shown: false|shown: true", "Here now"},
		{"Expand", demoExpand, []string{"More"}, "more: true", "Height follows what the box holds, on a spring, with nothing to measure."},
		{"CrossFade", demoCrossFade, []string{"Swap"}, "second: true", "Night"},
		{"Sequence", demoSequence, []string{"Replay", "Continue"}, "run 1|continue", "Welcome"},
		{"ArcCounter", demoArcCounter, []string{"New score"}, "score 8", "8"},
		{"IconSwap", demoIconSwap, []string{"Swap", "Swap"}, "day: false|day: true", ""},
		{"DrawCheck", demoDrawCheck, []string{"Save"}, "run 1", ""},
		{"Magnify", demoMagnify, []string{"Camera", "Home"}, "picked Camera|picked Home", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			tt, logs := openMotion(t, tc.demo)
			for _, name := range tc.clicks {
				uitest.Click(t, tt, name)
				tt.Advance(2 * time.Second)
			}
			if got := strings.Join(*logs, "|"); got != tc.want {
				t.Errorf("logs %q, want %q", got, tc.want)
			}
			if tc.shows != "" && !tt.HasText(tc.shows) {
				t.Errorf("shows %q, want %q", tt.Texts(), tc.shows)
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestMotionReplayPlaysAgain(t *testing.T) {
	tt, _ := openMotion(t, demoScaleIn)
	if tt.Animating() {
		t.Fatal("still arriving after 1.5 s")
	}
	uitest.Click(t, tt, "Replay")
	tt.Advance(20 * time.Millisecond)
	at := uitest.Find(t, tt, "Scaled in")
	tt.Advance(2 * time.Second)
	if rest := uitest.Find(t, tt, "Scaled in"); at.W >= rest.W {
		t.Errorf("%v wide after Replay, %v at rest", at.W, rest.W)
	}
}

func TestMotionHoverDemos(t *testing.T) {
	ran := 0
	for _, tc := range []struct {
		name string
		demo func(func(string))
		x, y float32
		want string
		// stops: the pointer stills what moves.
		stops bool
	}{
		{"Marquee", demoMarquee, 100, 20, "paused|resumed", true},
		{"VerticalMarquee", demoVerticalMarquee, 100, 60, "paused|resumed", true},
		{"TiltCard", demoTiltCard, 60, 40, "tilting|springs flat", false},
		{"HoverZoom", demoHoverZoom, 100, 60, "zoom in|zoom out", false},
		{"Parallax", demoParallax, 100, 60, "pointer in|pointer out", false},
		{"Magnet", demoMagnet, 60, 50, "near|away", false},
		{"Follower", demoFollower, 100, 60, "following|resting", false},
		{"UnderlineGrow", demoUnderlineGrow, 40, 20, "underline|plain", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			tt, logs := openMotion(t, tc.demo)
			tt.MoveTo(ui.Point{X: tc.x, Y: tc.y})
			before := slices.Clone(tt.Image().Pix)
			tt.MoveTo(ui.Point{X: tc.x + 5, Y: tc.y})
			tt.Advance(time.Second)
			if still := slices.Equal(tt.Image().Pix, before); still != tc.stops {
				t.Errorf("still under the pointer: %v, want %v: the component lost its handler", still, tc.stops)
			}
			tt.MoveTo(ui.Point{X: 300, Y: 390})
			if got := strings.Join(*logs, "|"); got != tc.want {
				t.Errorf("logs %q, want %q", got, tc.want)
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestMotionScrollDemos(t *testing.T) {
	ran := 0
	for _, tc := range []struct {
		name, first, last string
		demo              func(func(string))
	}{
		{"ScrollProgress", "Paragraph 1", "Paragraph 12", demoScrollProgress},
		{"ScrollFade", "Line 1", "Line 12", demoScrollFade},
		{"ScrollReveal", "Row 1", "Row 12", demoScrollReveal},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			tt, logs := openMotion(t, tc.demo)
			over := ui.Point{X: 100, Y: 100}
			for _, dy := range []float32{40, 5000, -40, -5000} {
				tt.Scroll(over, 0, dy)
				tt.Advance(time.Second)
			}
			if want := []string{"at the end", "at the top"}; !slices.Equal(*logs, want) {
				t.Errorf("logs %q, want %q", *logs, want)
			}
			*logs = nil
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnd)
			tt.Advance(time.Second)
			if want := []string{"at the end"}; !slices.Equal(*logs, want) {
				t.Errorf("End key: logs %q, want %q", *logs, want)
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestMotionCardStackDemo(t *testing.T) {
	tt, logs := openMotion(t, demoCardStack)
	for _, card := range []string{"Card 1 of 4", "Card 2 of 4"} {
		pull(t, tt, card, 220, 0)
		tt.Advance(2 * time.Second)
	}
	uitest.Click(t, tt, "Restack")
	tt.Advance(time.Second)
	if want := []string{"top 1", "top 2", "restacked"}; !slices.Equal(*logs, want) || !tt.HasText("Card 1 of 4") {
		t.Errorf("logs %q, want %q; shows %q", *logs, want, tt.Texts())
	}
}

func TestMotionSwipeActionsDemo(t *testing.T) {
	tt, logs := openMotion(t, demoSwipeActions)
	pull(t, tt, "Swipe this row left", -170, 0)
	tt.Advance(2 * time.Second)
	uitest.Click(t, tt, "Delete")
	if want := []string{"action 1"}; !slices.Equal(*logs, want) {
		t.Errorf("logs %q, want %q", *logs, want)
	}
}

func TestMotionThrowableDemo(t *testing.T) {
	tt, logs := openMotion(t, demoThrowable)
	// Let go while moving, the tile flies one slot further.
	pull(t, tt, "Go", 72, 0)
	tt.Advance(2 * time.Second)
	if want := []string{"slot 2"}; !slices.Equal(*logs, want) {
		t.Errorf("logs %q, want %q", *logs, want)
	}
}

func TestMotionPullRefreshDemo(t *testing.T) {
	tt, logs := openMotion(t, demoPullRefresh)
	pull(t, tt, "Morning run", 0, 190)
	tt.Advance(time.Second)
	if want := []string{"refreshing"}; !slices.Equal(*logs, want) || !tt.HasText("Refreshing…") {
		t.Fatalf("logs %q, want %q; shows %q", *logs, want, tt.Texts())
	}
	tt.Advance(time.Second)
	if want := []string{"refreshing", "refreshed"}; !slices.Equal(*logs, want) || tt.HasText("Refreshing…") {
		t.Errorf("logs %q, want %q; shows %q", *logs, want, tt.Texts())
	}
	pull(t, tt, "Morning run", 0, 190)
	if len(*logs) != 3 {
		t.Errorf("a second pull: logs %q", *logs)
	}
}

func TestMotionWordRotateDemo(t *testing.T) {
	tt, logs := openMotion(t, demoWordRotate)
	tt.Advance(time.Second)
	if want := []string{"rotated"}; !slices.Equal(*logs, want) || !tt.HasText("calm") {
		t.Errorf("logs %q, want %q; shows %q", *logs, want, tt.Texts())
	}
}
