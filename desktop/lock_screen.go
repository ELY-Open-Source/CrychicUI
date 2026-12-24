package desktop

import (
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LockScreenOptions dress the screen; Clock and Date are layouts.
type LockScreenOptions struct {
	// Photo follows; nil shows initials.
	Photo                                func() *ui.Bitmap
	Clock, Date, Password, Unlock, Wrong string
	Welcome                              string
}

var (
	lockBase     = s.Of(s.Gap(8), centered, s.Padding(32, 20))
	passwordBase = s.Of(across, s.Width(256), s.MaxWidth(256), s.Gap(4), s.Padding(4, 4, 4, 12))
	passwordLook = s.Of(pill, framed, s.Background(s.Palette.Background.Alpha(0.85)), s.BorderColor(s.Palette.Border))
	refused      = s.Of(s.BorderColor(s.Palette.Danger), s.FocusWithin(s.BorderColor(s.Palette.Danger)))
)

// LockScreen unlocks when check passes; cue Success.
func LockScreen(user string, password *ui.Signal[string], check func(string) bool, unlocked *ui.Signal[bool], o LockScreenOptions) ui.Element {
	def(&o.Clock, "15:04")
	def(&o.Date, "Monday, January 2")
	def(&o.Password, "Password")
	def(&o.Unlock, "Unlock")
	def(&o.Wrong, "Wrong password. Try again.")
	def(&o.Welcome, "Welcome back")
	if blank(user) || password == nil || check == nil || unlocked == nil {
		panic(fmt.Sprintf("desktop: LockScreen %q needs a password, a check and an unlocked flag", user))
	}
	now := minute()
	root := ui.Column().BaseStyle(lockBase).Style(filled, rounded(2), s.Overflow(s.Clip),
		s.Background(blend(s.Palette.Accent, s.Palette.Background, 0.82))).Role(ui.RoleGroup).Label(user)
	return kit.Arrive(root, kit.From{Fade: 1}, 0).Children(func() {
		kit.Numeric(func() string { return now.Get().Format(o.Clock) }).BaseStyle(s.MaxWidth(320)).Style(rem(3.2), bold, hugging)
		ui.Text(func() string { return now.Get().Format(o.Date) }).BaseStyle(s.MaxWidth(320)).
			Style(rem(0.9), s.TextColor(s.Palette.Text.Alpha(0.7)), hugging)
		ui.Box().BaseStyle(s.Height(24))
		avatar(user, o.Photo, 16)
		ui.Text(user).Style(rem(0.95), bold, fullLine, center)
		ui.Show(unlocked, func() {
			row := ui.Row().BaseStyle(across, s.Gap(6))
			kit.Arrive(row, kit.From{Scale: 0.9, Fade: 1}, 0).Style(s.TextColor(s.Palette.Success)).Children(func() {
				glyph("unlock", 16)
				ui.Text(o.Welcome).BaseStyle(s.MaxWidth(240)).Style(rem(0.84), bold, hugging)
			})
		}, func() { lockField(root, password, check, unlocked, o) })
	})
}

func lockField(root ui.Element, password *ui.Signal[string], check func(string) bool, unlocked *ui.Signal[bool], o LockScreenOptions) {
	wrong := ui.NewSignal(false)
	kick, shake := pulse(60*time.Millisecond, false)
	step := kit.Space(3)
	x := ui.AnimateTo(func() float32 { return step() * unit(kick.Get()) }, ui.Bouncy)
	var in ui.Element
	submit := func() {
		typed := password.Peek()
		if typed == "" {
			return
		}
		in.Focus() // Unlock turns off under the focus
		if check(typed) {
			unlocked.Set(true)
			wrong.Set(false)
			sound.Play(sound.Success)
			kit.Log("LockScreen", "unlocked")
		} else {
			wrong.Set(true)
			shake()
			sound.Play(sound.Error)
			kit.Log("LockScreen", "refused", "runes", utf8.RuneCountInString(typed))
		}
		password.Set("")
		root.SetChanged()
	}
	field := ui.Box().BaseStyle(passwordBase).Style(passwordLook, s.When(wrong, refused), ui.LivePose(ui.AnimatedPose{X: x}))
	field.Children(func() {
		in = ui.TextInputBase(password).Placeholder(o.Password).Password(true).OnSubmit(submit).OnChange(func() {
			wrong.Set(false)
			root.SetChanged()
			kit.Log("LockScreen", "typed", "runes", utf8.RuneCountInString(password.Peek()))
		}).Label(o.Password).Style(rem(0.86), rest)
		kit.Press(ui.ButtonBase().BaseStyle(middle, size(7, 7)).Style(kept, pill, accented).Label(o.Unlock).
			Disabled(func() bool { return password.Get() == "" })).OnClick(submit).
			Children(func() { glyph("arrow-right", 14) })
	})
	ui.Text(o.Wrong).BaseStyle(s.MaxWidth(256)).
		Style(rem(0.76), s.TextColor(s.Palette.Danger), center, eased, s.Opacity(0), s.When(wrong, s.Opacity(1)))
}
