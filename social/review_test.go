package social

import (
	"image"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestPostCopyOverrides(t *testing.T) {
	state := ui.NewSignal(PostState{})
	tt := open(t, padded(func() {
		Post(testPost(), state, PostOptions{Likes: "%s appreciations"})
	}), 500, 400)
	settles(t, tt)
	if !tt.HasText("2 appreciations") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestReactionMaximum(t *testing.T) {
	reactions := held([]Reaction{{ID: "heart", Name: "Heart", Icon: "heart", Count: math.MaxInt}})
	tt := open(t, padded(func() { ReactionBar(reactions) }), 500, 180)
	settles(t, tt)
	uitest.Click(t, tt, "Heart")
	tt.Frame()
	if reactions.Peek()[0].Count != math.MaxInt || reactions.Peek()[0].Active {
		t.Errorf("reactions %+v", reactions.Peek())
	}
}

func TestCommentComposerKeepsFocusOnInsert(t *testing.T) {
	comments := held([]Comment{{ID: "social.commentComposerKey:0", Text: "First", Author: testUser()}})
	draft := ui.NewSignal("abc")
	tt := open(t, padded(func() {
		CommentThread(comments, draft, func() {}, CommentThreadOptions{})
	}), 500, 400)
	settles(t, tt)
	uitest.Click(t, tt, "Write a reply")
	comments.Set(append(slices.Clone(comments.Peek()), Comment{ID: "social.commentComposerKey:1", Text: "Second", Author: testUser()}))
	tt.Frame()
	tt.Type("!")
	tt.Frame()
	if draft.Peek() != "abc!" || !tt.Focused("Write a reply") {
		t.Errorf("draft %q focused %v", draft.Peek(), tt.Focused("Write a reply"))
	}
}

func TestPostComposerKeepsFocusWhenMediaAppears(t *testing.T) {
	draft, added := ui.NewSignal("Hello"), ui.NewSignal(false)
	media := held[ui.ImageSource](nil)
	tt := open(t, padded(func() {
		PostComposer(draft, media.Get, added, func() {}, PostComposerOptions{})
	}), 500, 400)
	settles(t, tt)
	click(t, tt, "Post")
	media.Set(ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 2, 2))))
	tt.Frame()
	if !tt.Focused("Post") {
		t.Error("post button lost focus after media insertion")
	}
}

func TestPollTotalOverflowRejected(t *testing.T) {
	choices := held([]PollChoice{{ID: "a", Text: "A", Votes: math.MaxInt}, {ID: "b", Text: "B", Votes: math.MaxInt}, {ID: "c", Text: "C", Votes: 2}})
	voted := ui.NewSignal("")
	defer func() {
		if recover() == nil {
			t.Error("expected poll total overflow panic")
		}
	}()
	ui.NewTester(func() {
		PollPost("Ship?", choices, time.Now().Add(time.Hour), voted, PollPostOptions{})
	}, 500, 350).Close()
}

func TestPollLargeTotal(t *testing.T) {
	choices := held([]PollChoice{{ID: "yes", Text: "Yes", Votes: math.MaxInt - 1}, {ID: "no", Text: "No", Votes: 1}})
	voted := ui.NewSignal("")
	tt := open(t, padded(func() {
		PollPost("Ship?", choices, ui.Current().Now().Add(time.Hour), voted, PollPostOptions{})
	}), 500, 350)
	settles(t, tt)
	click(t, tt, "No")
	if choices.Peek()[1].Votes != 2 || voted.Peek() != "no" {
		t.Errorf("choices %+v voted %q", choices.Peek(), voted.Peek())
	}
}
