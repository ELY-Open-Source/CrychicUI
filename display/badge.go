package display

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BadgeVariant is a Badge's semantic color.
type BadgeVariant int

// Badge variants.
const (
	BadgeNeutral BadgeVariant = iota
	BadgeAccent
	BadgeSuccess
	BadgeWarning
	BadgeDanger
)

// BadgeOptions tune a Badge.
type BadgeOptions struct {
	// Variant chooses the badge color, read once.
	Variant BadgeVariant
}

var (
	badgeBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.AlignSelf(s.Start), s.Padding(2, 8), s.Radius(999),
		s.BorderWidth(1))
	badgeLooks = [...]s.Attr{
		BadgeNeutral: s.Of(s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text), s.BorderColor(s.Palette.Border)),
		BadgeAccent:  filled(s.Palette.Accent),
		BadgeSuccess: filled(s.Palette.Success),
		BadgeWarning: filled(s.Palette.Warning),
		BadgeDanger:  filled(s.Palette.Danger),
	}
)

func filled(c s.Color) s.Attr {
	return s.Of(s.Background(c), s.TextColor(s.Palette.AccentText), s.BorderColor(c))
}

// Badge is a small semantic pill popping in.
func Badge[V ui.StringValue](text V, o BadgeOptions) ui.Element {
	if o.Variant < BadgeNeutral || o.Variant > BadgeDanger {
		panic("display: Badge variant out of range")
	}
	need(text, "Badge", "text")
	root := ui.Box().BaseStyle(badgeBase, badgeLooks[o.Variant]).Children(func() {
		ui.Text(text).Style(s.FontSize(kit.Rem(0.85)))
	})
	return kit.Arrive(root, kit.From{Scale: 0.8, Fade: 1}, 0)
}
