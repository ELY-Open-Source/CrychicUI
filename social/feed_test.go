package social

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func team() []User {
	return []User{
		{ID: "maya", Name: "Maya Chen", Handle: "@mayachen"},
		{ID: "daniel", Name: "Daniel Okafor", Handle: "@dokafor"},
		{ID: "priya", Name: "Priya Nair", Handle: "@priyanair"},
	}
}

func exact(tt *ui.Tester, s string) bool { return slices.Contains(tt.Texts(), s) }

func panics(t *testing.T, want string, view func()) {
	t.Helper()
	defer func() {
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), want) {
			t.Errorf("panic %v, want %q", r, want)
		}
	}()
	ui.NewTester(view, 600, 600).Close()
}

// swapUnderPress presses name, reorders, then releases there.
func swapUnderPress(t *testing.T, tt *ui.Tester, name string, reorder func()) {
	t.Helper()
	r, ok := tt.Find(name)
	if !ok {
		t.Fatalf("%q missing: %q", name, tt.Texts())
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	reorder()
	tt.Frame()
	tt.Release(ui.Point{X: x, Y: y})
	tt.Frame()
}

func TestFollowListsKeepIdentity(t *testing.T) {
	for _, tc := range []struct {
		name, press string
		view        func(users *ui.Signal[[]User], m *ui.Signal[map[string]bool])
	}{
		{"WhoToFollow", "Follow Daniel Okafor", func(users *ui.Signal[[]User], m *ui.Signal[map[string]bool]) {
			WhoToFollow(users, m, WhoToFollowOptions{})
		}},
		{"Followers", "Follow back Daniel Okafor", func(users *ui.Signal[[]User], m *ui.Signal[map[string]bool]) {
			Followers(users, m, FollowersOptions{})
		}},
	} {
		users, following := held(team()), flags()
		tt := open(t, padded(func() { tc.view(users, following) }), 500, 400)
		settles(t, tt)
		swapUnderPress(t, tt, tc.press, func() { swap(users) })
		if following.Peek()["maya"] {
			t.Errorf("%s: the row that slid under the pointer was followed: %v", tc.name, following.Peek())
		}
	}
}

func TestFollowKeepsFocus(t *testing.T) {
	users, following := held(team()), flags()
	tt := open(t, padded(func() { WhoToFollow(users, following, WhoToFollowOptions{}) }), 500, 400)
	settles(t, tt)
	click(t, tt, "Follow Priya Nair")
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if following.Peek()["priya"] {
		t.Errorf("Space after the first click did not unfollow: %v", following.Peek())
	}
}

func TestStoryRingKeepsIdentity(t *testing.T) {
	u := team()
	stories := held([]Story{{ID: "s1", User: u[0]}, {ID: "s2", User: u[1]}, {ID: "s3", User: u[2]}})
	opened := ui.NewSignal("")
	tt := open(t, padded(func() { StoryRing(stories, opened) }), 500, 250)
	settles(t, tt)
	swapUnderPress(t, tt, "Daniel Okafor", func() { swap(stories) })
	if opened.Peek() == "s1" {
		t.Errorf("opened %q, the story that slid in", opened.Peek())
	}
}

func TestRepeatsPanic(t *testing.T) {
	u := team()
	post := PostData{ID: "p1", Text: "Kiln day", Author: u[0]}
	cases := map[string]func(){
		"Feed": func() { Feed([]PostData{post, post}, ui.NewSignal(false), FeedOptions{}) },
		"WhoToFollow": func() {
			WhoToFollow([]User{u[0], u[0]}, flags(), WhoToFollowOptions{})
		},
		"StoryRing": func() { StoryRing([]Story{{ID: "s", User: u[0]}, {ID: "s", User: u[1]}}, ui.NewSignal("")) },
		"PollPost": func() {
			choices := held([]PollChoice{{ID: "a", Text: "Oat"}, {ID: "b", Text: "Oat"}})
			voted := ui.NewSignal("")
			PollPost("Glaze?", choices, time.Now().Add(time.Hour), voted, PollPostOptions{})
		},
		"Trending": func() { Trending([]Topic{{ID: "a", Tag: "#a"}, {ID: "b", Tag: "#a"}}, TrendingOptions{}) },
		"ProfileBadges": func() {
			ProfileBadges([]Badge{{ID: "b", Name: "A", Icon: "award"}, {ID: "b", Name: "B", Icon: "star"}})
		},
		"ReactionBar": func() {
			r := held([]Reaction{{ID: "love", Name: "Love", Icon: "heart"}, {ID: "love", Name: "Like", Icon: "heart"}})
			ReactionBar(r)
		},
		"Mentions": func() { Mentions(ui.NewSignal(""), []User{u[0], u[0]}, ui.NewSignal(""), MentionsOptions{}) },
	}
	for name, view := range cases {
		panics(t, name, view)
	}
}

func TestPostCountsIncludeViewersLike(t *testing.T) {
	state := ui.NewSignal(PostState{})
	post := PostData{ID: "p1", Text: "Kiln day", Author: team()[0], Likes: 1214}
	tt := open(t, padded(func() { Post(post, state, PostOptions{}) }), 500, 400)
	settles(t, tt)
	if !exact(tt, "1,214") {
		t.Fatalf("texts %q", tt.Texts())
	}
	click(t, tt, "Like")
	settles(t, tt)
	if !exact(tt, "1,215") {
		t.Errorf("liked count: %q", tt.Texts())
	}
}

func TestComposerMedia(t *testing.T) {
	draft, added := ui.NewSignal("Kiln day"), ui.NewSignal(false)
	photo := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 4, 4)))
	tt := open(t, padded(func() { PostComposer(draft, always[ui.ImageSource](photo), added, func() {}, PostComposerOptions{}) }), 500, 500)
	settles(t, tt)
	if _, ok := tt.Find("Remove media"); ok {
		t.Fatal("preview shown before media was added")
	}
	click(t, tt, "Add media")
	settles(t, tt)
	before := uitest.Baseline()
	click(t, tt, "Remove media")
	settles(t, tt)
	if added.Peek() {
		t.Error("remove left media added")
	}
	if _, ok := tt.Find("Remove media"); ok {
		t.Error("preview stayed after remove")
	}
	uitest.Cues(t, before, sound.Pop)

	tt = open(t, padded(func() { PostComposer(draft, nil, added, func() {}, PostComposerOptions{}) }), 500, 500)
	settles(t, tt)
	uitest.Click(t, tt, "Add media")
	tt.Frame()
	if added.Peek() {
		t.Error("added media with no image")
	}
}

func TestPollResultsAfterVote(t *testing.T) {
	choices := held([]PollChoice{{ID: "oat", Text: "Speckled oat"}, {ID: "sea", Text: "Deep sea blue"}})
	voted := ui.NewSignal("")
	var ends time.Time
	tt := open(t, padded(func() {
		if ends.IsZero() {
			ends = ui.Current().Now().Add(90 * time.Minute)
		}
		PollPost("Glaze?", choices, ends, voted, PollPostOptions{})
	}), 500, 400)
	settles(t, tt)
	if exact(tt, "0%") || !exact(tt, "0 votes") || !exact(tt, "1h left") {
		t.Fatalf("before voting: %q", tt.Texts())
	}
	click(t, tt, "Speckled oat")
	settles(t, tt)
	if !exact(tt, "100%") || !exact(tt, "0%") || !exact(tt, "1 vote") {
		t.Errorf("after voting: %q", tt.Texts())
	}
	tt.Advance(2 * time.Hour)
	if !exact(tt, "Final results") {
		t.Errorf("after the end: %q", tt.Texts())
	}
}

func TestShortRemaining(t *testing.T) {
	for d, want := range map[time.Duration]string{
		50 * time.Hour: "2d", 90 * time.Minute: "1h", 59*time.Minute + 59*time.Second: "59m", 1500 * time.Millisecond: "2s",
	} {
		if got := shortRemaining(d); got != want {
			t.Errorf("%v: %q, want %q", d, got, want)
		}
	}
}

func TestMentionsEmptyAndMark(t *testing.T) {
	text, selected := ui.NewSignal("Thanks @zz"), ui.NewSignal("")
	tt := open(t, padded(func() { Mentions(text, team(), selected, MentionsOptions{}) }), 500, 400)
	settles(t, tt)
	if !exact(tt, "No one matches") {
		t.Errorf("no empty state: %q", tt.Texts())
	}
	text = ui.NewSignal("Thanks @DO")
	tt = open(t, padded(func() { Mentions(text, team(), selected, MentionsOptions{}) }), 500, 400)
	settles(t, tt)
	if _, ok := tt.Find("@dokafor"); !ok || exact(tt, "No one matches") {
		t.Errorf("case-folded match: %q", tt.Texts())
	}
}

func TestUserCardOnHover(t *testing.T) {
	shown := ui.NewSignal(false)
	u := team()[0]
	u.Bio = "Product designer"
	tt := open(t, padded(func() { UserCard(u, shown) }), 500, 400)
	settles(t, tt)
	if exact(tt, "Product designer") {
		t.Fatal("card shown before hover")
	}
	r, _ := tt.Find("Maya Chen")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	settles(t, tt)
	if !exact(tt, "Product designer") {
		t.Errorf("hover: %q", tt.Texts())
	}
}

func TestReactionToggleBack(t *testing.T) {
	reactions := held([]Reaction{{ID: "love", Name: "Love", Icon: "heart", Count: 1200, Active: true}})
	tt := open(t, padded(func() { ReactionBar(reactions) }), 500, 200)
	settles(t, tt)
	click(t, tt, "Love")
	settles(t, tt)
	if reactions.Peek()[0].Active || reactions.Peek()[0].Count != 1199 || !exact(tt, "1,199") {
		t.Errorf("reactions %+v texts %q", reactions.Peek(), tt.Texts())
	}
}

// opaque is a solid test photo.
func opaque(col color.RGBA) ui.ImageSource {
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for i := range 64 {
		img.SetRGBA(i%8, i/8, col)
	}
	return ui.NewBitmap(img)
}

func TestMediaPostReadingOrder(t *testing.T) {
	cols := []color.RGBA{{255, 0, 0, 255}, {0, 255, 0, 255}, {0, 0, 255, 255}, {255, 255, 0, 255}}
	images := make([]ui.ImageSource, len(cols))
	for i, col := range cols {
		images[i] = opaque(col)
	}
	tt := open(t, padded(func() { ui.Column().Style(s.Width(400)).Children(func() { MediaPost(images) }) }), 500, 400)
	settles(t, tt)
	img := tt.Image()
	// The second photo sits top right.
	at := img.RGBAAt(10+300, 10+60)
	if at.G < 200 || at.R > 60 {
		t.Errorf("top right is %v, want the second photo", at)
	}
}
