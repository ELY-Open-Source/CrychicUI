package chat

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

// under is how far text shows below the second message.
func under(t *testing.T, tt *ui.Tester, text string) float32 {
	t.Helper()
	return uitest.Find(t, tt, text).Y - uitest.Find(t, tt, "Lunch at noon?").Y
}

func appended(count, theirs int) string {
	return fmt.Sprintf("level=DEBUG msg=\"crychic: MessageList appended\" count=%d theirs=%d\n", count, theirs)
}

func TestChangesBeforeOneFrameCountAsOne(t *testing.T) {
	great := Message{ID: "d", Sender: "Ana", Text: "Great", At: now.Add(20 * time.Minute)}
	bye := Message{ID: "e", Sender: "me", Text: "Bye", Mine: true, At: now.Add(21 * time.Minute)}
	read := sample()
	read[0].Text = "Morning, all!"
	for _, tc := range []struct {
		name  string
		posts [][]Message
		slide int // The last messages that slide.
		log   string
	}{
		{"two appends", [][]Message{append(sample(), great), append(sample(), great, bye)}, 2, appended(2, 1)},
		{"append, then edit", [][]Message{append(sample(), great), append(slices.Clone(read), great)}, 1, appended(1, 1)},
		{"emptied, then back", [][]Message{nil, sample()}, 0, ""},
		{"removed, then back", [][]Message{sample()[:2], sample()}, 0, ""},
	} {
		out := logs(t)
		var c *ui.Context
		sig := ui.NewSignalFunc(sample(), nil)
		tt := uitest.Open(t, func() { c = ui.Current(); MessageList("Chat", sig, MessageListOptions{}) }, 500, 400)
		uitest.Rests(t, tt, "list")
		for _, list := range tc.posts {
			c.Post(func() { sig.Set(list) })
		}
		tt.Frame()
		last := tc.posts[len(tc.posts)-1]
		first := map[string]float32{}
		for _, m := range last {
			first[m.ID] = under(t, tt, m.Text)
		}
		uitest.Rests(t, tt, tc.name)
		for i, m := range last {
			want := float32(0)
			if i >= len(last)-tc.slide {
				want = 16
			}
			if got := first[m.ID] - under(t, tt, m.Text); math.Abs(float64(got-want)) > 0.1 {
				t.Errorf("%s: %q starts %v DIP below its place, want %v", tc.name, m.Text, got, want)
			}
		}
		edited := slices.Clone(last)
		edited[len(edited)-1].Text = "Edited"
		sig.Set(edited)
		tt.Frame()
		if !tt.HasExactText("Edited") || tt.Animating() {
			t.Errorf("%s, then an edit: animating %v, texts %q", tc.name, tt.Animating(), tt.Texts())
		}
		if out.String() != tc.log {
			t.Errorf("%s: logged %q, want %q", tc.name, out, tc.log)
		}
	}
}

func TestAppendsInsideFramesSlide(t *testing.T) {
	for _, first := range []bool{true, false} {
		out := logs(t)
		sig := ui.NewSignalFunc(sample(), nil)
		var loop *ui.FrameLoop
		sent, on := 0, false
		feed := func() {
			loop = ui.OnFrame(func(ui.Frame) bool {
				if on {
					sent++
					sig.Set(append(slices.Clone(sig.Peek()), Message{ID: fmt.Sprint(sent), Sender: "Ana",
						Text: fmt.Sprintf("Part %d", sent), At: now.Add(time.Duration(sent) * time.Hour)}))
				}
				return on && sent < 3
			})
		}
		tt := uitest.Open(t, func() {
			if first {
				feed()
			}
			MessageList("Chat", sig, MessageListOptions{Height: 390})
			if !first {
				feed()
			}
		}, 500, 400)
		uitest.Rests(t, tt, "list")
		on = true
		loop.Start()
		start := map[string]float32{}
		for i := range 3 {
			tt.Frame()
			text := fmt.Sprintf("Part %d", i+1)
			start[text] = under(t, tt, text)
		}
		uitest.Settles(t, tt, "parts")
		for text, y := range start {
			if got := y - under(t, tt, text); math.Abs(float64(got-16)) > 0.1 {
				t.Errorf("feed first %v: %q starts %v DIP below its place, want 16", first, text, got)
			}
		}
		if want := appended(1, 1) + appended(1, 1) + appended(1, 1); len(start) != 3 || out.String() != want {
			t.Errorf("feed first %v: %d parts, logged %q, want %q", first, len(start), out, want)
		}
	}
}
