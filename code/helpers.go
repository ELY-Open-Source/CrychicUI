// Package code holds code viewing and tooling components.
package code

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	// An element keeps one Animate.
	snappy = ui.Animate(&ui.Transition{Animation: ui.Snappy})
	bouncy = ui.Animate(&ui.Transition{Animation: ui.Bouncy})

	// BaseStyle replaces a base's own row, so it is restated.
	across = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	flush  = s.Of(s.Direction(s.Horizontal), s.Align(s.Stretch))
	down   = s.Of(s.Direction(s.Vertical), s.Align(s.Stretch))
	middle = s.Of(across, s.Justify(s.Center), s.NoShrink(true))

	fill   = s.Width(s.Fill)
	grows  = s.Of(s.Grow(1), s.MinWidth(0))
	fixed  = s.NoShrink(true)
	mono   = s.Font("monospace")
	bold   = s.FontWeight(s.Bold)
	single = s.SingleLine(true)
	pill   = s.Radius(999)
	muted  = s.TextColor(s.Palette.TextMuted)
	framed = s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	under  = s.Of(s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	clip   = s.Overflow(s.Clip)
)

// def fills an empty string with its default.
func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func unit(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

// finite reports whether v is a usable size.
func finite(v float32) bool { return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) }

// size checks a fixed size; zero follows units of spacing.
func size(component string, v, units float32) func() float32 {
	if v < 0 || !finite(v) {
		panic(fmt.Sprintf("code: %s sizes must be finite and not negative", component))
	}
	if v == 0 {
		return kit.Space(units)
	}
	return func() float32 { return v }
}

// font follows n times the theme's font size.
func font(n float32) s.Attr { return s.FontSize(kit.Rem(n)) }

// rounded follows the theme's corner radius.
func rounded() s.Attr { return s.Radius(kit.Radius(1)) }

// square is a w by w box of fixed size.
func square(w float32) s.Attr { return s.Of(s.Size(w, s.Px(w)), fixed) }

// linesOf splits code into lines, keeping blanks.
func linesOf(code string) []string {
	lines := strings.Split(code, "\n")
	if n := len(lines); n > 1 && lines[n-1] == "" {
		lines = lines[:n-1]
	}
	return lines
}

func untab(s string) string { return strings.ReplaceAll(s, "\t", "    ") }

// edited reports a field edit of a tool; cue Tick.
func edited(root ui.Element, component string) {
	root.SetChanged()
	sound.Play(sound.Tick)
	kit.Log(component, "edited")
}

func age(d time.Duration) string {
	switch {
	case d < time.Minute:
		return "now"
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	case d < 30*24*time.Hour:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	case d < 365*24*time.Hour:
		return fmt.Sprintf("%dmo", max(1, int(d.Hours()/24/30.44)))
	default:
		return fmt.Sprintf("%dy", int(d.Hours()/(24*365)))
	}
}

// took formats a run time as 45s or 1m 12s.
func took(d time.Duration) string {
	switch {
	case d < 10*time.Second:
		return strconv.FormatFloat(d.Seconds(), 'f', 1, 64) + "s"
	case d < time.Minute:
		return strconv.Itoa(int(d.Seconds())) + "s"
	}
	return fmt.Sprintf("%dm %ds", int(d.Minutes()), int(d.Seconds())%60)
}

// compact formats a count like 1.2k.
func compact(n int) string {
	switch {
	case n < 1000:
		return fmt.Sprintf("%d", n)
	case n < 1000000:
		return fmt.Sprintf("%.1fk", float64(n)/1000)
	default:
		return fmt.Sprintf("%.1fM", float64(n)/1000000)
	}
}
