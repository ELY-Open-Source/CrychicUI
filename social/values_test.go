package social

import (
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

// TestChangesAreHeardOnce edits each value once, then sets it.
func TestChangesAreHeardOnce(t *testing.T) {
	u, soon := team(), time.Now().Add(1000*time.Hour)
	state, comments := ui.NewSignal(PostState{}), []Comment{{ID: "c", Text: "First", Author: u[0]}}
	post := PostData{ID: "p", Text: "Kiln day", Author: u[0], Likes: 7}
	saved, joined, following, opened, shown := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	followed, back, invited, fresh := flags(), flags(), flags(), ui.NewSignal(true)
	score, vote, asked := ui.NewSignal(4), ui.NewSignal(0), ui.NewSignal(0)
	question := held(QuestionData{ID: "q", Title: "Why?", Body: "Because", Votes: 8})
	choices, voted := held([]PollChoice{{ID: "a", Text: "Oat", Votes: 3}, {ID: "b", Text: "Sea", Votes: 1}}), ui.NewSignal("")
	gifts, sent := held([]GiftData{{ID: "gem", Name: "Gem", Icon: "gem"}}), ui.NewSignal("")
	reactions := held([]Reaction{{ID: "love", Name: "Love", Icon: "heart", Count: 2}})
	text, person := ui.NewSignal("Hi @pr"), ui.NewSignal("")
	draft, added, reply := ui.NewSignal("Hello"), ui.NewSignal(false), ui.NewSignal("Thanks")
	all := func(id string) map[string]bool { return map[string]bool{id: true} }
	for name, tc := range map[string]struct {
		view  func() ui.Element
		press string
		set   func()
		want  string
	}{
		"Bookmark": {func() ui.Element { return Bookmark(saved, BookmarkOptions{}) }, "Save", func() { saved.Set(false) }, "Save"},
		"Community": {func() ui.Element {
			return Community(always(CommunityData{ID: "k", Name: "Kiln", Description: "Clay"}), joined, CommunityOptions{})
		}, "Join", func() { joined.Set(false) }, "Join"},
		"ProfileHeader": {func() ui.Element { return ProfileHeader(u[0], following, ProfileHeaderOptions{}) }, "Follow", func() { following.Set(false) }, "Follow"},
		"Post":          {func() ui.Element { return Post(post, state, PostOptions{}) }, "Like", func() { state.Set(PostState{}) }, "7"},
		"Feed":          {func() ui.Element { return Feed([]PostData{post}, fresh, FeedOptions{}) }, "New posts", func() { fresh.Set(true) }, "New posts"},
		"WhoToFollow":   {func() ui.Element { return WhoToFollow(u, followed, WhoToFollowOptions{}) }, "Follow Maya Chen", func() { followed.Set(all("priya")) }, "Following"},
		"Followers":     {func() ui.Element { return Followers(u, back, FollowersOptions{}) }, "Follow back Maya Chen", func() { back.Set(all("priya")) }, "Following"},
		"Invite":        {func() ui.Element { return Invite(always("https://a"), u, invited, InviteOptions{}) }, "Invite Maya Chen", func() { invited.Set(all("priya")) }, "Invited"},
		"VoteArrows":    {func() ui.Element { return VoteArrows(score, vote, VoteArrowsOptions{}) }, "Upvote", func() { score.Set(90) }, "90"},
		"Question": {func() ui.Element { return Question(question, asked, QuestionOptions{}) }, "Upvote", func() {
			next := question.Peek()
			next.Votes, next.Title = 77, "How?"
			question.Set(next)
		}, "77"},
		"PollPost": {func() ui.Element { return PollPost("Glaze?", choices, soon, voted, PollPostOptions{}) }, "Oat", func() {
			choices.Set([]PollChoice{{ID: "a", Text: "Oat", Votes: 1}, {ID: "b", Text: "Sea", Votes: 3}})
		}, "25%"},
		"Gift": {func() ui.Element { return Gift(gifts, sent, GiftOptions{}) }, "Gem", func() {
			gifts.Set([]GiftData{{ID: "gem", Name: "Gem", Icon: "gem", Count: 50}})
		}, "×50"},
		"ReactionBar": {func() ui.Element { return ReactionBar(reactions) }, "Love", func() {
			reactions.Set([]Reaction{{ID: "love", Name: "Love", Icon: "heart", Count: 31}})
		}, "31"},
		"Mentions":      {func() ui.Element { return Mentions(text, u, person, MentionsOptions{}) }, "@priyanair", func() { text.Set("Hey @zz") }, "No one matches"},
		"PostComposer":  {func() ui.Element { return PostComposer(draft, nil, added, func() {}, PostComposerOptions{}) }, "Post", func() { draft.Set("Hey") }, "3/280"},
		"CommentThread": {func() ui.Element { return CommentThread(comments, reply, func() {}, CommentThreadOptions{}) }, "Reply", func() { reply.Set("Sure") }, "Sure"},
		"Hashtag":       {func() ui.Element { return Hashtag("#a", always(3), opened, HashtagOptions{}) }, "#a", func() { opened.Set(false) }, "3 posts"},
		"UserCard":      {func() ui.Element { return UserCard(testUser(), shown) }, "Ana", func() { shown.Set(false) }, "Ana"},
	} {
		t.Run(name, func(t *testing.T) {
			heard := 0
			tt := open(t, padded(func() { tc.view().OnChange(func() { heard++ }) }), 600, 700)
			settles(t, tt)
			if heard != 0 {
				t.Errorf("%d changes before any edit", heard)
			}
			click(t, tt, tc.press)
			settles(t, tt)
			if heard != 1 {
				t.Errorf("one edit heard %d times", heard)
			}
			tc.set()
			tt.Frame()
			settles(t, tt)
			if heard != 1 {
				t.Errorf("the app's own Set was heard: %d", heard)
			}
			if !strings.Contains(strings.Join(tt.Texts(), "\n"), tc.want) {
				t.Errorf("want %q in %q", tc.want, tt.Texts())
			}
		})
	}
}

func TestTypingIsHeard(t *testing.T) {
	for name, view := range map[string]func(text *ui.Signal[string]) ui.Element{
		"What's happening?": func(text *ui.Signal[string]) ui.Element {
			return PostComposer(text, nil, ui.NewSignal(false), func() {}, PostComposerOptions{})
		},
		"Write a reply": func(text *ui.Signal[string]) ui.Element {
			return CommentThread([]Comment{{ID: "c", Text: "First", Author: testUser()}}, text, func() {}, CommentThreadOptions{})
		},
		"Write with @mentions": func(text *ui.Signal[string]) ui.Element {
			return Mentions(text, team(), ui.NewSignal(""), MentionsOptions{})
		},
	} {
		text, heard := ui.NewSignal(""), 0
		tt := open(t, padded(func() { view(text).OnChange(func() { heard++ }) }), 500, 500)
		settles(t, tt)
		click(t, tt, name)
		tt.Type("a")
		tt.Frame()
		if heard != 1 || text.Peek() != "a" {
			t.Errorf("%s: heard %d, text %q", name, heard, text.Peek())
		}
	}
}

func TestMentionsFollowTheCaret(t *testing.T) {
	text := ui.NewSignal("@pr hello")
	tt := open(t, padded(func() { Mentions(text, team(), ui.NewSignal(""), MentionsOptions{}) }), 500, 500)
	settles(t, tt)
	click(t, tt, "Write with @mentions")
	tt.Key(0, ui.KeyHome)
	for range 3 {
		tt.Key(0, ui.KeyRight)
	}
	settles(t, tt)
	if !exact(tt, "Priya Nair") {
		t.Errorf("no suggestions at the @ word: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnd)
	settles(t, tt)
	if exact(tt, "Priya Nair") {
		t.Errorf("suggestions stay past the @ word: %q", tt.Texts())
	}
}

func TestReopeningIsSilent(t *testing.T) {
	opened, heard := ui.NewSignal(""), 0
	tt := open(t, padded(func() {
		StoryRing([]Story{{ID: "s", User: testUser()}}, opened).OnChange(func() { heard++ })
	}), 500, 250)
	settles(t, tt)
	click(t, tt, "Ana")
	click(t, tt, "Ana")
	if heard != 1 || opened.Peek() != "s" {
		t.Errorf("heard %d opened %q", heard, opened.Peek())
	}
}

func TestAnotherSpacing(t *testing.T) {
	var c *ui.Context
	tt := open(t, func() {
		c = ui.Current()
		padded(func() { VoteArrows(ui.NewSignal(1), ui.NewSignal(0), VoteArrowsOptions{}) })()
	}, 400, 300)
	settles(t, tt)
	was := uitest.Find(t, tt, "Upvote")
	wide := ui.LightTheme()
	wide.Spacing = 6
	c.SetTheme(wide)
	settles(t, tt)
	if r := uitest.Find(t, tt, "Upvote"); was.W != 32 || r.W != 48 || r.H != 48 {
		t.Errorf("arrow %v grew to %v, want 48 wide", was, r)
	}
}

func TestLaterBadValuesPanic(t *testing.T) {
	u := team()
	for want, tc := range map[string]struct {
		view func() (spoil func())
	}{
		`social: Followers has an empty or repeated "maya"`: {func() func() {
			users := held(u)
			Followers(users, flags(), FollowersOptions{})
			return func() { users.Set([]User{u[0], u[0]}) }
		}},
		"social: VoteArrows needs score and valid vote": {func() func() {
			vote := ui.NewSignal(0)
			VoteArrows(ui.NewSignal(0), vote, VoteArrowsOptions{})
			return func() { vote.Set(2) }
		}},
		"social: Gift needs gifts and selection": {func() func() {
			chosen := ui.NewSignal("")
			Gift(held([]GiftData{{ID: "gem", Name: "Gem", Icon: "gem"}}), chosen, GiftOptions{})
			return func() { chosen.Set("tea") }
		}},
	} {
		var spoil func()
		tt := ui.NewTester(padded(func() { spoil = tc.view() }), 500, 500)
		settles(t, tt)
		uitest.Panics(t, want, func() {
			spoil()
			tt.Frame()
		})
	}
}
