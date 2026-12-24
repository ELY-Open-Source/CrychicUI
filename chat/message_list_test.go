package chat

import (
	"bytes"
	"fmt"
	"image/color"
	"log/slog"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func sample() []Message {
	return []Message{
		{ID: "a", Sender: "Ana", Text: "Morning!", At: now},
		{ID: "b", Sender: "Ana", Text: "Lunch at noon?", At: now.Add(time.Minute)},
		{ID: "c", Sender: "me", Text: "Sure", Mine: true, At: now.Add(2 * time.Minute)},
	}
}

// long is n messages, ten minutes apart.
func long(n int) []Message {
	var l []Message
	for i := range n {
		l = append(l, Message{ID: fmt.Sprint(i), Sender: "Ana", Text: fmt.Sprintf("Line %d", i), At: now.Add(time.Duration(i) * 10 * time.Minute)})
	}
	return l
}

func show(t *testing.T, list []Message, o MessageListOptions) (*ui.Tester, *ui.Signal[[]Message]) {
	t.Helper()
	sig := ui.NewSignalFunc(list, nil)
	tt := uitest.Open(t, uitest.Padded(func() { MessageList("Chat", sig, o) }), 500, 400)
	uitest.Rests(t, tt, "list")
	return tt, sig
}

// add appends m from outside and shows the next frame.
func add(tt *ui.Tester, sig *ui.Signal[[]Message], m ...Message) {
	sig.Set(slices.Concat(sig.Peek(), m))
	tt.Frame()
}

// count is how many shown texts equal text.
func count(tt *ui.Tester, text string) int {
	n := 0
	for _, x := range tt.Texts() {
		if x == text {
			n++
		}
	}
	return n
}

func TestMessageList(t *testing.T) {
	tt, sig := show(t, sample(), MessageListOptions{})
	if n := count(tt, "Ana"); n != 1 {
		t.Errorf("sender shown %d times, want once per group", n)
	}
	a, b := uitest.Find(t, tt, "Morning!"), uitest.Find(t, tt, "Sure")
	if a.X >= b.X {
		t.Errorf("theirs at %v, mine at %v: mine should sit right", a.X, b.X)
	}
	before := uitest.Baseline()
	add(tt, sig, Message{ID: "d", Sender: "Ana", Text: "Great", At: now.Add(20 * time.Minute)})
	uitest.Settles(t, tt, "new row")
	if n := count(tt, "Ana"); n != 2 {
		t.Errorf("sender shown %d times after a new group, want 2", n)
	}
	add(tt, sig, Message{ID: "e", Sender: "me", Text: "Bye", Mine: true, At: now.Add(21 * time.Minute)})
	uitest.Settles(t, tt, "my new row")
	uitest.Cues(t, before)
	if tt.Timers() != 0 {
		t.Errorf("%d timers at rest", tt.Timers())
	}
}

func TestTimeMovesToTheLastOfItsGroup(t *testing.T) {
	tt, sig := show(t, sample()[:1], MessageListOptions{})
	if !tt.HasExactText("9:30 AM") {
		t.Fatalf("no time in %q", tt.Texts())
	}
	made := tt.Stats().Made
	add(tt, sig, sample()[1])
	uitest.Rests(t, tt, "list")
	if tt.HasExactText("9:30 AM") || !tt.HasExactText("9:31 AM") || count(tt, "Ana") != 1 {
		t.Errorf("texts %q, want one sender and the last time", tt.Texts())
	}
	// Row, column, sender, bubble, text and time.
	if n := tt.Stats().Made - made; n != 6 {
		t.Errorf("appending made %d nodes, want the 6 of one row", n)
	}
	sig.Set(sample()[:1])
	tt.Frame()
	uitest.Rests(t, tt, "shorter list")
	if tt.HasText("Lunch") || !tt.HasExactText("9:30 AM") {
		t.Errorf("texts %q after a removal", tt.Texts())
	}
}

func TestGroupsSplit(t *testing.T) {
	ana := Message{Sender: "Ana", Text: "a", At: now}
	for _, tc := range []struct {
		name string
		next Message
		want bool
	}{
		{"soon", Message{Sender: "Ana", At: now.Add(5*time.Minute - 1)}, true},
		{"five minutes", Message{Sender: "Ana", At: now.Add(5 * time.Minute)}, false},
		{"earlier", Message{Sender: "Ana", At: now.Add(-1)}, false},
		{"another sender", Message{Sender: "Kai", At: now}, false},
		{"another side", Message{Sender: "Ana", Mine: true, At: now}, false},
	} {
		if got := grouped(ana, tc.next); got != tc.want {
			t.Errorf("%s: grouped %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestOnlyNewMessagesArrive(t *testing.T) {
	sig := ui.NewSignalFunc(long(30), nil)
	tt := uitest.Open(t, func() { MessageList("Chat", sig, MessageListOptions{Height: 200}) }, 300, 200)
	if tt.Animating() {
		t.Error("the first messages arrive")
	}
	uitest.Rests(t, tt, "list")
	edited := slices.Clone(sig.Peek())
	edited[29].Text = "Line 29, edited"
	sig.Set(edited)
	tt.Frame()
	if !tt.HasExactText("Line 29, edited") || tt.Animating() {
		t.Errorf("edited: animating %v, texts %q", tt.Animating(), tt.Texts())
	}
	middle := ui.Point{X: 150, Y: 100}
	tt.Scroll(middle, 0, -600)
	tt.Frame()
	if tt.Animating() || tt.HasText("Line 29") {
		t.Errorf("scrolled: animating %v, texts %q", tt.Animating(), tt.Texts())
	}
	add(tt, sig, Message{ID: "new", Sender: "Kai", Text: "Anyone here?", At: now.Add(400 * time.Minute)})
	uitest.Rests(t, tt, "list scrolled away")
	if tt.HasText("Anyone here?") {
		t.Error("the list jumped to a new message while scrolled away")
	}
	tt.Scroll(middle, 0, 5000)
	tt.Frame()
	if tt.Animating() || !tt.HasText("Anyone here?") {
		t.Errorf("scrolled back: animating %v, texts %q", tt.Animating(), tt.Texts())
	}
}

func TestSticksToTheEnd(t *testing.T) {
	tt, sig := show(t, long(30), MessageListOptions{Height: 200})
	end := uitest.Find(t, tt, "Line 29")
	add(tt, sig, Message{ID: "x", Sender: "Ana", Text: "Newest", At: now.Add(600 * time.Minute)})
	if r := uitest.Find(t, tt, "Newest"); r.Y <= end.Y {
		t.Errorf("new row starts at %v, want below %v", r.Y, end.Y)
	}
	if r := uitest.Find(t, tt, "Line 29"); r != end {
		t.Errorf("the list jumps: its old last row starts at %v, want %v", r, end)
	}
	uitest.Settles(t, tt, "glide")
	if r := uitest.Find(t, tt, "Newest"); r.Y != end.Y {
		t.Errorf("new row rests at %v, want the end at %v", r.Y, end.Y)
	}
	middle := ui.Point{X: 200, Y: 100}
	tt.Scroll(middle, 0, -100)
	uitest.Rests(t, tt, "scroll")
	held := uitest.Find(t, tt, "Line 28")
	add(tt, sig, Message{ID: "y", Sender: "Ana", Text: "Even newer", At: now.Add(700 * time.Minute)})
	uitest.Rests(t, tt, "held list")
	if r := uitest.Find(t, tt, "Line 28"); r != held {
		t.Errorf("scrolled away, a row moved from %v to %v", held, r)
	}
	tt.Scroll(middle, 0, 1000)
	add(tt, sig, Message{ID: "z", Sender: "Ana", Text: "Last", At: now.Add(800 * time.Minute)})
	if r := uitest.Find(t, tt, "Even newer"); r.Y != end.Y {
		t.Errorf("back at the end, the list jumps: its old last row starts at %v, want %v", r.Y, end.Y)
	}
	uitest.Settles(t, tt, "second glide")
	if r := uitest.Find(t, tt, "Last"); r.Y != end.Y {
		t.Errorf("back at the end, a new row rests at %v, want %v", r.Y, end.Y)
	}
}

func TestOlderMessagesComeInAbove(t *testing.T) {
	tt, sig := show(t, sample(), MessageListOptions{})
	place := uitest.Find(t, tt, "Morning!")
	sig.Set(slices.Concat([]Message{{ID: "old", Sender: "Kai", Text: "Last week", At: now.Add(-100 * time.Hour)}}, sample()))
	tt.Frame()
	if r := uitest.Find(t, tt, "Morning!"); r != place {
		t.Errorf("an older message moved a row from %v to %v", place, r)
	}
	if r := uitest.Find(t, tt, "Last week"); r.Y >= place.Y {
		t.Errorf("older message at %v, want above %v", r.Y, place.Y)
	}
}

func TestMakesOnlyRowsInView(t *testing.T) {
	tt, _ := show(t, long(5000), MessageListOptions{})
	if n := tt.Stats().Made; n > 120 || !tt.HasExactText("Line 4999") || tt.HasExactText("Line 0") {
		t.Errorf("%d nodes for 5000 messages, texts %q", n, tt.Texts())
	}
}

func TestEveryListForm(t *testing.T) {
	sig := ui.NewSignalFunc(sample(), nil)
	var from *ui.AsyncSource[[]Message]
	tt := uitest.Open(t, func() {
		var later *ui.Async[[]Message]
		later, from = ui.NewAsyncSource[[]Message]()
		o := MessageListOptions{Height: 150}
		MessageList("slice", sample(), o)
		MessageList("signal", sig, o)
		MessageList("func", func() []Message { return sig.Get() }, o)
		MessageList("memo", ui.NewMemoFunc(sig.Get, nil), o)
		MessageList("async", later, o)
		MessageList("empty", []Message(nil), o)
	}, 400, 900)
	if n := count(tt, "Sure"); n != 4 {
		t.Errorf("%d lists show the sample, want 4", n)
	}
	from.Resolve(sample())
	tt.Frame()
	if n := count(tt, "Sure"); n != 5 || tt.Animating() {
		t.Errorf("landed: %d lists show the sample, animating %v", n, tt.Animating())
	}
	add(tt, sig, Message{ID: "d", Sender: "Ana", Text: "Great", At: now.Add(20 * time.Minute)})
	uitest.Settles(t, tt, "lists")
	if n := count(tt, "Great"); n != 3 {
		t.Errorf("%d lists follow, want 3", n)
	}
}

func TestPanics(t *testing.T) {
	good := MessageListOptions{}
	open := func(view func()) func() { return func() { ui.NewTester(view, 300, 300).Close() } }
	bad := "chat: MessageList messages need a sender, text and a time"
	sizes := "chat: MessageList sizes must be finite and not negative"
	noList := `chat: MessageList "Chat" requires non-nil list`
	for _, tc := range []struct {
		want string
		view func()
	}{
		{"chat: MessageList needs a label", func() { MessageList("", sample(), good) }},
		{noList, func() { MessageList("Chat", (*ui.Signal[[]Message])(nil), good) }},
		{noList, func() { MessageList("Chat", (*ui.Memo[[]Message])(nil), good) }},
		{noList, func() { MessageList("Chat", (*ui.Async[[]Message])(nil), good) }},
		{noList, func() { MessageList("Chat", (func() []Message)(nil), good) }},
		{sizes, func() { MessageList("Chat", sample(), MessageListOptions{Height: -1}) }},
		{sizes, func() { MessageList("Chat", sample(), MessageListOptions{Height: float32(math.NaN())}) }},
		{sizes, func() { MessageList("Chat", sample(), MessageListOptions{Height: float32(math.Inf(1))}) }},
		{bad, func() { MessageList("Chat", []Message{{Text: "a", At: now}}, good) }},
		{bad, func() { MessageList("Chat", []Message{{Sender: "a", At: now}}, good) }},
		{bad, func() { MessageList("Chat", []Message{{Sender: "a", Text: "a"}}, good) }},
	} {
		uitest.Panics(t, tc.want, open(tc.view))
	}
	tt, sig := show(t, sample(), good)
	uitest.Panics(t, bad, func() { add(tt, sig, Message{ID: "d", Sender: "Ana"}) })
	uitest.Panics(t, `chat: MessageList "Chat" duplicate key a (keys must be unique)`, func() { sig.Set(append(sample(), sample()[0])) })
	sig.Set(sample()[:2])
	tt.Frame()
	if tt.HasExactText("Sure") || !tt.HasExactText("Morning!") {
		t.Errorf("texts %q after a good list", tt.Texts())
	}
}

func TestKeysScrollTheList(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Button("Before")
		MessageList("Chat", long(30), MessageListOptions{Height: 200})
		ui.Button("After")
	}, 400, 400)
	focused := func() bool {
		l, ok := tt.AccessByRole(ui.RoleList, "Chat")
		return ok && l.Focused
	}
	frame := uitest.Find(t, tt, "Chat")
	edge := func() color.RGBA { return tt.Image().RGBAAt(int(frame.X)+2, int(frame.Y+frame.H/2)) }
	bare := edge()
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Before") || edge() != bare {
		t.Fatal("Tab skips the button before")
	}
	end := uitest.Find(t, tt, "Line 29")
	tt.Key(0, ui.KeyHome)
	uitest.Rests(t, tt, "list without the pointer")
	if r := uitest.Find(t, tt, "Line 29"); r != end {
		t.Errorf("Home without focus or pointer moved the list from %v to %v", end, r)
	}
	tt.MoveTo(end.Center())
	tt.Key(0, ui.KeyHome)
	uitest.Rests(t, tt, "list under the pointer")
	if !tt.HasExactText("Line 0") {
		t.Errorf("Home under the pointer shows %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnd)
	tt.MoveTo(ui.Point{X: 1, Y: 399})
	tt.Key(0, ui.KeyTab)
	if !focused() || edge() == bare {
		t.Fatalf("list focused %v, its edge %v and %v without the focus", focused(), edge(), bare)
	}
	tt.Key(0, ui.KeyHome)
	uitest.Rests(t, tt, "list at its start")
	next := uitest.Find(t, tt, "Line 1")
	tt.Key(0, ui.KeyPageDown)
	uitest.Rests(t, tt, "list a page down")
	// 198 DIP inside the frame; a page keeps 40.
	if r := uitest.Find(t, tt, "Line 1"); next.Y-r.Y != 158 {
		t.Errorf("Page Down scrolls %v DIP, want 158", next.Y-r.Y)
	}
	tt.Key(0, ui.KeyEnd)
	uitest.Rests(t, tt, "list at its end")
	if r := uitest.Find(t, tt, "Line 29"); r != end {
		t.Errorf("End brings the last row to %v, want %v", r, end)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") {
		t.Error("Tab stays in the list")
	}
}

func TestOnlyAppendedMessagesSlide(t *testing.T) {
	later := []Message{
		{ID: "d", Sender: "Ana", Text: "Great", At: now.Add(20 * time.Minute)},
		{ID: "e", Sender: "me", Text: "Bye", Mine: true, At: now.Add(21 * time.Minute)},
	}
	edited, sent := sample(), sample()
	edited[2].Text, sent[2].ID = "Sure!", "server"
	moved := []Message{sample()[2], sample()[0], sample()[1]}
	for _, tc := range []struct {
		name          string
		from, to      []Message
		slide, theirs int // The last messages of to that slide.
	}{
		{"append", sample(), slices.Concat(sample(), later), 2, 1},
		{"empty, then loaded", nil, sample(), 3, 2},
		{"edit", sample(), edited, 0, 0},
		{"changed last ID", sample(), sent, 0, 0},
		{"changed last ID, then append", sample(), slices.Concat(sent, later), 2, 1},
		{"another conversation", sample(), long(3), 0, 0},
		{"longer conversation", sample(), long(4), 1, 1},
		{"much longer conversation", sample(), slices.Concat(long(3), later), 2, 1},
		{"shorter conversation", sample(), long(2), 0, 0},
		{"older above", sample(), slices.Concat(long(4), sample()), 0, 0},
		{"older above, then append", sample(), slices.Concat(long(1), sample(), later), 2, 1},
		{"removal", sample(), sample()[:2], 0, 0},
		{"first gone, one more", sample(), slices.Concat(sample()[1:], later[:1]), 1, 1},
		{"two gone, two more", sample(), slices.Concat(sample()[2:], later), 2, 1},
		{"first gone, changed last ID, one more", sample(), slices.Concat(sent[1:], later[:1]), 1, 1},
		{"last gone, one more", sample(), slices.Concat(sample()[:2], later[:1]), 0, 0},
		{"one between", sample(), slices.Concat(sample()[:2], later[:1], sample()[2:]), 0, 0},
		{"last moved to the top", sample(), moved, 0, 0},
		{"emptied", sample(), nil, 0, 0},
	} {
		out := logs(t)
		tt, sig := show(t, tc.from, MessageListOptions{})
		sig.Set(tc.to)
		tt.Frame()
		first := map[string]float32{}
		for _, m := range tc.to {
			first[m.ID] = uitest.Find(t, tt, m.Text).Y
		}
		uitest.Rests(t, tt, tc.name)
		off := func(m Message) float32 { return first[m.ID] - uitest.Find(t, tt, m.Text).Y }
		// The whole list glides as far as a kept message.
		var glide float32
		for _, m := range tc.to {
			if slices.ContainsFunc(tc.from, func(old Message) bool { return old.ID == m.ID }) {
				glide = off(m)
			}
		}
		for i, m := range tc.to {
			want := float32(0)
			if i >= len(tc.to)-tc.slide {
				want = 16
			}
			if got := off(m) - glide; math.Abs(float64(got-want)) > 0.1 {
				t.Errorf("%s: %q starts %v DIP below its place, want %v", tc.name, m.Text, got, want)
			}
		}
		want := ""
		if tc.slide > 0 {
			want = appended(tc.slide, tc.theirs)
		}
		if out.String() != want {
			t.Errorf("%s: logged %q, want %q", tc.name, out, want)
		}
	}
}

// logs collects the log without its times.
func logs(t *testing.T) *bytes.Buffer {
	var out bytes.Buffer
	old := slog.Default()
	t.Cleanup(func() { slog.SetDefault(old) })
	slog.SetDefault(slog.New(slog.NewTextHandler(&out, &slog.HandlerOptions{Level: slog.LevelDebug, ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
		if a.Key == slog.TimeKey {
			return slog.Attr{}
		}
		return a
	}})))
	return &out
}

func TestFollowsTheme(t *testing.T) {
	var c *ui.Context
	tt := uitest.Open(t, func() {
		c = ui.Current()
		ui.Column().Style(s.Width(500)).Children(func() { MessageList("Chat", sample(), MessageListOptions{}) })
	}, 500, 800)
	ink := func() color.RGBA {
		r := uitest.Find(t, tt, "Sure")
		return tt.Image().RGBAAt(int(r.X-4), int(r.Y+r.H/2))
	}
	for _, dark := range []bool{false, true} {
		tt.SetDark(dark)
		want := ui.LightTheme().Accent
		if dark {
			want = ui.DarkTheme().Accent
		}
		if got := ink(); got != (color.RGBA{want.R, want.G, want.B, 255}) {
			t.Errorf("dark %v: my bubble is %v, want %v", dark, got, want)
		}
	}
	before, left := uitest.Find(t, tt, "Chat"), uitest.Find(t, tt, "Morning!")
	wide := *ui.LightTheme()
	wide.Spacing *= 2
	c.SetTheme(&wide)
	tt.Frame()
	uitest.Rests(t, tt, "new spacing")
	after, moved := uitest.Find(t, tt, "Chat"), uitest.Find(t, tt, "Morning!")
	if before.H != 360 || after.H != 720 {
		t.Errorf("height %v, then %v at twice the spacing, want 360 and 720", before.H, after.H)
	}
	if d := moved.X - left.X; d != 24 {
		t.Errorf("text moved %v DIP at twice the spacing, want 24", d)
	}
	gap := after.Y + after.H - uitest.Find(t, tt, "9:32 AM").Y - uitest.Find(t, tt, "9:32 AM").H
	if math.Abs(float64(gap)-21) > 0.1 {
		t.Errorf("%v DIP under the last row, want 16, 4 and the border", gap)
	}
}

func TestTimesFollowTheLanguage(t *testing.T) {
	tt, _ := show(t, sample(), MessageListOptions{})
	t.Cleanup(func() { tt.SetLocale("") })
	tt.SetLocale("de")
	if !tt.HasExactText("09:32") || tt.HasExactText("9:32 AM") {
		t.Errorf("texts %q in German", tt.Texts())
	}
}

func TestFixedHeightKeepsItsSize(t *testing.T) {
	tt, _ := show(t, sample(), MessageListOptions{Height: 240})
	if r := uitest.Find(t, tt, "Chat"); r.H != 240 || r.W != 480 {
		t.Errorf("list is %v by %v, want 480 by 240", r.W, r.H)
	}
}

func TestReduceMotionOnlyFades(t *testing.T) {
	sig := ui.NewSignalFunc(sample(), nil)
	tt := uitest.Open(t, func() { MessageList("Chat", sig, MessageListOptions{}) }, 400, 400)
	tt.SetReduceMotion(true)
	add(tt, sig, Message{ID: "d", Sender: "Ana", Text: "Great", At: now.Add(20 * time.Minute)})
	first := uitest.Find(t, tt, "Great")
	uitest.Settles(t, tt, "fade")
	if r := uitest.Find(t, tt, "Great"); r != first {
		t.Errorf("the new row moved from %v to %v", first, r)
	}
}
