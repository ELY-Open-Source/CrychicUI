package schedule

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AvailabilityCell is one cell, free or busy.
type AvailabilityCell struct {
	ID   string
	Free bool
}

// AvailabilityOptions word the grid; cells run day by day.
type AvailabilityOptions struct {
	Free, Busy, Mine string
	// Days and Hours follow; both nil leave the grid unheaded.
	Days, Hours func() []string
}

var (
	hoursBase = s.Of(s.Width(44), s.Gap(4), s.Padding(24, 0, 0, 0))
	freeLook  = s.Of(s.Background(s.Palette.Success.Alpha(0.12)), s.Hover(s.Background(s.Palette.Success.Alpha(0.24))),
		s.Checked(s.Background(s.Palette.Accent)))
	busyLook = s.Background(s.Palette.SurfaceHover)
)

// namedCell is a cell and its label.
type namedCell struct {
	AvailabilityCell
	label string
}

// availability is checked cells in the grid's order.
type availability struct {
	days, hours []string
	cells       []namedCell
}

func (a availability) cols() int {
	if len(a.days) > 0 {
		return len(a.days)
	}
	return 7
}

// Availability picks free cells' IDs, not busy ones; cue Toggle.
func Availability[V ui.ListValue[AvailabilityCell]](cells V, selected *ui.Signal[[]string], o AvailabilityOptions) ui.Element {
	read := kit.List[AvailabilityCell](cells)
	if read == nil || selected == nil {
		panic("schedule: Availability needs cells and selection")
	}
	def(&o.Free, "Free")
	def(&o.Busy, "Busy")
	def(&o.Mine, "Your pick")
	if o.Days == nil {
		o.Days = always[[]string](nil)
	}
	if o.Hours == nil {
		o.Hours = always[[]string](nil)
	}
	now := ui.NewMemoFunc(func() availability { return available(read(), selected.Get(), o) }, nil)
	id := func(v namedCell) string { return v.ID }
	at := func(id string) int {
		return slices.IndexFunc(now.Peek().cells, func(v namedCell) bool { return v.ID == id })
	}
	root := ui.Column().BaseStyle(s.Gap(8)).Style(filled).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4)).Style(filled).Children(func() {
			headed := func() bool { return len(now.Get().days) > 0 }
			ui.Show(headed, func() {
				ui.Column().BaseStyle(hoursBase).Style(kept).Children(func() {
					ui.For(func() []string { return now.Get().hours }, func(v string) string { return v }, func(hour string) {
						ui.Box().BaseStyle(centered, s.Height(28)).Children(func() { kit.Muted(hour).Style(rem(0.65)) })
					})
				})
			})
			ui.Box().BaseStyle(s.Gap(4)).Style(flexible, s.Columns(func() s.TrackList { return s.Repeat(now.Get().cols(), s.Fr(1)) })).Children(func() {
				ui.For(func() []string { return now.Get().days }, func(v string) string { return v }, func(day string) {
					ui.Box().BaseStyle(centered, s.Height(20)).Children(func() { ui.Text(day).Style(rem(0.7), bold) })
				})
				arrive := wave()
				rows(func() []namedCell { return now.Get().cells }, id, func(id string, cell func() namedCell) {
					b := availCell(cell, func() bool { return slices.Contains(selected.Get(), id) }).OnClick(func() {
						on := toggle(selected, id)
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("Availability", "toggled", "index", at(id), "selected", on)
					})
					arrive(b, at(id)/now.Peek().cols())
				})
			})
		})
		ui.Row().Style(s.Gap(kit.Space(3))).Children(func() {
			for _, item := range []struct {
				name string
				ink  s.Color
			}{{o.Free, s.Palette.Success.Alpha(0.35)}, {o.Busy, s.Palette.Border}, {o.Mine, s.Palette.Accent}} {
				ui.Row().Style(s.Gap(kit.Space(1))).Children(func() {
					ui.Box().BaseStyle(s.Size(10)).Style(s.Radius(kit.Space(0.5)), s.Background(item.ink))
					kit.Muted(item.name).Style(rem(0.7), kept)
				})
			}
		})
	})
}

// available checks the cells and orders them by row.
func available(cells []AvailabilityCell, chosen []string, o AvailabilityOptions) availability {
	id := func(v AvailabilityCell) string { return v.ID }
	if len(cells) == 0 {
		panic("schedule: Availability needs cells and selection")
	}
	out := availability{days: o.Days(), hours: o.Hours()}
	if len(out.days) > 0 && len(out.days)*len(out.hours) != len(cells) {
		panic(fmt.Sprintf("schedule: Availability has %d cells for %d days and %d hours", len(cells), len(out.days), len(out.hours)))
	}
	seen := map[string]bool{}
	for _, name := range slices.Concat(out.days, out.hours) {
		if name == "" || seen[name] {
			panic(fmt.Sprintf("schedule: Availability heading %q is empty or repeated", name))
		}
		seen[name] = true
	}
	kit.Unique(cells, id, "schedule: Availability")
	subset("schedule: Availability needs cells and selection", cells, id, chosen)
	for k, cell := range cells {
		label := o.Busy
		if cell.Free {
			label = o.Free
		}
		if cols := len(out.days); cols > 0 {
			day, hour := k%cols, k/cols
			cell, label = cells[day*len(out.hours)+hour], out.days[day]+" "+out.hours[hour]
		}
		out.cells = append(out.cells, namedCell{cell, label})
	}
	return out
}

// availCell is a cell, checked while picked.
func availCell(cell func() namedCell, on func() bool) ui.Element {
	free := func() bool { return cell().Free }
	b := ui.ButtonBase().BaseStyle(centered, s.Height(28)).Label(func() string { return cell().label }).Checked(on).
		Disabled(func() bool { return !free() })
	return kit.Press(b).Style(s.Radius(kit.Space(1)), s.TextColor(s.Palette.AccentText), s.Dynamic(func() s.Attr {
		if free() {
			return freeLook
		}
		return busyLook
	})).Children(func() { check(on, "check", 14) })
}
