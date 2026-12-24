package account

import (
	"strings"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SignUpValue is one registration form.
type SignUpValue struct {
	Name, Email, Password string
	Terms                 bool
}

// SignUpOptions word the form.
type SignUpOptions struct{ Title, Subtitle, Name, Email, Password, Rule, Terms, Submit string }

// SignUp registers with terms; cue Success.
func SignUp(value *ui.Signal[SignUpValue], onSubmit func(value SignUpValue), o SignUpOptions) ui.Element {
	if value == nil {
		panic("account: SignUp needs a value")
	}
	needs("SignUp", "onSubmit", onSubmit)
	def(&o.Title, "Create your account")
	def(&o.Subtitle, "Start your 14-day free trial")
	def(&o.Name, "Name")
	def(&o.Email, "Email")
	def(&o.Password, "Password")
	def(&o.Rule, "At least 8 characters")
	def(&o.Terms, "Accept terms")
	def(&o.Submit, "Create account")
	long := func() bool { return utf8.RuneCountInString(value.Get().Password) >= 8 }
	root := card(formBase).Role(ui.RoleGroup)
	return root.Children(func() {
		head("user-plus", o.Title, o.Subtitle)
		var name ui.Element
		ui.Column().BaseStyle(s.Gap(12)).Style(filled).Children(func() {
			edited := func() { root.SetChanged() }
			name = partField(o.Name, "user", value, func(v *SignUpValue) *string { return &v.Name }, false, edited)
			partField(o.Email, "mail", value, func(v *SignUpValue) *string { return &v.Email }, false, edited)
			partField(o.Password, "lock", value, func(v *SignUpValue) *string { return &v.Password }, true, edited)
			met(o.Rule, 0.75, long)
		})
		agreed := func() bool { return value.Get().Terms }
		terms := kit.Press(ui.ButtonBase().BaseStyle(row, s.Gap(10), s.Padding(4, 0)).Label(o.Terms).
			Role(ui.RoleCheckBox).Checked(agreed).Group().Style(s.AlignSelf(s.Start), rounded(1)))
		kit.OnClick(terms, sound.Toggle, func() {
			v := value.Peek()
			v.Terms = !v.Terms
			value.Set(v)
			root.SetChanged()
			kit.Log("SignUp", "terms", "on", v.Terms)
		}).Children(func() {
			tick(agreed)
			ui.Text(o.Terms).Style(size(0.82), kept)
		})
		submits(o.Submit, "", name, func() bool {
			v := value.Get()
			return strings.TrimSpace(v.Name) != "" && validEmail(v.Email) && long() && v.Terms
		}, sound.Success, func() {
			kit.Log("SignUp", "created")
			onSubmit(value.Peek())
		}).Style(filled)
	})
}

// met is a rule, green once it is met.
func met(text string, n float32, ok func() bool) {
	line := ui.Row().BaseStyle(row, s.Gap(6)).Style(eased, muted, s.When(ok, s.TextColor(s.Palette.Success)))
	line.Children(func() {
		swap(pick(ok, "circle-check", "circle"), 14, kit.From{Scale: 0.5, Fade: 1})
		ui.Text(text).Style(size(n), s.MinWidth(0))
	})
}
