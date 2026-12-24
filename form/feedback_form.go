package form

import (
	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// Feedback is what a FeedbackForm edits; Rating 0 is unrated.
type Feedback struct {
	Rating  int
	Comment string
}

// FeedbackFormOptions tune a FeedbackForm.
type FeedbackFormOptions struct {
	// Rating, Comment and Send are labels.
	Rating, Comment, Send string
}

// FeedbackForm takes stars and a comment; Send enables once rated.
func FeedbackForm(value *ui.Signal[Feedback], onSend func(), o FeedbackFormOptions) ui.Element {
	if value == nil {
		panic("form: FeedbackForm needs a value")
	}
	needs("FeedbackForm", "onSend", onSend)
	def(&o.Rating, "Rating")
	def(&o.Comment, "Comment")
	def(&o.Send, "Send feedback")
	root, all := stack(formBase), whole(value)
	return root.Children(func() {
		var stars ui.Element
		FieldGroup(o.Rating, FieldGroupOptions{}, func() {
			stars = piece(root, all, func(v *Feedback) *int { return &v.Rating }, func(v *ui.Signal[int]) ui.Element {
				return choice.StarRating(o.Rating, v, choice.StarRatingOptions{})
			})
		})
		FieldGroup(o.Comment, FieldGroupOptions{}, func() {
			piece(root, all, func(v *Feedback) *string { return &v.Comment }, area(3, 6))
		})
		submits(o.Send, sound.Send, stars, func() bool { return value.Get().Rating != 0 }, func() {
			v := value.Peek()
			kit.Log("FeedbackForm", "send", "rating", v.Rating, "comment", len(v.Comment))
			onSend()
		})
	})
}
