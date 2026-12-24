package mail

import (
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AutoReply is one automatic reply configuration.
type AutoReply struct {
	Enabled    bool
	Start, End time.Time
	Message    string
}

// OutOfOfficeOptions word the switch, fields and status line.
type OutOfOfficeOptions struct{ Enabled, Start, End, Message, Range, Off, DateFormat string }

var (
	awayLook = s.Of(filled, kept, s.Background(s.Palette.Background), s.Hover(s.Background(s.Palette.SurfaceHover.Alpha(0.6))))
	half     = s.Of(s.Grow(1), s.Basis(0), s.MinWidth(0))
)

// OutOfOffice edits automatic reply dates and message; cue Toggle.
func OutOfOffice(value *ui.Signal[AutoReply], o OutOfOfficeOptions) ui.Element {
	const want = "mail: OutOfOffice needs a valid range"
	if value == nil {
		panic(want)
	}
	def(&o.Enabled, "Out of office")
	def(&o.Start, "Start")
	def(&o.End, "End")
	def(&o.Message, "Message")
	def(&o.Range, "Replying %s – %s")
	def(&o.Off, "Automatic replies are off")
	def(&o.DateFormat, "Jan 2")
	now := ui.NewMemo(func() AutoReply {
		v := value.Get()
		if v.Start.IsZero() || v.End.IsZero() || v.End.Before(v.Start) {
			panic(want)
		}
		return v
	})
	enabled := func() bool { return now.Get().Enabled }
	root := card()
	fields := awayFields(root, value, o)
	return root.Children(func() {
		head := kit.Press(ui.ButtonBase().BaseStyle(s.Padding(12)).Style(awayLook).Label(o.Enabled).Checked(enabled).Group())
		head.OnClick(func() {
			v := value.Peek()
			v.Enabled = !v.Enabled
			value.Set(v)
			root.SetChanged()
			sound.Play(sound.Toggle)
			kit.Log("OutOfOffice", "toggled", "enabled", v.Enabled)
		}).Children(func() {
			bar(s.Gap(10)).Style(filled).Children(func() {
				tile("plane-takeoff", pick(enabled, s.Palette.Warning, s.Palette.TextMuted))
				ui.Column().BaseStyle(s.Gap(2)).Style(rest).Children(func() {
					text(o.Enabled, 0.9, bold, cut)
					quiet(func() string {
						v := now.Get()
						if !v.Enabled {
							return o.Off
						}
						return fmt.Sprintf(o.Range, v.Start.Format(o.DateFormat), v.End.Format(o.DateFormat))
					}, 0.75, line).ContentTransition(ui.ContentTransition{})
				})
				track(ui.Box().BaseStyle(s.Size(36, 20)).Style(kept, pill, eased), enabled, s.GroupHover)
			})
		})
		layout.Collapse(enabled, fields)
	})
}

// awayFields makes the dates and message, folded away while off.
func awayFields(root ui.Element, value *ui.Signal[AutoReply], o OutOfOfficeOptions) func() {
	start, _ := part(value, func(v *AutoReply) *time.Time { return &v.Start })
	end, _ := part(value, func(v *AutoReply) *time.Time { return &v.End })
	message, save := part(value, func(v *AutoReply) *string { return &v.Message })
	// The date just picked moves the other one along.
	dated := func(picked *ui.Signal[time.Time]) func() {
		return func() {
			v := value.Peek()
			v.Start, v.End = start.Peek(), end.Peek()
			if v.End.Before(v.Start) {
				v.Start, v.End = picked.Peek(), picked.Peek()
			}
			value.Set(v)
			root.SetChanged()
			start.Set(value.Peek().Start)
			end.Set(value.Peek().End)
			sound.Play(sound.Select)
			kit.Log("OutOfOffice", "dates")
		}
	}
	return func() {
		ui.Column().BaseStyle(s.Gap(10), s.Padding(12)).Style(filled, above).Children(func() {
			bar(s.Gap(8)).Style(filled).Children(func() {
				ui.DateInput(start).Label(o.Start).Style(half).OnChange(dated(start))
				glyph("arrow-right", 14).Style(muted)
				ui.DateInput(end).Label(o.End).Style(half).OnChange(dated(end))
			})
			ui.TextArea(message).Lines(3, 6).Placeholder(o.Message).OnChange(func() {
				save(func() { root.SetChanged() })
				sound.Play(sound.Tick)
				kit.Log("OutOfOffice", "edited", "runes", utf8.RuneCountInString(value.Peek().Message))
			}).Label(o.Message).Style(s.FontSize(kit.Rem(0.85)), filled)
		})
	}
}
