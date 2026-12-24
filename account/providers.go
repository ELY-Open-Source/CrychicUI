package account

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProvidersOptions word the buttons; Continue takes the provider.
type ProvidersOptions struct{ Continue string }

// Providers chooses a sign-in provider; cue Tap.
func Providers[V ui.ListValue[string]](providers V, chosen *ui.Signal[string], onChoose func(provider string), o ProvidersOptions) ui.Element {
	const bad = "account: Providers needs providers and selection"
	read := kit.List[string](providers)
	if read == nil || chosen == nil {
		panic(bad)
	}
	needs("Providers", "onChoose", onChoose)
	def(&o.Continue, "Continue with %s")
	all := listed("Providers", read, same, func(list []string) {
		if len(list) == 0 {
			panic(bad)
		}
	})
	root := ui.Column().BaseStyle(s.Gap(8)).Style(filled).Role(ui.RoleGroup)
	return root.Children(func() {
		stagger := kit.Stagger()
		ui.For(all.all, same, func(provider string) {
			b := stagger(providerButton(provider, o.Continue, func() bool { return chosen.Get() == provider }))
			kit.OnClick(b, sound.Tap, func() {
				if chosen.Peek() != provider {
					chosen.Set(provider)
					root.SetChanged()
				}
				kit.Log("Providers", "selected", "index", slices.Index(all.all.Peek(), provider))
				onChoose(provider)
			})
		})
	})
}

// providerButton is a full-width provider row with a letter tile.
func providerButton(provider, format string, on func() bool) ui.Element {
	inks := []s.Color{s.Palette.Accent, s.Palette.Danger, s.Palette.Success, s.Palette.Warning}
	sum := 0
	for _, r := range provider {
		sum += int(r)
	}
	ink := inks[sum%len(inks)]
	b := kit.Press(ui.ButtonBase().BaseStyle(row, s.Gap(10), s.Padding(8, 12)).Label(provider).Checked(on).
		Style(filled, rounded(1), plain, edged, s.Checked(s.Background(s.Palette.Accent.Alpha(0.08)))))
	return b.Children(func() {
		disc(6, 0.14, ink).Children(func() {
			ui.Text(strings.ToUpper(string([]rune(provider)[:1]))).Style(size(0.75), bold, kept)
		})
		ui.Text(fmt.Sprintf(format, provider)).Style(size(0.85), bold, s.Grow(1), single)
		ui.Show(on, func() {
			kit.Arrive(glyph("check", 16).Style(s.TextColor(s.Palette.Accent)), kit.From{Scale: 0.4, Fade: 1}, 0)
		})
	})
}
