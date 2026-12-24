package code

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UnixTimeOptions are the copy knobs of UnixTime.
type UnixTimeOptions struct {
	Epoch, Date, BadNumber, BadDate, Now string
	// FormatLong words the date; FormatSince its distance from now.
	FormatLong  func(t time.Time) string
	FormatSince func(now, at time.Time) string
}

var (
	unixFields = s.Of(flush, s.Gap(12))
	unixDate   = s.Of(across, s.Gap(8), s.Padding(8))
)

// UnixTime converts between an epoch and a date; cue Tick.
func UnixTime(label string, epoch *ui.Signal[int64], o UnixTimeOptions) ui.Element {
	const layout = "2006-01-02 15:04:05"
	if label == "" || epoch == nil {
		panic(fmt.Sprintf("code: UnixTime %q needs a label and a bound epoch", label))
	}
	def(&o.Epoch, "Unix seconds")
	def(&o.Date, "Date (UTC)")
	def(&o.BadNumber, "not a whole number")
	def(&o.BadDate, "use "+layout)
	def(&o.Now, "Now")
	if o.FormatLong == nil {
		o.FormatLong = func(t time.Time) string { return t.Format("Monday, 2 January 2006") }
	}
	if o.FormatSince == nil {
		o.FormatSince = sinceText
	}
	c := ui.Current()
	last := epoch.Peek()
	number, date, bad := ui.NewSignal(strconv.FormatInt(last, 10)), ui.NewSignal(timeUnix(last, layout)), ui.NewSignal("")
	show := func(v int64) {
		number.Set(strconv.FormatInt(v, 10))
		date.Set(timeUnix(v, layout))
		bad.Set("")
	}
	// Only the app's own change rewrites the fields.
	ui.Watch(epoch.Get, func(v, _ int64) {
		if v != last {
			last = v
			show(v)
		}
	})
	root := kit.Card().Style(fill).Role(ui.RoleGroup).Label(label)
	set := func(v int64, event string) {
		last = v
		epoch.Set(v)
		bad.Set("")
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("UnixTime", event)
	}
	wrong := func(text string) {
		bad.Set(text)
		root.SetChanged()
	}
	field := func(name string, value *ui.Signal[string], change func(text string)) {
		ui.Column().Style(grows).Children(func() {
			captioned(name, func() {
				ui.TextInput(value).Label(name).Style(mono, fill).OnChange(func() { change(strings.TrimSpace(value.Peek())) })
			})
		})
	}
	return root.Children(func() {
		kit.CardHead("clock", label, func() {
			action(o.Now, "timer", quiet, func() {
				v := c.Now().Unix()
				show(v)
				set(v, "now")
			})
		})
		ui.Column().BaseStyle(toolBody).Style(fill).Children(func() {
			ui.Row().BaseStyle(unixFields).Style(fill).Children(func() {
				field(o.Epoch, number, func(text string) {
					v, err := strconv.ParseInt(text, 10, 64)
					if err != nil {
						wrong(o.BadNumber)
						return
					}
					date.Set(timeUnix(v, layout))
					set(v, "epoch")
				})
				field(o.Date, date, func(text string) {
					v, err := parseTime(layout, text)
					if err != nil {
						wrong(o.BadDate)
						return
					}
					number.Set(strconv.FormatInt(v, 10))
					set(v, "date")
				})
			})
			ui.Show(func() bool { return bad.Get() != "" }, func() {
				ui.Row().BaseStyle(sideFace).Style(kit.Enter).Children(func() {
					ui.Icon(iconXCircle).Style(square(14), s.TextColor(s.Palette.Danger))
					ui.Text(held(bad)).Style(s.TextColor(s.Palette.Danger), font(0.8))
				})
			}, func() {
				at := func() time.Time { return time.Unix(epoch.Get(), 0).UTC() }
				ui.Row().BaseStyle(unixDate).Style(fill, rounded(), s.Background(s.Palette.Surface)).Children(func() {
					ui.Icon(svg("calendar")).Style(square(14), s.TextColor(s.Palette.Accent))
					ui.Text(func() string { return o.FormatLong(at()) }).Style(grows, single, font(0.85)).ContentTransition(cross)
					kit.Muted(func() string { return o.FormatSince(c.Now(), at()) }).Style(fixed, font(0.8))
				})
			})
		})
	})
}

// sinceText words at from now: calendar years, else age.
func sinceText(now, at time.Time) string {
	lo, hi, ahead := at, now, at.After(now)
	if ahead {
		lo, hi = now, at
	}
	text := ""
	if y := hi.Year() - lo.Year(); y > 0 {
		if hi.AddDate(-y, 0, 0).Before(lo) {
			y--
		}
		if y > 0 {
			text = strconv.Itoa(y) + "y"
		}
	}
	if text == "" {
		d := hi.Sub(lo)
		if d < time.Minute {
			return "now"
		}
		text = age(d)
	}
	if ahead {
		return "in " + text
	}
	return text + " ago"
}

// timeUnix formats epoch seconds in UTC.
func timeUnix(epoch int64, layout string) string {
	return time.Unix(epoch, 0).UTC().Format(layout)
}

// parseTime parses a UTC date to epoch seconds.
func parseTime(layout, s string) (int64, error) {
	tm, err := time.ParseInLocation(layout, s, time.UTC)
	if err != nil {
		return 0, err
	}
	return tm.Unix(), nil
}
