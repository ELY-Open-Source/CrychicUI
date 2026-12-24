package datetime

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// instant is a moment, whatever its zone.
type instant struct {
	sec  int64
	nano int
}

func instantOf(t time.Time) instant { return instant{t.Unix(), t.Nanosecond()} }

var (
	slotRow  = s.Of(side, s.Wrap(true), s.Gap(8))
	slotBase = s.Of(line, s.Padding(6, 12))
	slotLook = s.Of(rigid, s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.TextColor(s.Palette.Text), hovered, s.Checked(chosen, s.BorderColor(s.Palette.Accent)))
)

// TimeSlots picks one of a day's slots; taken ones dim.
func TimeSlots[S, T ui.ListValue[time.Time]](label string, slots S, taken T, selected *ui.Signal[time.Time]) ui.Element {
	const bad = "datetime: TimeSlots needs a label, slots and a selection"
	all, gone := kit.List[time.Time](slots), kit.List[time.Time](taken)
	if label == "" || all == nil || selected == nil {
		panic(bad)
	}
	if gone == nil {
		panic(fmt.Sprintf("datetime: TimeSlots %q requires non-nil taken", label))
	}
	list := ui.NewMemoFunc(func() []time.Time {
		now := all()
		if len(now) == 0 {
			panic(bad)
		}
		for i, at := range now {
			if slices.ContainsFunc(now[:i], at.Equal) {
				panic(fmt.Sprintf("datetime: TimeSlots slot %d repeats an earlier one", i))
			}
		}
		return now
	}, nil)
	// Not an Effect: fixed slots give it nothing to follow.
	held := ui.NewMemoFunc(func() []time.Time {
		now := gone()
		for i, at := range now {
			if !slices.ContainsFunc(list.Get(), at.Equal) {
				panic(fmt.Sprintf("datetime: TimeSlots taken %d is not a slot", i))
			}
		}
		return now
	}, nil)
	busy := func(at time.Time) bool { return slices.ContainsFunc(held.Get(), at.Equal) }
	always(func() bool {
		at := selected.Get()
		return at.IsZero() || slices.ContainsFunc(list.Get(), at.Equal) && !busy(at)
	}, says("datetime: TimeSlots selection must be a free slot"))
	where := regional()
	picked, sync := mirror(func() instant { return instantOf(selected.Get()) })
	var root ui.Element
	root = ui.RadioGroup(func() {
		ui.For(list, instantOf, func(at time.Time) {
			name := func() string { return where().write(at, "jm") }
			off := func() bool { return busy(at) }
			b := ui.RadioBase(picked, instantOf(at)).Label(name).Disabled(off).BaseStyle(slotBase)
			kit.Press(b).Style(slotLook, s.Radius(kit.Radius(1)), s.When(off, s.Hover(s.Background(s.Palette.Background)))).
				Children(func() { kit.Numeric(name).Style(s.Strikethrough(off)) })
			kit.OnChange(b, sound.Select).OnChange(func() {
				set(root, selected, at)
				sync()
				kit.Log("TimeSlots", "picked", "index", slices.IndexFunc(list.Peek(), at.Equal))
			})
		})
	}).Label(label).BaseStyle(slotRow)
	return root
}
