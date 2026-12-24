package account

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Credentials is one sign-in form.
type Credentials struct {
	Email, Password string
}

// SignInOptions word the form.
type SignInOptions struct {
	Title, Subtitle, Email, Password, Forgot, Submit, Or, Continue string
	// Error follows a failed attempt; nil is none.
	Error func() string
}

// SignIn signs in with providers and forgot; cue Tap, Error.
func SignIn(value *ui.Signal[Credentials], providers []string, action *ui.Signal[string], onAction func(action string), o SignInOptions) ui.Element {
	if value == nil || action == nil || onAction == nil {
		panic("account: SignIn needs value and action")
	}
	unique("SignIn", providers)
	def(&o.Title, "Welcome back")
	def(&o.Subtitle, "Sign in to your account")
	def(&o.Email, "Email")
	def(&o.Password, "Password")
	def(&o.Forgot, "Forgot password")
	def(&o.Submit, "Sign in")
	def(&o.Or, "or")
	def(&o.Continue, "Continue with %s")
	failed := ui.NewMemo(func() string {
		if o.Error == nil {
			return ""
		}
		return o.Error()
	})
	if o.Error != nil {
		shown := ui.Untrack(failed.Get)
		ui.Watch(failed.Get, func(text, _ string) {
			if text != shown && text != "" {
				sound.Play(sound.Error)
				kit.Log("SignIn", "error")
			}
			shown = text
		})
	}
	root := card(formBase)
	// act reports "signin", "forgot" or a provider.
	act := func(name string) {
		if action.Peek() != name {
			action.Set(name)
			root.SetChanged()
		}
		onAction(name)
	}
	return root.Children(func() {
		head("log-in", o.Title, o.Subtitle)
		var email ui.Element
		ui.Column().BaseStyle(s.Gap(12)).Style(filled).Children(func() {
			edited := func() {
				action.Set("")
				root.SetChanged()
			}
			email = partField(o.Email, "mail", value, func(v *Credentials) *string { return &v.Email }, false, edited)
			partField(o.Password, "lock", value, func(v *Credentials) *string { return &v.Password }, true, edited)
			forgot := kit.Press(ui.ButtonBase().BaseStyle(middle, s.Padding(2, 4)).Label(o.Forgot).Style(s.AlignSelf(s.End),
				rounded(1), s.TextColor(s.Palette.Accent), s.Hover(s.TextColor(s.Palette.AccentHover))))
			kit.OnClick(forgot, sound.Tap, func() {
				kit.Log("SignIn", "forgot")
				act("forgot")
			}).Children(func() { ui.Text(o.Forgot).Style(size(0.78), bold, kept) })
			ui.DynamicOn(failed.Get, func(text string) {
				if text != "" {
					note("circle-alert", text, s.Palette.Danger)
				}
			})
		})
		submits(o.Submit, "", email, func() bool {
			v := value.Get()
			return validEmail(v.Email) && v.Password != ""
		}, sound.Tap, func() {
			kit.Log("SignIn", "submit")
			act("signin")
		}).Style(filled)
		if len(providers) == 0 {
			return
		}
		ui.Row().BaseStyle(row, s.Gap(12)).Style(filled).Children(func() {
			rule().Style(s.Grow(1))
			kit.Muted(o.Or).Style(size(0.75), kept)
			rule().Style(s.Grow(1))
		})
		ui.Column().BaseStyle(s.Gap(8)).Style(filled).Children(func() {
			stagger := kit.Stagger()
			for i, provider := range providers {
				b := stagger(providerButton(provider, o.Continue, func() bool { return action.Get() == provider }))
				kit.OnClick(b, sound.Tap, func() {
					kit.Log("SignIn", "provider", "index", i)
					act(provider)
				})
			}
		})
	})
}

// rule is a hairline.
func rule() ui.Element {
	return ui.Box().Style(s.Height(1), s.Background(s.Palette.Border))
}
