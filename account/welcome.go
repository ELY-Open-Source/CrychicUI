package account

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Slide is one welcome page.
type Slide struct {
	Icon, Title, Text string
}

// WelcomeOptions word the buttons and the finished state.
type WelcomeOptions struct{ Next, Start, Skip, Done, DoneNote string }

// Welcome steps through slides, then shows done; cue Tap.
func Welcome(slides []Slide, page *ui.Signal[int], o WelcomeOptions) ui.Element {
	const bad = "account: Welcome needs slides and a page within them"
	if len(slides) == 0 || page == nil {
		panic(bad)
	}
	ui.Effect(func() {
		if at := page.Get(); at < 0 || at > len(slides) {
			panic(bad)
		}
	})
	for i, it := range slides {
		if it.Icon == "" || it.Title == "" || it.Text == "" {
			panic(fmt.Sprintf("account: Welcome slide %d %q needs an icon, title and text", i, it.Title))
		}
	}
	def(&o.Next, "Next")
	def(&o.Start, "Get started")
	def(&o.Skip, "Skip")
	def(&o.Done, "Welcome aboard")
	def(&o.DoneNote, "Your workspace is ready.")
	root := card(s.Align(s.Center), s.Gap(16), s.Padding(24, 20, 20, 20))
	return root.Children(func() {
		ui.DynamicOn(page.Get, func(at int) {
			it, ink := Slide{"party-popper", o.Done, o.DoneNote}, s.Palette.Success
			if at < len(slides) {
				it, ink = slides[at], s.Palette.Accent
			}
			face := ui.Column().BaseStyle(s.Gap(12), s.Align(s.Center)).Style(filled)
			kit.Arrive(face, kit.From{X: 24, Fade: 1}, 0).Children(func() {
				kit.Arrive(disc(18, 0.1, ink), kit.From{Scale: 0.6}, 80*time.Millisecond).Children(func() { glyph(it.Icon, 32) })
				ui.Text(it.Title).Style(size(1.15), bold, center)
				kit.Muted(it.Text).BaseStyle(s.MaxWidth(320)).Style(muted, size(0.85), center)
			})
		})
		ui.Row().BaseStyle(row, s.Gap(6)).Children(func() {
			short, long := kit.Space(2), kit.Space(6)
			for i := range slides {
				ui.Box().BaseStyle(s.Height(8)).Style(pill, s.Background(s.Palette.Border),
					ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Size: true}),
					s.When(func() bool { return i <= page.Get() }, s.Background(s.Palette.Accent)),
					s.Width(func() float32 {
						if i == page.Get() {
							return long()
						}
						return short()
					}))
			}
		})
		ui.Show(func() bool { return page.Get() < len(slides) }, func() {
			last := func() bool { return page.Get() >= len(slides)-1 }
			turn := func(to int) {
				page.Set(to)
				root.SetChanged()
				sound.Play(sound.Tap)
			}
			ui.Row().BaseStyle(row, s.Gap(8)).Style(filled).Children(func() {
				ui.Show(last, nil, func() {
					outline(o.Skip, o.Skip, "", s.Palette.TextMuted).OnClick(func() {
						turn(len(slides))
						kit.Log("Welcome", "skipped")
					})
				})
				primary(pick(last, o.Start, o.Next), pick(last, "rocket", "arrow-right")).Style(s.Grow(1)).OnClick(func() {
					turn(page.Peek() + 1)
					kit.Log("Welcome", "page", "index", page.Peek())
				})
			})
		})
	})
}
