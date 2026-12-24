package social

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestRankingBarsFollowScores(t *testing.T) {
	u := team()
	rows := func(second int) []RankedUser {
		return []RankedUser{{User: u[0], Score: 100}, {User: u[1], Score: second}}
	}
	live := held(rows(50))
	tt := open(t, padded(func() { Ranking(live, RankingOptions{}) }), 500, 400)
	settles(t, tt)
	live.Set(rows(25))
	tt.Frame()
	settles(t, tt)
	want := open(t, padded(func() { Ranking(rows(25), RankingOptions{}) }), 500, 400)
	settles(t, want)
	if !bytes.Equal(tt.Image().Pix, want.Image().Pix) {
		t.Error("second bar kept its old share after the score fell")
	}
}

func TestReviewOverflowTileVisible(t *testing.T) {
	photos := make([]ui.ImageSource, 6)
	for i := range photos {
		photos[i] = opaque(color.RGBA{uint8(40 * i), 90, 120, 255})
	}
	review := ReviewData{ID: "r", Author: team()[0], Rating: 4, Text: "Lovely", Photos: photos}
	tt := open(t, padded(func() { Review(review) }), 500, 500)
	settles(t, tt)
	r, ok := tt.Find("+2")
	if !ok || r.W == 0 || r.H == 0 {
		t.Errorf("+2 not visible: %v %+v", ok, r)
	}
}

func TestCommunityJoinKeepsFocus(t *testing.T) {
	community := held(CommunityData{ID: "k", Name: "Kiln", Description: "Potters", Members: 12})
	joined := ui.NewSignal(false)
	tt := open(t, padded(func() { Community(community.Get, joined, CommunityOptions{}) }), 500, 500)
	settles(t, tt)
	click(t, tt, "Join")
	more := community.Peek()
	more.Faces = []string{"Priya Nair", "Daniel Okafor"}
	community.Set(more)
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if joined.Peek() {
		t.Error("Space did not leave: Join lost focus when faces appeared")
	}
}

func TestGiftCountsStayInTiles(t *testing.T) {
	gifts := held([]GiftData{{ID: "a", Name: "Heart", Icon: "heart", Count: math.MaxInt},
		{ID: "b", Name: "Coffee", Icon: "coffee", Count: math.MaxInt - 1}, {ID: "c", Name: "Gem", Icon: "gem", Count: math.MaxInt - 2}})
	selected := ui.NewSignal("")
	tt := open(t, narrow(func() { Gift(gifts, selected, GiftOptions{}) }), 500, 400)
	settles(t, tt)
	for _, g := range gifts.Peek() {
		tile, _ := tt.Find(g.Name)
		count, ok := tt.Find(fmt.Sprintf("×%s", grouped(g.Count)))
		if !ok || count.X < tile.X-0.5 || count.X+count.W > tile.X+tile.W+0.5 {
			t.Errorf("%s count %+v leaves tile %+v", g.Name, count, tile)
		}
	}
}

func TestProfileCompleteExactPercent(t *testing.T) {
	steps := make([]ProfileStep, 100)
	for i := range steps {
		steps[i] = ProfileStep{ID: fmt.Sprint(i), Title: fmt.Sprint("Step ", i), Done: i < 53}
	}
	tt := open(t, padded(func() { ProfileComplete(steps, ProfileCompleteOptions{}) }), 500, 600)
	settles(t, tt)
	if !exact(tt, "53%") || !exact(tt, "53/100 complete") {
		t.Errorf("texts %q", tt.Texts()[:4])
	}
}

func TestCirclePanicsNameCaller(t *testing.T) {
	notices := []SocialNotification{{ID: "n1", Kind: "like", Time: "2m", Actors: []string{"Priya Nair"}}}
	panics(t, "one %s", func() {
		NotificationsFeed(notices, NotificationsFeedOptions{Like: "%s and %s liked your post"})
	})
	panics(t, `Testimonial "Priya Nair"`, func() { Testimonial("", "Priya Nair", "Potter") })
	for _, vote := range []*ui.Signal[int]{ui.NewSignal(2), nil} {
		panics(t, `Question "Why glaze?"`, func() {
			Question(held(QuestionData{ID: "q", Title: "Why glaze?", Body: "Asking"}), vote, QuestionOptions{})
		})
	}
}

// grouped writes n with commas, as the components do.
func grouped(n int) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
