package marketing

import (
	"fmt"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WaitlistOptions word the signup.
type WaitlistOptions struct {
	Title, Text, Label, Join, Waiting, Place, Joined string
	// Count follows; it is how many wait already.
	Count  func() int
	Recent []display.AvatarGroupItem
}

// queue is how many wait and the visitor's place.
type queue struct{ count, place int }

// Waitlist joins an email, showing its place; cue Success.
func Waitlist(email *ui.Signal[string], place *ui.Signal[int], onJoin func(), o WaitlistOptions) ui.Element {
	def(&o.Title, "Join the waitlist")
	bad := fmt.Sprintf("marketing: Waitlist %q needs state, a count of 0 to 1e12 and a place of 0 to count+1", o.Title)
	if email == nil || place == nil {
		panic(bad)
	}
	count := orZero(o.Count)
	now := ui.NewMemo(func() queue {
		q := queue{count(), place.Get()}
		if q.count < 0 || q.count >= 1e12 || q.place < 0 || q.place > q.count+1 {
			panic(bad)
		}
		return q
	})
	need("Waitlist", o.Title, "onJoin", onJoin)
	distinct("Waitlist", o.Title, o.Recent, func(p display.AvatarGroupItem) string { return p.Name }, func(p display.AvatarGroupItem) string { return p.ID })
	def(&o.Label, "Email address")
	def(&o.Join, "Join")
	def(&o.Waiting, "%s people waiting")
	def(&o.Place, "#%s")
	def(&o.Joined, "You're in line")
	format := formatter()
	root := card(s.Gap(16), s.Padding(24, 20), s.Align(s.Center)).Role(ui.RoleGroup)
	join := func() {
		if !validEmail(email.Peek()) {
			return
		}
		place.Set(now.Get().count + 1)
		root.SetChanged()
		sound.Play(sound.Success)
		kit.Log("Waitlist", "joined", "place", place.Peek())
		onJoin()
	}
	return root.Children(func() {
		tile("hourglass", s.Palette.Accent, 11)
		say(o.Title, 1.2, bold, midText)
		if o.Text != "" {
			mute(o.Text, 0.84, midText).BaseStyle(s.MaxWidth(400))
		}
		ui.Column().BaseStyle(s.Gap(12), s.Align(s.Center)).Style(filled).Children(func() {
			ui.Show(func() bool { return now.Get().place > 0 }, func() {
				waitlistPlace(o.Joined, func() string { return fmt.Sprintf(o.Place, format(now.Get().place, 0)) })
			}, func() {
				ui.Box().BaseStyle(across, s.Wrap(true), s.Gap(8)).Style(filled).Children(func() {
					emailField(o.Label, email, func() {
						root.SetChanged()
						kit.Log("Waitlist", "edited", "runes", utf8.RuneCountInString(email.Peek()))
					}, join)
					action(o.Join, "arrow-right", true, 60).Disabled(func() bool { return !validEmail(email.Get()) }).OnClick(join)
				})
			})
		})
		ui.Box().BaseStyle(across, s.Gap(8)).Children(func() {
			if len(o.Recent) > 0 {
				display.AvatarGroup(o.Recent, display.AvatarGroupOptions{})
			}
			mute(func() string {
				n := now.Get().count
				if now.Get().place > 0 {
					n++
				}
				return fmt.Sprintf(o.Waiting, format(n, 0))
			}, 0.78, kept).ContentTransition(ui.ContentTransition{Numeric: true})
		})
	})
}

// waitlistPlace is the place won, popping in.
func waitlistPlace(joined string, place func() string) {
	box := ui.Column().BaseStyle(s.Gap(4), s.Align(s.Center), s.Padding(12, 24)).
		Style(s.Radius(kit.Radius(1.5)), s.Background(s.Palette.Success.Alpha(0.1)))
	kit.Arrive(box, kit.From{Scale: 0.9, Fade: 1}, 0).Children(func() {
		ui.Box().BaseStyle(across, s.Gap(6)).Style(s.TextColor(s.Palette.Success)).Children(func() {
			glyph("party-popper", 16)
			say(joined, 0.82, bold, kept)
		})
		kit.Numeric(place).Style(rem(2), bold, kept)
	})
}
