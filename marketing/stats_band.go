package marketing

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Stat is one big number; Decimals sets its places.
type Stat struct {
	ID                    string
	Value                 float64
	Decimals              int
	Prefix, Suffix, Label string
}

// StatsBandOptions word the band.
type StatsBandOptions struct{ Title string }

// StatsBand shows big numbers that count up on arrival.
func StatsBand(stats []Stat, o StatsBandOptions) ui.Element {
	if len(stats) == 0 || len(stats) > 6 {
		panic(fmt.Sprintf("marketing: StatsBand %q needs 1 to 6 stats", o.Title))
	}
	for _, st := range stats {
		if !(math.Abs(st.Value) <= 1e15) || st.Decimals < 0 || st.Decimals > 3 {
			panic(fmt.Sprintf("marketing: StatsBand stat %q needs a value within 1e15 and 0 to 3 places", st.Label))
		}
	}
	distinct("StatsBand", o.Title, stats, func(st Stat) string { return st.Label }, func(st Stat) string { return st.ID })
	format := formatter()
	root := card(s.Gap(16), s.Padding(24, 16)).Style(s.Background(mixed(s.Palette.Background, s.Palette.Accent, 0.05))).Role(ui.RoleGroup)
	return root.Children(func() {
		if o.Title != "" {
			say(o.Title, 1.1, bold, midText)
		}
		ui.Box().BaseStyle(wrapping, s.Gap(16), s.Justify(s.Center)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			for i, st := range stats {
				k := ui.Keyframes([]ui.Keyframe{{}, {At: 1200 * time.Millisecond, Value: 1, Ease: ui.EaseOut}},
					ui.KeyframeOptions{Delay: time.Duration(i) * 120 * time.Millisecond})
				cell := ui.Column().BaseStyle(s.Gap(4), s.Align(s.Center)).Style(flexible, s.Basis(kit.Space(28)))
				arrive(cell).Children(func() {
					kit.Numeric(func() string {
						shown := st.Value
						if at := k.Get(); at < 1 {
							shown *= float64(at)
						}
						return st.Prefix + format(shown, st.Decimals) + st.Suffix
					}).Style(rem(1.9), bold, accented, midText, s.MinWidth(0), line)
					mute(st.Label, 0.8, midText)
				})
			}
		})
	})
}
