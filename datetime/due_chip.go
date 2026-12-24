package datetime

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DueChipOptions tune a DueChip.
type DueChipOptions struct {
	// Soon is the days ahead that warn; 2 when zero.
	Soon int
}

var (
	chipBase = s.Of(line, s.Gap(6), s.Padding(2, 10))
	chipLook = s.Of(start, pill, smooth, s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.TextColor(s.Palette.Text))
)

// DueChip shows a due date tinted by its nearness.
func DueChip(due func() time.Time, o DueChipOptions) ui.Element {
	bad := fmt.Sprintf("datetime: DueChip needs a due date and Soon >= 0, not %d", o.Soon)
	if due == nil || o.Soon < 0 {
		panic(bad)
	}
	if o.Soon == 0 {
		o.Soon = 2
	}
	where, left := regional(), daysTo(due, bad)
	text := func() string { return where().write(due(), "MMMd") }
	near := func(col s.Color) s.Attr {
		return s.Of(s.Background(col), s.BorderColor(col), s.TextColor(s.Palette.AccentText))
	}
	return ui.Row().BaseStyle(chipBase).Style(chipLook, s.When(func() bool { return left() <= o.Soon }, near(s.Palette.Warning)),
		s.When(func() bool { return left() < 0 }, near(s.Palette.Danger))).Role(ui.RoleText).Label(text).Children(func() {
		ui.Icon(icon.Must("calendar")).Style(small)
		ui.Text(text).Style(s.FontSize(kit.Rem(0.85)))
	})
}
