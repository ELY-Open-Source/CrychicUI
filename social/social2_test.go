package social

import (
	"image"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestRepost(t *testing.T) {
	action := ui.NewSignal("")
	changes := 0
	tt := open(t, padded(func() {
		Repost(action, RepostOptions{}).OnChange(func() { changes++ })
	}), 500, 250)
	settles(t, tt)
	before := uitest.Baseline()
	click(t, tt, "Repost")
	if changes != 0 {
		t.Errorf("menu open reported %d actions", changes)
	}
	click(t, tt, "Quote")
	click(t, tt, "Repost")
	if action.Peek() != "quote" || changes != 1 {
		t.Errorf("action %q changes %d", action.Peek(), changes)
	}
	uitest.Cues(t, before, sound.Pop, sound.Pop, sound.Pop)
}

func TestBookmark(t *testing.T) {
	saved := ui.NewSignal(false)
	tt := open(t, padded(func() { Bookmark(saved, BookmarkOptions{}) }), 500, 180)
	settles(t, tt)
	before := uitest.Baseline()
	click(t, tt, "Save")
	if !saved.Peek() {
		t.Error("not saved")
	}
	uitest.Cues(t, before, sound.Toggle)
}

func TestCommunity(t *testing.T) {
	joined := ui.NewSignal(false)
	community := CommunityData{ID: "ui", Name: "UI", Description: "Build", Members: 42}
	tt := open(t, padded(func() { Community(always(community), joined, CommunityOptions{}) }), 500, 300)
	settles(t, tt)
	before := uitest.Baseline()
	click(t, tt, "Join")
	if !joined.Peek() || !tt.HasText("42 members") {
		t.Errorf("joined %v texts %q", joined.Peek(), tt.Texts())
	}
	uitest.Cues(t, before, sound.Toggle)
}

func TestGroupCard(t *testing.T) {
	group := GroupData{ID: "ui", Name: "UI", Privacy: "Public", Members: 42}
	tt := open(t, padded(func() { GroupCard(always(group), GroupCardOptions{}) }), 500, 220)
	settles(t, tt)
	if !tt.HasText("Public") || !tt.HasText("42 members") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestInvite(t *testing.T) {
	invited := flags()
	link := ui.NewSignal("https://example.test/i")
	tt := open(t, padded(func() {
		Invite(link.Get, []User{testUser()}, invited, InviteOptions{})
	}), 500, 300)
	settles(t, tt)
	before := uitest.Baseline()
	click(t, tt, "Copy link")
	if tt.Clipboard() != link.Peek() {
		t.Errorf("clipboard %q", tt.Clipboard())
	}
	link.Set("https://example.test/new")
	tt.Frame()
	if !tt.HasText("Copy link") || tt.HasText("Copied") {
		t.Errorf("stale copy state: %q", tt.Texts())
	}
	click(t, tt, "Invite Ana")
	if !invited.Peek()["ana"] {
		t.Errorf("invited %v", invited.Peek())
	}
	uitest.Cues(t, before, sound.Pop, sound.Pop)
}

func TestRanking(t *testing.T) {
	rows := []RankedUser{{User: testUser(), Score: 100}}
	tt := open(t, padded(func() { Ranking(rows, RankingOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("100 pts") || !tt.HasText("Ana") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestReview(t *testing.T) {
	img := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 2, 2)))
	review := ReviewData{ID: "r1", Author: testUser(), Rating: 5, Text: "Great work", Photos: []ui.ImageSource{img}}
	tt := open(t, padded(func() { Review(review) }), 500, 400)
	settles(t, tt)
	if !tt.HasText("Great work") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestTestimonial(t *testing.T) {
	tt := open(t, padded(func() { Testimonial("Native feel", "Ana", "Designer") }), 500, 250)
	settles(t, tt)
	if !tt.HasText("Native feel") || !tt.HasText("Designer") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestQuestion(t *testing.T) {
	question := held(QuestionData{ID: "q1", Title: "Native?", Body: "How?", Answers: 2})
	vote := ui.NewSignal(0)
	tt := open(t, padded(func() { Question(question, vote, QuestionOptions{}) }), 500, 350)
	settles(t, tt)
	before := uitest.Baseline()
	click(t, tt, "Upvote")
	if question.Peek().Votes != 1 || vote.Peek() != 1 || !tt.HasText("2 answers") {
		t.Errorf("question %+v vote %d texts %q", question.Peek(), vote.Peek(), tt.Texts())
	}
	uitest.Cues(t, before, sound.Tick)
}

func TestQuestionVoteCopy(t *testing.T) {
	question := held(QuestionData{ID: "q1", Title: "Native?", Body: "How?"})
	vote := ui.NewSignal(0)
	tt := open(t, padded(func() {
		Question(question, vote, QuestionOptions{Up: "赞成", Down: "反对"})
	}), 500, 350)
	settles(t, tt)
	click(t, tt, "赞成")
	if question.Peek().Votes != 1 || !tt.HasText("反对") {
		t.Errorf("votes %d texts %q", question.Peek().Votes, tt.Texts())
	}
}

func TestVoteArrows(t *testing.T) {
	score, vote := ui.NewSignal(0), ui.NewSignal(0)
	tt := open(t, padded(func() { VoteArrows(score, vote, VoteArrowsOptions{}) }), 500, 180)
	settles(t, tt)
	before := uitest.Baseline()
	click(t, tt, "Upvote")
	click(t, tt, "Downvote")
	if score.Peek() != -1 || vote.Peek() != -1 {
		t.Errorf("score %d vote %d", score.Peek(), vote.Peek())
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick)
}

func TestNotificationsFeed(t *testing.T) {
	notices := []SocialNotification{{ID: "n1", Kind: "like", Actors: []string{"Ana"}, Time: "now"}, {ID: "n2", Kind: "follow", Actors: []string{"Ben"}, Time: "1m"}}
	tt := open(t, padded(func() { NotificationsFeed(notices, NotificationsFeedOptions{}) }), 500, 300)
	settles(t, tt)
	if !tt.HasText("Likes") || !tt.HasText("New followers") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestProfileComplete(t *testing.T) {
	steps := []ProfileStep{{ID: "photo", Title: "Add photo", Done: true}, {ID: "bio", Title: "Add bio"}}
	tt := open(t, padded(func() { ProfileComplete(steps, ProfileCompleteOptions{}) }), 500, 300)
	settles(t, tt)
	if !tt.HasText("1/2 complete") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestVerified(t *testing.T) {
	tt := open(t, padded(func() { Verified("Verified", VerifiedOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("Verified") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestSocialLinks(t *testing.T) {
	opened := ui.NewSignal("")
	links := []SocialLink{{ID: "gh", Name: "GitHub", Icon: "link", URL: "https://github.com"}}
	tt := open(t, padded(func() { SocialLinks(links, opened) }), 500, 180)
	settles(t, tt)
	before := uitest.Baseline()
	click(t, tt, "GitHub")
	if opened.Peek() != "https://github.com" {
		t.Errorf("opened %q", opened.Peek())
	}
	uitest.Cues(t, before, sound.Tap)
}

func TestLive(t *testing.T) {
	img := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 2, 2)))
	live := LiveData{ID: "l1", Title: "UI review", Streamer: "Ana", Viewers: 42, Cover: img}
	tt := open(t, padded(func() { Live(always(live), LiveOptions{}) }), 500, 400)
	settles(t, tt)
	if !tt.HasText("42 watching") || !tt.HasText("LIVE") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestGift(t *testing.T) {
	gifts := held([]GiftData{{ID: "flower", Name: "Flower", Icon: "flower"}})
	selected := ui.NewSignal("")
	tt := open(t, padded(func() { Gift(gifts, selected, GiftOptions{}) }), 500, 250)
	settles(t, tt)
	before := uitest.Baseline()
	click(t, tt, "Flower")
	if selected.Peek() != "flower" || gifts.Peek()[0].Count != 1 {
		t.Errorf("gifts %+v selected %q", gifts.Peek(), selected.Peek())
	}
	uitest.Cues(t, before, sound.Pop)
}

func TestShareCount(t *testing.T) {
	tt := open(t, padded(func() { ShareCount(always(42), ShareCountOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("42 shares") {
		t.Errorf("texts %q", tt.Texts())
	}
}
