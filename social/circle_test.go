package social

import (
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func joined(tt *ui.Tester) string { return strings.Join(tt.Texts(), "\n") }

func TestCircleListsKeepIdentity(t *testing.T) {
	users, invited := held(team()), flags()
	tt := open(t, padded(func() { Invite(always("https://kiln.co/join"), users, invited, InviteOptions{}) }), 500, 500)
	settles(t, tt)
	swapUnderPress(t, tt, "Invite Daniel Okafor", func() { swap(users) })
	if invited.Peek()["maya"] {
		t.Errorf("Invite: the row that slid in was invited: %v", invited.Peek())
	}

	gifts := held([]GiftData{{ID: "heart", Name: "Heart", Icon: "heart"}, {ID: "coffee", Name: "Coffee", Icon: "coffee"}})
	selected := ui.NewSignal("")
	tt = open(t, padded(func() { Gift(gifts, selected, GiftOptions{}) }), 500, 300)
	settles(t, tt)
	swapUnderPress(t, tt, "Coffee", func() { swap(gifts) })
	for _, g := range gifts.Peek() {
		if g.ID == "heart" && g.Count != 0 {
			t.Errorf("Gift: the tile that slid in was sent: %+v", gifts.Peek())
		}
	}

	links := held([]SocialLink{{ID: "site", Name: "Website", Icon: "globe", URL: "https://kiln.co"}, {ID: "mail", Name: "Email", Icon: "mail", URL: "mailto:a@kiln.co"}})
	opened := ui.NewSignal("")
	tt = open(t, padded(func() { SocialLinks(links, opened) }), 500, 200)
	settles(t, tt)
	swapUnderPress(t, tt, "Email", func() { swap(links) })
	if opened.Peek() == "https://kiln.co" {
		t.Errorf("SocialLinks opened the link that slid in")
	}
}

func TestCircleRepeatsPanic(t *testing.T) {
	u := team()
	cases := map[string]func(){
		"Invite": func() {
			Invite(always("https://a"), []User{u[0], u[0]}, flags(), InviteOptions{})
		},
		"Ranking": func() {
			Ranking([]RankedUser{{User: u[0], Score: 2}, {User: u[0], Score: 1}}, RankingOptions{})
		},
		"ProfileComplete": func() {
			ProfileComplete([]ProfileStep{{ID: "a", Title: "A"}, {ID: "a", Title: "B"}}, ProfileCompleteOptions{})
		},
		"SocialLinks": func() {
			l := SocialLink{ID: "a", Name: "A", Icon: "globe", URL: "https://a"}
			SocialLinks([]SocialLink{l, l}, ui.NewSignal(""))
		},
		"Gift": func() {
			g := held([]GiftData{{ID: "a", Name: "A", Icon: "gift"}, {ID: "a", Name: "B", Icon: "gift"}})
			Gift(g, ui.NewSignal(""), GiftOptions{})
		},
		"NotificationsFeed": func() {
			n := SocialNotification{ID: "n", Kind: "like", Time: "1m", Actors: []string{"Maya Chen"}}
			NotificationsFeed([]SocialNotification{n, n}, NotificationsFeedOptions{})
		},
		"Question": func() {
			q := held(QuestionData{ID: "q", Title: "Why?", Body: "Because", Tags: []string{"glaze", "glaze"}})
			Question(q, ui.NewSignal(0), QuestionOptions{})
		},
	}
	for name, view := range cases {
		panics(t, name, view)
	}
	panics(t, "Ranking", func() {
		Ranking([]RankedUser{{User: u[0], Score: 1}, {User: u[1], Score: 2}}, RankingOptions{})
	})
}

func TestCircleGroupedCounts(t *testing.T) {
	u := team()
	views := map[string]func(){
		"18,342 members": func() {
			Community(always(CommunityData{ID: "p", Name: "Potters", Description: "Clay", Members: 18342}), ui.NewSignal(false), CommunityOptions{})
		},
		"4,210 members": func() {
			GroupCard(always(GroupData{ID: "g", Name: "Glaze", Privacy: "Public", Members: 4210}), GroupCardOptions{})
		},
		"2,480 pts": func() { Ranking([]RankedUser{{User: u[0], Score: 2480}}, RankingOptions{}) },
		"1,204 watching": func() {
			Live(always(LiveData{ID: "l", Title: "Mugs", Streamer: "Priya Nair", Viewers: 1204, Cover: opaque(color.RGBA{200, 200, 200, 255})}), LiveOptions{})
		},
		"1 share": func() { ShareCount(always(1), ShareCountOptions{}) },
		"1 answer": func() {
			Question(held(QuestionData{ID: "q", Title: "Why?", Body: "Because", Answers: 1}), ui.NewSignal(0), QuestionOptions{})
		},
		"3,214 shares": func() { ShareCount(always(3214), ShareCountOptions{}) },
	}
	for want, view := range views {
		tt := open(t, padded(view), 500, 500)
		settles(t, tt)
		if !exact(tt, want) {
			t.Errorf("want %q in %q", want, tt.Texts())
		}
	}
}

func TestReviewMorePhotos(t *testing.T) {
	photos := make([]ui.ImageSource, 6)
	for i := range photos {
		photos[i] = opaque(color.RGBA{uint8(40 * i), 90, 120, 255})
	}
	review := ReviewData{ID: "r", Author: team()[0], Rating: 4, Text: "Lovely", Photos: photos}
	tt := open(t, padded(func() { Review(review) }), 500, 500)
	settles(t, tt)
	if !exact(tt, "+2") {
		t.Errorf("no overflow tile: %q", tt.Texts())
	}
	panics(t, "Review", func() { Review(ReviewData{ID: "r", Author: team()[0], Rating: 6, Text: "x"}) })
}

func TestVoteArrowsToggleAndLimit(t *testing.T) {
	score, vote := ui.NewSignal(1284), ui.NewSignal(0)
	tt := open(t, padded(func() { VoteArrows(score, vote, VoteArrowsOptions{}) }), 500, 300)
	settles(t, tt)
	click(t, tt, "Upvote")
	settles(t, tt)
	if score.Peek() != 1285 || !exact(tt, "1,285") {
		t.Fatalf("up: score %d texts %q", score.Peek(), tt.Texts())
	}
	click(t, tt, "Upvote")
	if score.Peek() != 1284 || vote.Peek() != 0 {
		t.Errorf("second up should clear: score %d vote %d", score.Peek(), vote.Peek())
	}
	score.Set(math.MaxInt)
	tt.Frame()
	uitest.Click(t, tt, "Upvote")
	tt.Frame()
	if score.Peek() != math.MaxInt || vote.Peek() != 0 {
		t.Errorf("overflowed: score %d vote %d", score.Peek(), vote.Peek())
	}
}

func TestNotificationPhrases(t *testing.T) {
	notices := []SocialNotification{
		{ID: "n1", Kind: "like", Time: "2m", Actors: []string{"Priya Nair", "Daniel Okafor", "Sofia Rossi"}},
		{ID: "n2", Kind: "like", Time: "1h", Actors: []string{"Lucas Martin", "Jonas Berg"}},
	}
	tt := open(t, padded(func() { NotificationsFeed(notices, NotificationsFeedOptions{}) }), 500, 500)
	settles(t, tt)
	all := joined(tt)
	for _, want := range []string{"Priya Nair and 2 others liked your post", "Lucas Martin and Jonas Berg liked your post"} {
		if !strings.Contains(all, want) {
			t.Errorf("want %q in %q", want, tt.Texts())
		}
	}
	if strings.Contains(all, "New followers") {
		t.Errorf("empty group shows its header: %q", tt.Texts())
	}
	panics(t, "NotificationsFeed", func() {
		NotificationsFeed(notices, NotificationsFeedOptions{Like: "liked your post"})
	})
}

func TestProfileCompleteDone(t *testing.T) {
	steps := held([]ProfileStep{{ID: "a", Title: "Add a photo", Done: true}, {ID: "b", Title: "Write a bio", Done: true}, {ID: "c", Title: "Share a post"}})
	tt := open(t, padded(func() { ProfileComplete(steps, ProfileCompleteOptions{}) }), 500, 500)
	settles(t, tt)
	if !exact(tt, "66%") || exact(tt, "All set") {
		t.Fatalf("partial: %q", tt.Texts())
	}
	done := slices.Clone(steps.Peek())
	done[2].Done = true
	steps.Set(done)
	tt.Frame()
	settles(t, tt)
	if !exact(tt, "100%") || !exact(tt, "All set") {
		t.Errorf("done: %q", tt.Texts())
	}
}

func TestLivePulses(t *testing.T) {
	live := LiveData{ID: "l", Title: "Mugs", Streamer: "Priya Nair", Viewers: 3, Cover: opaque(color.RGBA{200, 200, 200, 255})}
	tt := open(t, padded(func() { Live(always(live), LiveOptions{}) }), 500, 500)
	tt.Advance(5 * time.Second)
	if !tt.Animating() && !tt.FrameRequested() {
		t.Error("live dot stopped pulsing")
	}
}

func TestGiftAtMaximum(t *testing.T) {
	gifts := held([]GiftData{{ID: "gem", Name: "Gem", Icon: "gem", Count: math.MaxInt}})
	selected := ui.NewSignal("")
	tt := open(t, padded(func() { Gift(gifts, selected, GiftOptions{}) }), 500, 300)
	settles(t, tt)
	uitest.Click(t, tt, "Gem")
	tt.Frame()
	if gifts.Peek()[0].Count != math.MaxInt || selected.Peek() != "" {
		t.Errorf("gifts %+v selected %q", gifts.Peek(), selected.Peek())
	}
}
