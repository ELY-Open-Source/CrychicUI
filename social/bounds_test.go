package social

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// narrow puts a view in a 320-DIP column.
func narrow(view func()) func() {
	return padded(func() { ui.Column().Style(s.Width(320)).Children(func() { view() }) })
}

func inside(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(name)
	if !ok || r.W == 0 {
		t.Fatalf("%q missing: %q", name, tt.Texts())
	}
	if r.X < 10 || r.X+r.W > 330.5 {
		t.Errorf("%q spans %.1f..%.1f, outside 10..330", name, r.X, r.X+r.W)
	}
	return r
}

func TestLikeCountNoOverflow(t *testing.T) {
	state := ui.NewSignal(PostState{})
	post := PostData{ID: "p1", Text: "Kiln day", Author: team()[0], Likes: math.MaxInt}
	tt := open(t, padded(func() { Post(post, state, PostOptions{}) }), 600, 500)
	settles(t, tt)
	click(t, tt, "Like")
	settles(t, tt)
	if !exact(tt, "9,223,372,036,854,775,808") {
		t.Errorf("liked MaxInt: %q", tt.Texts())
	}
}

func TestCommentIDsUniqueInTree(t *testing.T) {
	u := team()
	comments := []Comment{{ID: "c1", Text: "First", Author: u[0], Replies: []Comment{{ID: "c1", Text: "Echo", Author: u[1]}}}}
	panics(t, "CommentThread", func() { CommentThread(comments, ui.NewSignal(""), func() {}, CommentThreadOptions{}) })
}

func TestMentionAtCaret(t *testing.T) {
	text, selected := ui.NewSignal(" coffee later"), ui.NewSignal("")
	tt := open(t, padded(func() { Mentions(text, team(), selected, MentionsOptions{}) }), 500, 400)
	settles(t, tt)
	click(t, tt, "Write with @mentions")
	tt.Key(0, ui.KeyHome)
	tt.Type("@pr")
	settles(t, tt)
	click(t, tt, "@priyanair")
	settles(t, tt)
	if text.Peek() != "@priyanair coffee later" || selected.Peek() != "priya" {
		t.Errorf("text %q selected %q", text.Peek(), selected.Peek())
	}
}

func TestHugeCountsStayInside(t *testing.T) {
	state := ui.NewSignal(PostState{})
	post := PostData{ID: "p1", Text: "Kiln day", Author: team()[0], Likes: math.MaxInt - 2, Comments: math.MaxInt - 1, Shares: math.MaxInt}
	tt := open(t, narrow(func() { Post(post, state, PostOptions{}) }), 600, 700)
	settles(t, tt)
	for _, n := range []string{"9,223,372,036,854,775,805", "9,223,372,036,854,775,806", "9,223,372,036,854,775,807"} {
		inside(t, tt, n)
	}

	tt = open(t, narrow(func() {
		ProfileStats(always(math.MaxInt-2), always(math.MaxInt-1), always(math.MaxInt), ProfileStatsOptions{})
	}), 600, 400)
	settles(t, tt)
	var prev ui.Rect
	for i, n := range []string{"9,223,372,036,854,775,805", "9,223,372,036,854,775,806", "9,223,372,036,854,775,807"} {
		r := inside(t, tt, n)
		if i > 0 && r.X < prev.X+prev.W {
			t.Errorf("%q starts at %.1f, inside the previous count ending %.1f", n, r.X, prev.X+prev.W)
		}
		prev = r
	}
}

func TestLongHashtagStaysInside(t *testing.T) {
	opened := ui.NewSignal(false)
	tt := open(t, narrow(func() {
		Hashtag("#handmadeceramicsandcontemporarydesign", always(12480), opened, HashtagOptions{})
	}), 600, 200)
	settles(t, tt)
	inside(t, tt, "#handmadeceramicsandcontemporarydesign")
}

func TestPanicsNameComponent(t *testing.T) {
	bad := User{Name: "Maya Chen"}
	panics(t, "ProfileHeader", func() { ProfileHeader(bad, ui.NewSignal(false), ProfileHeaderOptions{}) })
	panics(t, "Feed", func() {
		Feed([]PostData{{ID: "p1", Author: team()[0]}}, ui.NewSignal(false), FeedOptions{})
	})
}
