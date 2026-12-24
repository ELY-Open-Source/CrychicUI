package form

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// rising fades out upward as another takes its place.
var rising = s.Of(ui.Animate(&ui.Transition{Animation: quick}), s.Exit(s.Y(-8), s.Opacity(0)))

// NewsletterFormOptions tune a NewsletterForm.
type NewsletterFormOptions struct {
	// Label, Placeholder, Subscribe and Done are caller copy.
	Label, Placeholder, Subscribe, Done string
}

// NewsletterForm takes an email; on subscribe a thank-you swaps in.
func NewsletterForm(email *ui.Signal[string], onSubscribe func(), o NewsletterFormOptions) ui.Element {
	if email == nil {
		panic("form: NewsletterForm needs an email")
	}
	needs("NewsletterForm", "onSubscribe", onSubscribe)
	def(&o.Label, "Email")
	def(&o.Placeholder, "you@example.com")
	def(&o.Subscribe, "Subscribe")
	def(&o.Done, "You're subscribed.")
	root, done := ui.Box().Style(filled), ui.NewSignal(false)
	return root.Children(func() {
		ui.Show(done, func() {
			row := ui.Box().BaseStyle(rowBase).Style(s.TextColor(s.Palette.Success), rising)
			kit.Arrive(row, kit.From{Y: 8, Fade: 1}, 0).Children(func() {
				ui.Icon(icon.Must("circle-check")).Style(small)
				ui.Text(o.Done).Style(s.FontWeight(500))
			})
		}, func() {
			line().Style(rising).Children(func() {
				edited(root, ui.TextInput(email).Placeholder(o.Placeholder).Label(o.Label).Style(share))
				b := primary(o.Subscribe).Disabled(func() bool { return !emailPattern.MatchString(email.Get()) })
				kit.OnClick(b, sound.Success, func() {
					done.Set(true)
					kit.Log("NewsletterForm", "subscribed")
					onSubscribe()
				})
			})
		})
	})
}
