package form

import (
	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// Login is the value a LoginBox edits.
type Login struct {
	Email, Password string
	Remember        bool
}

// LoginBoxOptions tune a LoginBox.
type LoginBoxOptions struct {
	// Email, Password, Remember and Submit are labels.
	Email, Password, Remember, Submit string
	// Error follows the caller's sign-in failure; it shakes in.
	Error func() string
}

// LoginBox takes email, password and remember on a card.
func LoginBox(value *ui.Signal[Login], onSubmit func(), o LoginBoxOptions) ui.Element {
	if value == nil {
		panic("form: LoginBox needs a value")
	}
	needs("LoginBox", "onSubmit", onSubmit)
	def(&o.Email, "Email")
	def(&o.Password, "Password")
	def(&o.Remember, "Remember me")
	def(&o.Submit, "Sign in")
	problem := ui.NewMemo(func() string {
		if o.Error == nil {
			return ""
		}
		return o.Error()
	})
	shown := problem.Peek()
	ui.Watch(problem.Get, func(now, _ string) {
		if now != shown && now != "" {
			sound.Play(sound.Error)
			kit.Log("LoginBox", "error")
		}
		shown = now
	})
	root, login := card(), whole(value)
	return root.Children(func() {
		var email ui.Element
		FieldGroup(o.Email, FieldGroupOptions{}, func() {
			email = piece(root, login, func(v *Login) *string { return &v.Email }, textField)
		})
		FieldGroup(o.Password, FieldGroupOptions{}, func() {
			piece(root, login, func(v *Login) *string { return &v.Password }, func(v *ui.Signal[string]) ui.Element {
				return ui.TextInput(v).Password(true).Style(filled)
			})
		})
		piece(root, login, func(v *Login) *bool { return &v.Remember }, func(v *ui.Signal[bool]) ui.Element {
			return choice.Check(o.Remember, v)
		})
		feedback.FieldError(problem)
		submits(o.Submit, sound.Tap, email, func() bool {
			v := value.Get()
			return emailPattern.MatchString(v.Email) && v.Password != ""
		}, func() {
			kit.Log("LoginBox", "submit", "remember", value.Peek().Remember)
			onSubmit()
		}).Style(filled)
	})
}
