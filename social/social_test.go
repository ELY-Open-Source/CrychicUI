package social

import (
	"image"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestPost(t *testing.T) {
	state := ui.NewSignal(PostState{})
	tt := open(t, padded(func() { Post(testPost(), state, PostOptions{}) }), 500, 400)
	settles(t, tt)
	before := uitest.Baseline()
	click(t, tt, "Like")
	if !state.Peek().Liked || !tt.HasText("Shipping") {
		t.Errorf("state %+v texts %q", state.Peek(), tt.Texts())
	}
	uitest.Cues(t, before, sound.Pop)
}

func TestFeed(t *testing.T) {
	fresh := ui.NewSignal(true)
	tt := open(t, padded(func() { Feed([]PostData{testPost()}, fresh, FeedOptions{}) }), 500, 300)
	settles(t, tt)
	before := uitest.Baseline()
	click(t, tt, "New posts")
	if fresh.Peek() {
		t.Error("new posts pill remains")
	}
	uitest.Cues(t, before, sound.Notify)
}

func TestPostComposer(t *testing.T) {
	draft, added, sent := ui.NewSignal("Hello"), ui.NewSignal(false), false
	tt := open(t, padded(func() {
		PostComposer(draft, nil, added, func() { sent = true }, PostComposerOptions{})
	}), 500, 350)
	settles(t, tt)
	before := uitest.Baseline()
	click(t, tt, "Post")
	if !sent || !tt.HasText("5/280") {
		t.Errorf("sent %v texts %q", sent, tt.Texts())
	}
	uitest.Cues(t, before, sound.Send)
}

func TestPostComposerLimit(t *testing.T) {
	draft, added, sent := ui.NewSignal("too long"), ui.NewSignal(false), false
	tt := open(t, padded(func() {
		PostComposer(draft, nil, added, func() { sent = true }, PostComposerOptions{Limit: 3})
	}), 500, 350)
	settles(t, tt)
	uitest.Click(t, tt, "Post")
	tt.Frame()
	if sent {
		t.Error("over-limit post sent")
	}
}

func TestPostActions(t *testing.T) {
	state := ui.NewSignal(PostState{})
	tt := open(t, padded(func() { PostActions(state, PostActionsOptions{}) }), 500, 180)
	settles(t, tt)
	before := uitest.Baseline()
	click(t, tt, "Share")
	click(t, tt, "Save")
	if state.Peek().Action != "share" || !state.Peek().Saved {
		t.Errorf("state %+v", state.Peek())
	}
	uitest.Cues(t, before, sound.Pop, sound.Pop)
}

func TestCommentThread(t *testing.T) {
	draft, sent := ui.NewSignal("Thanks"), false
	comments := []Comment{{ID: "c1", Text: "First", Author: testUser(), Replies: []Comment{{ID: "c2", Text: "Nested", Author: testUser()}}}}
	tt := open(t, padded(func() {
		CommentThread(comments, draft, func() { sent = true }, CommentThreadOptions{})
	}), 500, 400)
	settles(t, tt)
	before := uitest.Baseline()
	click(t, tt, "Reply")
	if !sent || !tt.HasText("Nested") {
		t.Errorf("sent %v texts %q", sent, tt.Texts())
	}
	uitest.Cues(t, before, sound.Send)
}

func TestProfileHeader(t *testing.T) {
	following := ui.NewSignal(false)
	tt := open(t, padded(func() { ProfileHeader(testUser(), following, ProfileHeaderOptions{}) }), 500, 300)
	settles(t, tt)
	before := uitest.Baseline()
	click(t, tt, "Follow")
	if !following.Peek() {
		t.Error("not following")
	}
	uitest.Cues(t, before, sound.Toggle)
}

func TestProfileStats(t *testing.T) {
	tt := open(t, padded(func() { ProfileStats(always(12), always(1200), always(40), ProfileStatsOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("1,200") || !tt.HasText("Followers") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestWhoToFollow(t *testing.T) {
	following := flags()
	tt := open(t, padded(func() {
		WhoToFollow([]User{testUser()}, following, WhoToFollowOptions{})
	}), 500, 180)
	settles(t, tt)
	before := uitest.Baseline()
	click(t, tt, "Follow Ana")
	if !following.Peek()["ana"] {
		t.Errorf("following %v", following.Peek())
	}
	uitest.Cues(t, before, sound.Toggle)
}

func TestStoryRing(t *testing.T) {
	opened := ui.NewSignal("")
	stories := []Story{{ID: "s1", User: testUser()}}
	tt := open(t, padded(func() { StoryRing(stories, opened) }), 500, 220)
	settles(t, tt)
	before := uitest.Baseline()
	click(t, tt, "Ana")
	if opened.Peek() != "s1" {
		t.Errorf("opened %q", opened.Peek())
	}
	uitest.Cues(t, before, sound.Open)
}

func TestHashtag(t *testing.T) {
	opened := ui.NewSignal(false)
	tt := open(t, padded(func() { Hashtag("#mygo", always(42), opened, HashtagOptions{}) }), 500, 180)
	settles(t, tt)
	before := uitest.Baseline()
	click(t, tt, "#mygo")
	if !opened.Peek() || !tt.HasText("42 posts") {
		t.Errorf("opened %v texts %q", opened.Peek(), tt.Texts())
	}
	uitest.Cues(t, before, sound.Tap)
}

func TestTrending(t *testing.T) {
	topics := []Topic{{ID: "mygo", Tag: "#mygo", Posts: 42}, {ID: "ui", Tag: "#ui", Posts: 20}}
	tt := open(t, padded(func() { Trending(topics, TrendingOptions{}) }), 500, 220)
	settles(t, tt)
	if !tt.HasText("#mygo") || !tt.HasText("42 posts") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestPollPost(t *testing.T) {
	choices := held([]PollChoice{{ID: "yes", Text: "Yes", Votes: 2}, {ID: "no", Text: "No", Votes: 1}})
	voted := ui.NewSignal("")
	tt := open(t, padded(func() {
		PollPost("Ship?", choices, ui.Current().Now().Add(time.Hour), voted, PollPostOptions{})
	}), 500, 350)
	settles(t, tt)
	before := uitest.Baseline()
	click(t, tt, "Yes")
	if voted.Peek() != "yes" || choices.Peek()[0].Votes != 3 {
		t.Errorf("voted %q choices %+v", voted.Peek(), choices.Peek())
	}
	uitest.Cues(t, before, sound.Select)
}

func TestMediaPost(t *testing.T) {
	images := []ui.ImageSource{ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 2, 2)))}
	tt := open(t, padded(func() { MediaPost(images) }), 500, 300)
	tt.Frame()
	if !tt.Animating() && !tt.FrameRequested() {
		t.Error("no arrival motion")
	}
}

func TestMentions(t *testing.T) {
	text, selected := ui.NewSignal("Hi @a"), ui.NewSignal("")
	tt := open(t, padded(func() {
		Mentions(text, []User{testUser()}, selected, MentionsOptions{})
	}), 500, 300)
	settles(t, tt)
	before := uitest.Baseline()
	click(t, tt, "@ana")
	tt.Type("!")
	tt.Frame()
	if selected.Peek() != "ana" || text.Peek() != "Hi @ana !" {
		t.Errorf("selected %q text %q", selected.Peek(), text.Peek())
	}
	uitest.Cues(t, before, sound.Select)
}

func TestUserCard(t *testing.T) {
	shown := ui.NewSignal(false)
	tt := open(t, padded(func() { UserCard(testUser(), shown) }), 500, 250)
	settles(t, tt)
	before := uitest.Baseline()
	click(t, tt, "Ana")
	if !shown.Peek() || !tt.HasText("Designer") {
		t.Errorf("open %v texts %q", shown.Peek(), tt.Texts())
	}
	uitest.Cues(t, before, sound.Toggle)
}

func TestFollowers(t *testing.T) {
	following := flags()
	tt := open(t, padded(func() { Followers([]User{testUser()}, following, FollowersOptions{}) }), 500, 180)
	settles(t, tt)
	before := uitest.Baseline()
	click(t, tt, "Follow back Ana")
	if !following.Peek()["ana"] {
		t.Errorf("following %v", following.Peek())
	}
	uitest.Cues(t, before, sound.Toggle)
}

func TestProfileBadges(t *testing.T) {
	badges := []Badge{{ID: "b1", Name: "Creator", Icon: "award"}}
	tt := open(t, padded(func() { ProfileBadges(badges) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("Creator") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestReactionBar(t *testing.T) {
	reactions := held([]Reaction{{ID: "heart", Name: "Heart", Icon: "heart", Count: 2}})
	tt := open(t, padded(func() { ReactionBar(reactions) }), 500, 180)
	settles(t, tt)
	before := uitest.Baseline()
	click(t, tt, "Heart")
	if !reactions.Peek()[0].Active || reactions.Peek()[0].Count != 3 {
		t.Errorf("reactions %+v", reactions.Peek())
	}
	uitest.Cues(t, before, sound.Pop)
}

func TestMentionsClosesAfterSpace(t *testing.T) {
	text, selected := ui.NewSignal("Hi @ana "), ui.NewSignal("")
	tt := open(t, padded(func() {
		Mentions(text, []User{testUser()}, selected, MentionsOptions{})
	}), 500, 300)
	settles(t, tt)
	if _, ok := tt.Find("@ana"); ok {
		t.Errorf("suggestions remain: %q", tt.Texts())
	}
}
