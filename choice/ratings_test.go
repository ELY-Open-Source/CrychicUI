package choice

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestEmojiRating(t *testing.T) {
	v := ui.NewSignal(0)
	changes, changed := count()
	tt := uitest.Open(t, func() { EmojiRating("Mood", v, EmojiRatingOptions{}).OnChange(changed) }, 300, 120)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Good")
	if v.Peek() != 4 {
		t.Fatalf("value %d", v.Peek())
	}
	uitest.Settles(t, tt, "EmojiRating face")
	tt.Key(0, ui.KeyRight)
	if v.Peek() != 5 || *changes != 2 {
		t.Errorf("arrow gave %d, changes %d", v.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Select, sound.Select)
	rejects(t, "choice: EmojiRating needs a label and a value from 0 to 5", func() { EmojiRating("x", ui.NewSignal(6), EmojiRatingOptions{}) })
}

func TestNPS(t *testing.T) {
	score := ui.NewSignal(-1)
	changes, changed := count()
	tt := uitest.Open(t, func() { NPS("Recommend", score, NPSOptions{High: "Surely"}).OnChange(changed) }, 500, 120)
	uitest.Find(t, tt, "Not likely")
	uitest.Find(t, tt, "Surely")
	before := uitest.Baseline()
	uitest.Click(t, tt, "9")
	if score.Peek() != 9 || *changes != 1 {
		t.Fatalf("score %d changes %d", score.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Select)
	uitest.Settles(t, tt, "NPS cell")
	rejects(t, "choice: NPS needs a label and a score from -1 to 10", func() { NPS("x", ui.NewSignal(11), NPSOptions{}) })
}

func TestLikert(t *testing.T) {
	v := ui.NewSignal(-1)
	changes, changed := count()
	tt := uitest.Open(t, func() { Likert("The docs are clear.", v, LikertOptions{}).OnChange(changed) }, 600, 160)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Agree")
	if v.Peek() != 3 || *changes != 1 {
		t.Fatalf("value %d changes %d", v.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Select)
	uitest.Settles(t, tt, "Likert dot")
	rejects(t, "choice: Likert needs a statement and a value from -1 to len(Labels)-1", func() { Likert("x", ui.NewSignal(5), LikertOptions{}) })
}

func TestStarRating(t *testing.T) {
	v := ui.NewSignal(0)
	changes, changed := count()
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() { StarRating("Rating", v, StarRatingOptions{}).OnChange(changed) })
	}, 300, 120)
	r := uitest.Find(t, tt, "Rating")
	star := func(n float32) ui.Point { return ui.Point{X: r.X + r.W/5*(n-0.5), Y: r.Y + r.H/2} }
	before := uitest.Baseline()
	tt.ClickAt(star(4))
	if v.Peek() != 4 {
		t.Fatalf("click on the fourth star gave %d", v.Peek())
	}
	uitest.Settles(t, tt, "StarRating bounce")
	tt.Key(0, ui.KeyLeft)
	if v.Peek() != 3 {
		t.Errorf("arrow left gave %d", v.Peek())
	}
	tt.ClickAt(star(3))
	if v.Peek() != 0 || *changes != 3 {
		t.Errorf("click on the set star gave %d after %d changes, want 0 after 3", v.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Select, sound.Select, sound.Select)
	rest := tt.Image()
	tt.MoveTo(star(5))
	tt.Frame()
	if differ(rest, tt.Image()) == 0 {
		t.Error("hovering a star previews nothing")
	}
	const bad = "choice: StarRating needs a label and a value from 0 to Max"
	rejects(t, bad, func() { StarRating("x", ui.NewSignal(6), StarRatingOptions{}) })
	rejects(t, bad, func() { StarRating("x", ui.NewSignal(0), StarRatingOptions{Max: -1}) })
}

func TestThumbs(t *testing.T) {
	v := ui.NewSignal(0)
	changes, changed := count()
	tt := uitest.Open(t, func() { Thumbs("Answer", v, ThumbsOptions{}).OnChange(changed) }, 200, 80)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Helpful")
	if v.Peek() != 1 {
		t.Fatalf("value %d", v.Peek())
	}
	uitest.Settles(t, tt, "Thumbs bounce")
	uitest.Click(t, tt, "Not helpful")
	uitest.Click(t, tt, "Not helpful")
	if v.Peek() != 0 || *changes != 3 {
		t.Errorf("second click gave %d after %d changes, want 0 after 3", v.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Select, sound.Select, sound.Select)
	rejects(t, "choice: Thumbs needs a label and a value from -1 to 1", func() { Thumbs("x", ui.NewSignal(2), ThumbsOptions{}) })
}
