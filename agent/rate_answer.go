package agent

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RateReason is one reason a RateAnswer offers.
type RateReason struct {
	ID, Text string
}

// RateAnswerOptions name the question, actions and thanks.
type RateAnswerOptions struct {
	Question, Like, Dislike, Send, Thanks string
}

var (
	reasonBase = s.Of(across, s.Justify(s.Center), s.Padding(4, 10))
	reasonLook = s.Of(pill, bordered, s.Background(s.Palette.Background))
	reasonOn   = s.Checked(tinted, s.BorderColor(s.Palette.Accent))
	sendBase   = s.Of(across, s.Justify(s.Center), s.NoShrink(true), s.Gap(6), s.Padding(6, 12))
)

// RateAnswer takes a thumb, then a reason, then sends.
func RateAnswer(rating *ui.Signal[int], reasons []RateReason, reason *ui.Signal[string], sent *ui.Signal[bool], o RateAnswerOptions) ui.Element {
	const bad = "agent: RateAnswer needs a rating from -1 to 1, a reason or -1 and sent"
	if rating == nil || reason == nil || sent == nil {
		panic(bad)
	}
	id := func(r RateReason) string { return r.ID }
	ui.Effect(func() {
		if v, why := rating.Get(), reason.Get(); v < -1 || v > 1 || !offers(reasons, id, why) {
			panic(bad)
		}
	})
	seen := map[string]bool{}
	for _, r := range reasons {
		if r.Text == "" || seen[r.Text] {
			panic("agent: RateAnswer reasons must be unique and not empty")
		}
		seen[r.Text] = true
	}
	kit.Unique(reasons, id, "agent: RateAnswer")
	def(&o.Question, "Was this answer helpful?")
	def(&o.Like, "Helpful")
	def(&o.Dislike, "Not helpful")
	def(&o.Send, "Send feedback")
	def(&o.Thanks, "Thanks for the feedback")
	root := ui.Column().BaseStyle(stackBase).Style(panel, rounded()).Role(ui.RoleGroup).Label(o.Question)
	return root.Children(func() {
		ui.Show(sent, func() {
			done := ui.Row().BaseStyle(across, s.Gap(8)).Style(s.TextColor(s.Palette.Success))
			kit.Arrive(done, kit.From{Scale: 0.9, Fade: 1}, 0).Children(func() {
				glyph("circle-check")
				ui.Text(o.Thanks).Style(bold)
			})
		}, func() {
			rateThumbs(root, rating, reason, o)
			if len(reasons) > 0 {
				ui.DynamicOn(rating.Get, func(v int) {
					if v != 0 {
						rateReasons(root, reasons, reason)
					}
				})
			}
			ui.Show(func() bool { return rating.Get() != 0 }, func() {
				rateSend(o.Send, func() bool { return len(reasons) == 0 || reason.Get() != "" }, func() {
					sent.Set(true)
					root.SetChanged()
					sound.Play(sound.Send)
					kit.Log("RateAnswer", "sent", "rating", rating.Peek())
				})
			})
		})
	})
}

// rateThumbs is the question and both thumbs.
func rateThumbs(root ui.Element, rating *ui.Signal[int], reason *ui.Signal[string], o RateAnswerOptions) {
	thumb := func(name, mark string, v int) {
		round(name, mark).Style(voting).Checked(func() bool { return rating.Get() == v }).OnClick(func() {
			vote(rating, v)
			reason.Set("")
			root.SetChanged()
			sound.Play(sound.Toggle)
			kit.Log("RateAnswer", "rating", rating.Peek())
		})
	}
	ui.Row().BaseStyle(across, s.Gap(4)).Style(filled).Children(func() {
		ui.Text(o.Question).Style(rem(0.9), flexible)
		thumb(o.Like, "thumbs-up", 1)
		thumb(o.Dislike, "thumbs-down", -1)
	})
}

// rateReasons are the chips of one rating.
func rateReasons(root ui.Element, reasons []RateReason, reason *ui.Signal[string]) {
	over := blend(s.Palette.Background, s.Palette.SurfaceHover, 0.5)
	chips := ui.Row().BaseStyle(across, s.Wrap(true), s.Gap(6)).Style(filled).FocusGroup(ui.Horizontal)
	kit.Arrive(chips, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
		for i, r := range reasons {
			b := kit.Press(ui.ButtonBase().BaseStyle(reasonBase).Style(reasonLook, s.MaxWidth(s.Percent(100)),
				s.Dynamic(func() s.Attr { return s.Hover(s.Background(over())) }), reasonOn).
				Label(r.Text).Checked(func() bool { return reason.Get() == r.ID }))
			b.OnClick(func() {
				if reason.Peek() == r.ID {
					return
				}
				reason.Set(r.ID)
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("RateAnswer", "reason", "index", i)
			}).Children(func() { ui.Text(r.Text).BaseStyle(s.MaxWidth(240)).Style(rem(0.85), kept) })
		}
	})
}

// rateSend is the send button, off until ready.
func rateSend(label string, ready func() bool, send func()) {
	b := kit.Press(ui.ButtonBase().BaseStyle(sendBase).Style(s.AlignSelf(s.End), rounded(), solid,
		s.When(func() bool { return !ready() }, unsent)).Label(label)).Disabled(func() bool { return !ready() })
	kit.Arrive(b, kit.From{Y: 4, Fade: 1}, 0).OnClick(func() {
		if ready() {
			send()
		}
	}).Children(func() {
		glyph("send")
		ui.Text(label).Style(bold, kept)
	})
}
