package health

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Dose is one scheduled dose; At is its time label.
type Dose struct {
	ID, Name, Amount, At string
	Taken                bool
}

// MedicationOptions word the list; Mark takes name and time.
type MedicationOptions struct{ Title, Count, Mark, Done string }

// Medication lists doses with taken marks; cue Toggle.
func Medication(doses *ui.Signal[[]Dose], o MedicationOptions) ui.Element {
	def(&o.Title, "Medication")
	bad := fmt.Sprintf("health: Medication %q needs doses", o.Title)
	if doses == nil {
		panic(bad)
	}
	id := func(d Dose) string { return d.ID }
	now := ui.NewMemoFunc(func() []Dose {
		all := doses.Get()
		if len(all) == 0 {
			panic(bad)
		}
		keys := make([]string, len(all))
		for i, d := range all {
			if strings.TrimSpace(d.Name) == "" || strings.TrimSpace(d.At) == "" {
				panic(fmt.Sprintf("health: Medication dose %d needs a name and a time", i))
			}
			keys[i] = strconv.Quote(d.Name) + " " + strconv.Quote(d.At)
		}
		unique("Medication", keys)
		kit.Unique(all, id, fmt.Sprintf("health: Medication %q", o.Title))
		return all
	}, nil)
	def(&o.Count, "%d of %d taken")
	def(&o.Mark, "%s at %s")
	def(&o.Done, "All taken")
	taken := func() (n int) {
		for _, d := range now.Get() {
			if d.Taken {
				n++
			}
		}
		return n
	}
	root := card().Role(ui.RoleList).Label(o.Title)
	mark := func(id string) {
		i := slices.IndexFunc(doses.Peek(), func(d Dose) bool { return d.ID == id })
		all := slices.Clone(doses.Peek())
		all[i].Taken = !all[i].Taken
		doses.Set(all)
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("Medication", "marked", "dose", i, "taken", all[i].Taken)
	}
	return root.Children(func() {
		kit.CardHead("pill", o.Title, func() {
			ui.Show(func() bool { return taken() == len(now.Get()) }, func() {
				kit.Arrive(kit.Chip(o.Done, s.Palette.Success), popping, 0)
			}, func() {
				kit.Chip(func() string { return fmt.Sprintf(o.Count, taken(), len(now.Get())) }, s.Palette.Accent)
			})
		})
		ui.Column().BaseStyle(s.Gap(4), s.Padding(8)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(now.Get, id, func(id string, dose func() Dose) {
				arrive(doseRow(dose, o.Mark, func() { mark(id) }))
			})
		})
	})
}

var (
	doseBase = s.Of(across, s.Gap(12), s.Padding(8))
	doseLook = s.Of(filled, s.Background(s.Palette.Background), ui.Animate(&ui.Transition{Animation: ui.Snappy}))
	markBase = s.Of(centered, s.Size(32))
	markLook = s.Of(kept, s.Radius(999), s.Background(s.Palette.Background), s.BorderColor(s.Palette.Border),
		s.TextColor(s.Palette.AccentText), s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Checked(s.Background(s.Palette.Success), s.BorderColor(s.Palette.Success)))
)

// doseRow is a dose with its round mark.
func doseRow(dose func() Dose, name string, mark func()) ui.Element {
	taken := func() bool { return dose().Taken }
	row := ui.Box().BaseStyle(doseBase).Style(doseLook, s.Radius(kit.Radius(1)),
		s.When(taken, s.Background(s.Palette.Success.Alpha(0.06))))
	return row.Children(func() {
		tile("pill", func() s.Color {
			if taken() {
				return s.Palette.TextMuted
			}
			return s.Palette.Accent
		}, 9)
		ui.Column().BaseStyle(wordsBase).Style(flexible).Children(func() {
			ui.Text(func() string { return dose().Name }).Style(rem(0.84), bold, fullLine, s.When(taken, s.TextColor(s.Palette.TextMuted)))
			ui.Show(func() bool { return dose().Amount != "" }, func() {
				kit.Muted(func() string { return dose().Amount }).Style(rem(0.72), fullLine)
			})
		})
		ui.Box().BaseStyle(across, s.Gap(4)).Style(kept, s.TextColor(s.Palette.TextMuted)).Children(func() {
			glyph("clock", 12)
			ui.Text(func() string { return dose().At }).BaseStyle(s.MaxWidth(72)).Style(rem(0.72), kept, s.SingleLine(true))
		})
		b := kit.Press(ui.ButtonBase().BaseStyle(markBase).Style(markLook, s.BorderWidth(kit.Space(0.5)))).
			Label(func() string { return fmt.Sprintf(name, dose().Name, dose().At) }).Checked(taken)
		b.OnClick(mark).Children(func() {
			ui.Show(taken, func() { kit.Arrive(glyph("check", 16), kit.From{Scale: 0.3, Fade: 1}, 0) })
		})
	})
}
