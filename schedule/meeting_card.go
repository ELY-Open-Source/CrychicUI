package schedule

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MeetingCardOptions are the meeting labels.
type MeetingCardOptions struct{ Join, Joined, DateFormat, People string }

var (
	joinBase   = s.Of(across, s.Justify(s.Center), s.Gap(6), s.Padding(6, 12))
	meetBase   = s.Of(across, s.Gap(12), s.Padding(12))
	peopleBase = s.Of(across, s.Gap(8), s.Padding(8, 12))
)

// MeetingCard shows a meeting with join and attendees; cue Tap.
func MeetingCard[T ui.StringValue, V ui.ListValue[display.AvatarGroupItem]](title T, when func() time.Time, attendees V,
	joined *ui.Signal[bool], o MeetingCardOptions) ui.Element {
	name, read := words(title), kit.List[display.AvatarGroupItem](attendees)
	if when == nil || read == nil || joined == nil {
		panic(fmt.Sprintf("schedule: MeetingCard %q has invalid data", ui.Untrack(name)))
	}
	people := ui.NewMemoFunc(func() []display.AvatarGroupItem {
		if name() == "" || when().IsZero() || len(read()) == 0 {
			panic(fmt.Sprintf("schedule: MeetingCard %q has invalid data", name()))
		}
		for _, person := range read() {
			if person.Name == "" {
				panic(fmt.Sprintf("schedule: MeetingCard %q has an empty attendee", name()))
			}
		}
		return read()
	}, nil)
	def(&o.Join, "Join")
	def(&o.Joined, "Joined")
	def(&o.DateFormat, "Mon, Jan 2 · 15:04")
	def(&o.People, "%d people")
	root := card()
	return root.Children(func() {
		count := func() int { return len(people.Get()) }
		ui.Box().BaseStyle(meetBase).Style(filled).Children(func() {
			tile("video", always(s.Palette.Accent))
			ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
				ui.Text(name).Style(bold, oneLine)
				meta("clock", func() string {
					count()
					return when().Format(o.DateFormat)
				})
			})
			look := s.Of(s.TextColor(s.Palette.AccentText), s.Background(s.Palette.Accent), s.Hover(s.Background(s.Palette.AccentHover)))
			b := ui.ButtonBase().BaseStyle(joinBase).Label(o.Join).Disabled(joined)
			kit.Press(b).Style(kept, look, s.Radius(kit.Radius(1)), s.When(joined, s.Background(s.Palette.Success), s.Hover(s.Background(s.Palette.Success)))).
				OnClick(func() {
					joined.Set(true)
					root.SetChanged()
					sound.Play(sound.Tap)
					kit.Log("MeetingCard", "joined", "people", len(people.Peek()))
				}).Children(func() {
				ui.DynamicOn(pick(joined.Get, "check", "video"), func(mark string) {
					kit.Arrive(glyph(mark, 14), kit.From{Scale: 0.5, Fade: 1}, 0)
				})
				ui.Text(pick(joined.Get, o.Joined, o.Join)).ContentTransition(ui.ContentTransition{}).Style(bold, kept)
			})
		})
		ui.Box().BaseStyle(peopleBase).Style(filled, s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			display.AvatarGroup(people, display.AvatarGroupOptions{Max: 4})
			kit.Muted(func() string { return fmt.Sprintf(o.People, count()) }).Style(rem(0.75), kept)
		})
	})
}
