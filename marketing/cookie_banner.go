package marketing

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Consent is a cookie choice; it counts once Decided.
type Consent struct{ Decided, Analytics, Marketing bool }

// CookieBannerOptions word the banner; Open holds the settings state.
type CookieBannerOptions struct {
	Open                                        *ui.Signal[bool]
	Text, Accept, Settings, Save, Saved, Change string
	Necessary, Analytics, Marketing, Always     string
}

var consentBase = s.Of(across, s.Gap(12), s.Padding(8, 10))

// CookieBanner asks for cookie consent; cue Tap.
func CookieBanner(consent *ui.Signal[Consent], o CookieBannerOptions) ui.Element {
	def(&o.Text, "We use cookies to keep you signed in and, with your consent, to measure and improve the site.")
	def(&o.Accept, "Accept all")
	def(&o.Settings, "Settings")
	def(&o.Save, "Save choices")
	def(&o.Saved, "Cookie choices saved")
	def(&o.Change, "Change")
	def(&o.Necessary, "Necessary")
	def(&o.Analytics, "Analytics")
	def(&o.Marketing, "Marketing")
	def(&o.Always, "Always on")
	if consent == nil {
		panic("marketing: CookieBanner needs a consent")
	}
	if o.Open == nil {
		o.Open = ui.NewSignal(false)
	}
	root := card(s.Gap(12), s.Padding(16)).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Show(func() bool { return consent.Get().Decided }, func() { cookiesSaved(root, consent, o) }, func() { cookiesAsked(root, consent, o) })
	})
}

// cookiesSaved confirms the choice and offers to change it.
func cookiesSaved(root ui.Element, consent *ui.Signal[Consent], o CookieBannerOptions) {
	kit.Arrive(ui.Box().BaseStyle(across, s.Gap(10)).Style(filled), noted, 0).Children(func() {
		glyph("shield-check", 18).Style(s.TextColor(s.Palette.Success))
		say(o.Saved, 0.84, bold, flexible)
		kit.OnClick(action(o.Change, "", false, 40), sound.Tap, func() {
			now := consent.Peek()
			now.Decided = false
			o.Open.Set(true)
			consent.Set(now)
			root.SetChanged()
			kit.Log("CookieBanner", "reopened")
		})
	})
}

// cookiesAsked is the question, its settings and actions.
func cookiesAsked(root ui.Element, consent *ui.Signal[Consent], o CookieBannerOptions) {
	decide := func(analytics, marketing bool, how string) {
		o.Open.Set(false)
		consent.Set(Consent{Decided: true, Analytics: analytics, Marketing: marketing})
		root.SetChanged()
		kit.Log("CookieBanner", how, "analytics", analytics, "marketing", marketing)
	}
	ui.Box().BaseStyle(across, s.Gap(12)).Style(filled).Children(func() {
		tile("cookie", s.Palette.Accent, 10)
		mute(o.Text, 0.82, flexible)
	})
	layout.Collapse(o.Open, func() {
		ui.Column().BaseStyle(s.Gap(4), s.Padding(4, 0)).Style(filled).Children(func() {
			for i, name := range [3]string{o.Necessary, o.Analytics, o.Marketing} {
				consentRow(root, consent, i, name, o.Always)
			}
		})
	})
	ui.Box().BaseStyle(wrapping, s.Gap(8), s.Justify(s.End)).Style(filled).Children(func() {
		ui.Show(o.Open, func() {
			kit.OnClick(action(o.Save, "", false, 60), sound.Tap, func() {
				decide(consent.Peek().Analytics, consent.Peek().Marketing, "saved")
			})
		}, func() {
			kit.OnClick(action(o.Settings, "settings-2", false, 60), sound.Tap, func() {
				o.Open.Set(true)
				root.SetChanged()
				kit.Log("CookieBanner", "settings")
			})
		})
		kit.OnClick(action(o.Accept, "", true, 60), sound.Tap, func() { decide(true, true, "accepted") })
	})
}

// consentRow switches one kind; the first is always on.
func consentRow(root ui.Element, consent *ui.Signal[Consent], i int, name, always string) {
	flag := func(c *Consent) *bool {
		if i == 1 {
			return &c.Analytics
		}
		return &c.Marketing
	}
	on := func() bool {
		now := consent.Get()
		return i == 0 || *flag(&now)
	}
	b := ui.ButtonBase().BaseStyle(consentBase).Style(filled, s.Radius(kit.Radius(1)), snappy, s.Hover(s.Background(s.Palette.SurfaceHover))).
		Label(name).Checked(on).Disabled(i == 0).Group()
	kit.OnClick(b, sound.Toggle, func() {
		now := consent.Peek()
		v := flag(&now)
		*v = !*v
		consent.Set(now)
		root.SetChanged()
		kit.Log("CookieBanner", "toggled", "index", i, "on", *v)
	}).Children(func() {
		say(name, 0.84, bold, restLine)
		if i == 0 {
			mute(always, 0.72, kept)
		}
		track(on)
	})
}
