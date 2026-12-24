package desktop

import (
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DesktopNote is one notification.
type DesktopNote struct {
	ID, App, Icon, Title, Text string
	Time                       time.Time
}

func noteID(n DesktopNote) string { return n.ID }

// NotificationCenterOptions word the panel; Time is a layout.
type NotificationCenterOptions struct{ Title, Clear, Empty, Time string }

var (
	centerBase = s.Of(s.Gap(12), s.Padding(12))
	clearBase  = s.Of(middle, s.Padding(4, 10))
	noteBase   = s.Of(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(10), s.Padding(12))
)

// NotificationCenter lists notifications by app; clear cues Delete.
func NotificationCenter[V ui.ListValue[DesktopNote]](notes V, onClear func(), o NotificationCenterOptions) ui.Element {
	def(&o.Title, "Notifications")
	def(&o.Clear, "Clear all")
	def(&o.Empty, "No notifications")
	def(&o.Time, "15:04")
	needs("NotificationCenter", "onClear", onClear)
	read := listed("NotificationCenter", "notes", notes, func(all []DesktopNote) {
		for _, n := range all {
			if blank(n.App) || n.Icon == "" || blank(n.Title) {
				panic(fmt.Sprintf("desktop: NotificationCenter note %q needs an app, an icon and a title", n.ID))
			}
		}
		unique("NotificationCenter", column(all, noteID))
	})
	none := func() bool { return len(read()) == 0 }
	root := ui.Column().BaseStyle(centerBase).Style(filled, rounded(2), bar, edged).Role(ui.RoleGroup)
	kit.Arrive(root, kit.From{X: 16, Fade: 1}, 0)
	return root.Children(func() {
		ui.Row().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			ui.Text(o.Title).Style(rem(0.95), bold, restLine)
			clear := kit.Press(ui.ButtonBase().BaseStyle(clearBase).Label(o.Clear).
				Style(kept, pill, surfaces(s.Palette.Background, s.Palette.Border)).Disabled(none))
			clear.OnClick(func() {
				sound.Play(sound.Delete)
				kit.Log("NotificationCenter", "cleared", "count", len(ui.Untrack(read)))
				onClear()
			}).Children(func() {
				ui.Text(o.Clear).BaseStyle(s.MaxWidth(120)).Style(rem(0.72), bold, hugging)
			})
		})
		ui.Show(none, func() { empty("bell-off", o.Empty) }, func() { noteGroups(read, o.Time) })
	})
}

// noteGroups lists each app's notes under its name.
func noteGroups(read func() []DesktopNote, layout string) {
	ui.Column().BaseStyle(s.Gap(12)).Style(filled).Children(func() {
		stagger := kit.Stagger()
		ui.For(func() (apps []string) {
			for _, n := range read() {
				if !slices.Contains(apps, n.App) {
					apps = append(apps, n.App)
				}
			}
			return apps
		}, same, func(app string) {
			var last []DesktopNote // for a group on its way out
			mine := ui.NewMemoFunc(func() []DesktopNote {
				var now []DesktopNote
				for _, n := range read() {
					if n.App == app {
						now = append(now, n)
					}
				}
				if len(now) > 0 {
					last = now
				}
				return last
			}, nil)
			stagger(ui.Column().BaseStyle(s.Gap(6)).Style(filled)).Children(func() {
				ui.Row().BaseStyle(across, s.Gap(6), s.Padding(0, 4)).Style(filled).Children(func() {
					glyph(func() string { return mine.Get()[0].Icon }, 14).Style(muted)
					kit.Muted(app).Style(rem(0.72), bold, restLine)
					kit.Chip(func() string { return strconv.Itoa(len(mine.Get())) }, s.Palette.TextMuted)
				})
				each(mine.Get, noteID, func(_ string, note func() DesktopNote) { noteCard(note, layout) })
			})
		})
	})
}

func noteCard(note func() DesktopNote, layout string) {
	ui.Box().BaseStyle(noteBase).Style(filled, rounded(1.5), paper, faint).Children(func() {
		tile(func() string { return note().Icon }, s.Palette.Accent, 8)
		ui.Column().BaseStyle(s.Gap(2)).Style(rest).Children(func() {
			ui.Row().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
				ui.Text(func() string { return note().Title }).Style(rem(0.82), bold, restLine)
				kit.Muted(func() string { return note().Time.Format(layout) }).BaseStyle(s.MaxWidth(80)).Style(rem(0.68), hugging).
					Hidden(func() bool { return note().Time.IsZero() })
			})
			kit.Muted(func() string { return note().Text }).Style(rem(0.76), filled, s.MaxLines(2)).
				Hidden(func() bool { return note().Text == "" })
		})
	})
}
