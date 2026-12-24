package agent

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// exact is the largest count a float64 holds exactly.
const exact = 1 << 53

// TokenCountOptions tune a TokenCount.
type TokenCountOptions struct {
	Label, Left, Over string
}

// TokenCount shows tokens used of a limit; digits roll.
func TokenCount(used func() int, limit int, o TokenCountOptions) ui.Element {
	need("TokenCount", "used", used)
	now := valid(used, func(n int) bool { return n >= 0 && limit > 0 && n <= exact && limit <= exact }, func(n int) string {
		return fmt.Sprintf("agent: TokenCount needs counts from 0 to 2^53, got %d of %d", n, limit)
	})
	def(&o.Label, "Tokens")
	def(&o.Left, "%d left")
	def(&o.Over, "%d over")
	share := func() float64 { return float64(now.Get()) / float64(limit) }
	ink := meterInk(share)
	root := ui.Column().BaseStyle(s.Gap(6)).Style(filled).Role(ui.RoleMeter).Label(o.Label).
		Range(0, float64(limit), func() float64 { return float64(min(now.Get(), limit)) })
	return root.Children(func() {
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(4)).Style(filled).Children(func() {
			note(o.Label, 0.8).Style(s.Grow(1))
			typography.Number(func() float64 { return float64(now.Get()) }).Style(bold, s.TextColor(s.Palette.Text), snappy,
				s.When(func() bool { return now.Get() > limit }, s.TextColor(s.Palette.Danger)))
			note("/", 0.8)
			typography.Number(limit).Style(muted, rem(0.8))
		})
		bar(share, ui.AnimateColorTo(ink, ui.Snappy).Get)
		ui.Text(func() string {
			if n := now.Get(); n > limit {
				return fmt.Sprintf(o.Over, n-limit)
			}
			return fmt.Sprintf(o.Left, limit-now.Get())
		}).Style(rem(0.75), s.TextColor(ink)).ContentTransition(ui.ContentTransition{})
	})
}
