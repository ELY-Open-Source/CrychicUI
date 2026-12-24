package account

import (
	"image/color"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	address  = "maya.chen@kiln.co"
	sentNote = "Link sent. Check your inbox."
)

// form is a shown ForgotPassword and what its caller heard.
type form struct {
	*ui.Tester
	email *ui.Signal[string]
	sent  []string
	edits int
}

// openForgot shows the form at rest, holding email.
func openForgot(t *testing.T, email string) *form {
	t.Helper()
	f := &form{email: ui.NewSignal(email)}
	f.Tester = uitest.Open(t, uitest.Padded(func() {
		ForgotPassword(f.email, func(to string) { f.sent = append(f.sent, to) }, ForgotPasswordOptions{}).
			OnChange(func() { f.edits++ })
	}), 500, 400)
	uitest.Settles(t, f.Tester, "arrival")
	return f
}

// heard checks what the caller got so far.
func (f *form) heard(t *testing.T, edits int, sent ...string) {
	t.Helper()
	if f.edits != edits || !slices.Equal(f.sent, sent) {
		t.Errorf("%d edits, sent %q, want %d and %q", f.edits, f.sent, edits, sent)
	}
}

func (f *form) button(t *testing.T) ui.AccessInfo {
	t.Helper()
	a, ok := f.AccessByRole(ui.RoleButton, "Send link")
	if !ok {
		t.Fatalf("no send button in %q", f.Texts())
	}
	return a
}

func (f *form) noted(t *testing.T, want bool) {
	t.Helper()
	if got := f.HasExactText(sentNote); got != want {
		t.Errorf("note shown %v, want %v: %q", got, want, f.Texts())
	}
}

func TestForgotPassword(t *testing.T) {
	f := openForgot(t, address)
	f.noted(t, false)
	before := uitest.Baseline()
	uitest.Click(t, f.Tester, "Send link")
	f.heard(t, 0, address)
	f.noted(t, true)
	uitest.Cues(t, before, sound.Send)
	start := uitest.Find(t, f.Tester, sentNote)
	ink := func() color.RGBA { return f.Image().RGBAAt(int(start.X)-30, int(start.Center().Y)) }
	faint := ink()
	uitest.Settles(t, f.Tester, "note")
	if d := uitest.Find(t, f.Tester, sentNote).Y - start.Y; d <= 2 || d > 4 {
		t.Errorf("the note starts %v DIP above its place, want just under 4", d)
	}
	if faint == ink() {
		t.Errorf("the note does not fade in: %v from the start", faint)
	}
	uitest.Click(t, f.Tester, "Send link")
	f.heard(t, 0, address, address)
}

func TestForgotCardAndTileArrive(t *testing.T) {
	var card ui.Element
	tt := uitest.Open(t, func() {
		card = ForgotPassword(ui.NewSignal(address), func(string) {}, ForgotPasswordOptions{})
	}, 500, 400)
	if d := card.Bounds().Y - card.LayoutBounds().Y; d <= 4 || d > 8 {
		t.Errorf("the card starts %v DIP below its place, want just under 8", d)
	}
	fill := func() color.RGBA { return tt.Image().RGBAAt(41, 165) }
	faint := fill()
	// The tile spans 21 to 61 at rest.
	side := func() (edge, inner color.RGBA) { return tt.Image().RGBAAt(22, 41), tt.Image().RGBAAt(29, 41) }
	tt.Advance(20 * time.Millisecond)
	if edge, inner := side(); edge == inner {
		t.Errorf("the tile starts at full size: %v at its edge and inside", edge)
	}
	uitest.Settles(t, tt, "arrival")
	if edge, inner := side(); edge != inner || card.Bounds() != card.LayoutBounds() {
		t.Errorf("at rest: tile %v and %v, card at %v, want %v", edge, inner, card.Bounds(), card.LayoutBounds())
	}
	if faint == fill() {
		t.Errorf("the card does not fade in: its button is %v from the start", faint)
	}
}

func TestForgotSendAnswersThePointer(t *testing.T) {
	f := openForgot(t, address)
	rest, theme := f.button(t).Bounds, ui.LightTheme()
	fill := func(want s.Color) bool {
		got := f.Image().RGBAAt(int(rest.X)+20, int(rest.Center().Y))
		return got == color.RGBA{want.R, want.G, want.B, 255}
	}
	f.MoveTo(rest.Center())
	if !fill(theme.Accent) {
		t.Error("the hover color does not start from the accent")
	}
	uitest.Settles(t, f.Tester, "hover")
	if !fill(theme.AccentHover) {
		t.Error("no hover color")
	}
	f.Press(rest.Center(), 0)
	uitest.Settles(t, f.Tester, "press")
	if w := f.button(t).Bounds.W; w >= rest.W {
		t.Errorf("pressed: %v wide, want under %v", w, rest.W)
	}
}

func TestForgotNoteClearsOnEdit(t *testing.T) {
	f := openForgot(t, address)
	uitest.Click(t, f.Tester, "Send link")
	f.noted(t, true)
	uitest.Click(t, f.Tester, "Email")
	f.Type("m")
	f.noted(t, false)
	f.heard(t, 1, address)
	if got := f.email.Peek(); len(got) != len(address)+1 {
		t.Errorf("email %q after one typed rune", got)
	}
}

func TestForgotOutsideSetShows(t *testing.T) {
	f := openForgot(t, "")
	if !f.button(t).Disabled {
		t.Error("send is on without an address")
	}
	f.email.Set(address)
	f.Frame()
	if a, _ := f.AccessByRole(ui.RoleTextField, "Email"); a.Value != address || f.button(t).Disabled {
		t.Errorf("field %q, send disabled %v after an outside change", a.Value, f.button(t).Disabled)
	}
	uitest.Click(t, f.Tester, "Send link")
	f.email.Set("maya@kiln.studio")
	f.Frame()
	f.noted(t, true)
	f.heard(t, 0, address)
}

func TestForgotInvalidAddressSendsNothing(t *testing.T) {
	f := openForgot(t, "maya.chen@")
	before := uitest.Baseline()
	uitest.Click(t, f.Tester, "Send link")
	f.heard(t, 0)
	f.noted(t, false)
	uitest.Cues(t, before)
}

func TestForgotKeyboard(t *testing.T) {
	f := openForgot(t, address)
	f.Key(0, ui.KeyTab)
	if a, _ := f.AccessByRole(ui.RoleTextField, "Email"); !a.Focused {
		t.Error("Tab does not reach the field first")
	}
	f.Key(0, ui.KeyEnter)
	f.heard(t, 0)
	f.Key(0, ui.KeyTab)
	if !f.button(t).Focused {
		t.Error("Tab does not reach send second")
	}
	f.Key(0, ui.KeyEnter)
	f.heard(t, 0, address)
	f.Key(0, ui.KeySpace)
	f.heard(t, 0, address, address)
	if !f.button(t).Focused {
		t.Error("sending dropped the focus")
	}
}

func TestForgotSendClearsAddress(t *testing.T) {
	email := ui.NewSignal(address)
	tt := uitest.Open(t, func() {
		ForgotPassword(email, func(string) { email.Set("") }, ForgotPasswordOptions{})
	}, 500, 400)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if !tt.HasExactText(sentNote) {
		t.Errorf("no note: %q", tt.Texts())
	}
	tt.Type("m")
	if got := email.Peek(); got != "m" {
		t.Errorf("email %q after typing: the field has no focus", got)
	}
}

func TestForgotSendKeepsTheCallersFocus(t *testing.T) {
	email, code := ui.NewSignal(address), ui.NewSignal("")
	tt := uitest.Open(t, func() {
		next := ui.TextInput(code).Label("Code")
		ForgotPassword(email, func(string) { email.Set(""); next.Focus() }, ForgotPasswordOptions{})
	}, 500, 500)
	uitest.Click(t, tt, "Send link")
	tt.Type("7")
	if email.Peek() != "" || code.Peek() != "7" {
		t.Errorf("email %q, code %q after typing: the caller's focus is gone", email.Peek(), code.Peek())
	}
}

func TestForgotSendIsAnnounced(t *testing.T) {
	shown := ui.NewSignal(true)
	tt := uitest.Open(t, func() {
		ui.Show(shown, func() {
			sends := 0
			ForgotPassword(ui.NewSignal(address), func(string) { sends++; shown.Set(sends < 2) }, ForgotPasswordOptions{})
		})
	}, 500, 400)
	tt.UseScreenReader()
	tt.Frame()
	uitest.Click(t, tt, "Send link")
	uitest.Click(t, tt, "Send link")
	if got := tt.Announcements(); !slices.Equal(got, []string{sentNote, sentNote}) || shown.Peek() {
		t.Errorf("announced %q, form shown %v after two sends", got, shown.Peek())
	}
}

func TestForgotFocusColorsTheFrame(t *testing.T) {
	for _, theme := range []*ui.Theme{ui.LightTheme(), ui.DarkTheme()} {
		f := openForgot(t, address)
		f.SetDark(theme.Dark)
		f.Advance(2 * time.Second)
		field, _ := f.AccessByRole(ui.RoleTextField, "Email")
		// The frame's left edge: gap, icon, padding and border away.
		edge := func() color.RGBA {
			return f.Image().RGBAAt(int(field.Bounds.X)-37, int(field.Bounds.Center().Y))
		}
		if got, want := edge(), theme.Border; got.R != want.R || got.G != want.G || got.B != want.B {
			t.Errorf("dark %v: edge %v at rest, want %v", theme.Dark, got, want)
		}
		f.ClickAt(uitest.Find(t, f.Tester, "Email").Center())
		if a, _ := f.AccessByRole(ui.RoleTextField, "Email"); !a.Focused {
			t.Error("a click on the caption does not focus the field")
		}
		if got, end := edge(), theme.Accent; got.R == end.R && got.G == end.G && got.B == end.B {
			t.Errorf("dark %v: the edge jumps to %v", theme.Dark, got)
		}
		f.Advance(2 * time.Second)
		if got, want := edge(), theme.Accent; got.R != want.R || got.G != want.G || got.B != want.B {
			t.Errorf("dark %v: edge %v with focus, want %v", theme.Dark, got, want)
		}
	}
}

func TestForgotOwnTexts(t *testing.T) {
	tt := uitest.Open(t, func() {
		ForgotPassword(ui.NewSignal(address), func(string) {}, ForgotPasswordOptions{Title: "Locked out?",
			Subtitle: "A link opens your account again.", Email: "Work email", Send: "Email me", Sent: "On its way."})
	}, 500, 400)
	uitest.Click(t, tt, "Email me")
	want := []string{"Locked out?", "A link opens your account again.", "Work email", address, "Email me", "On its way."}
	if got := tt.Texts(); !slices.Equal(got, want) {
		t.Errorf("texts %q, want %q", got, want)
	}
}

func TestForgotFollowsTheSpacing(t *testing.T) {
	var c *ui.Context
	tt := uitest.Open(t, func() {
		c = ui.Current()
		ForgotPassword(ui.NewSignal(address), func(string) {}, ForgotPasswordOptions{})
	}, 500, 400)
	tt.Advance(2 * time.Second)
	size := func() (left, height float32) {
		send, _ := tt.AccessByRole(ui.RoleButton, "Send link")
		return send.Bounds.X, send.Bounds.H
	}
	left, height := size()
	theme := ui.LightTheme()
	theme.Spacing = 5
	c.SetTheme(theme)
	tt.Advance(2 * time.Second)
	if x, h := size(); left != 21 || x != 26 || h != height+4 {
		t.Errorf("send at %v high %v, then at %v high %v", left, height, x, h)
	}
}

func TestForgotPanics(t *testing.T) {
	send := func(string) {}
	for want, call := range map[string]func(){
		"account: ForgotPassword needs email":             func() { ForgotPassword(nil, send, ForgotPasswordOptions{}) },
		"account: ForgotPassword requires non-nil onSend": func() { ForgotPassword(ui.NewSignal(""), nil, ForgotPasswordOptions{}) },
	} {
		uitest.Panics(t, want, func() { ui.NewTester(call, 200, 100).Close() })
	}
}
