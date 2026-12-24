package form

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/input"
	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestContactForm(t *testing.T) {
	v, sent := ui.NewSignal(Contact{}), 0
	before := uitest.Baseline()
	tt, changed := show(t, 400, 500, func() ui.Element { return ContactForm(v, counts(&sent), ContactFormOptions{}) })
	click(t, tt, "Send")
	typeInto(t, tt, "Name", "Ada")
	typeInto(t, tt, "Email", "ada")
	hidden(t, tt, "Enter a valid email address.")
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	shown(t, tt, "Enter a valid email address.")
	typeInto(t, tt, "Email", "@example.com")
	hidden(t, tt, "Enter a valid email address.")
	typeInto(t, tt, "Message", "Hello")
	heard(t, changed, 4, "four edits")
	click(t, tt, "Send")
	if sent != 1 || v.Peek() != (Contact{"Ada", "ada@example.com", "Hello"}) {
		t.Fatalf("sent %d, value %+v", sent, v.Peek())
	}
	cues(t, before, sound.Send)
	v.Set(Contact{Name: "Bob"})
	tt.Frame()
	holds(t, tt, "Name", "Bob")
	click(t, tt, "Send")
	if sent != 1 {
		t.Error("sent without a message")
	}
	heard(t, changed, 0, "the app's own contact")
	rejects(t, "form: ContactForm needs a value", func() { ContactForm(nil, nop, ContactFormOptions{}) })
}

func TestLoginBox(t *testing.T) {
	v, problem, signed := ui.NewSignal(Login{}), text(""), 0
	before := uitest.Baseline()
	tt, changed := show(t, 400, 500, func() ui.Element {
		return LoginBox(v, counts(&signed), LoginBoxOptions{Error: problem.Get})
	})
	uitest.Settles(t, tt, "LoginBox")
	click(t, tt, "Sign in")
	typeInto(t, tt, "Email", "ada@example.com")
	typeInto(t, tt, "Password", "secret")
	click(t, tt, "Remember me")
	heard(t, changed, 3, "three edits")
	click(t, tt, "Sign in")
	if signed != 1 || v.Peek() != (Login{"ada@example.com", "secret", true}) {
		t.Fatalf("signed %d, value %+v", signed, v.Peek())
	}
	hidden(t, tt, "secret")
	problem.Set("Wrong password.")
	tt.Frame()
	uitest.Settles(t, tt, "LoginBox error")
	shown(t, tt, "Wrong password.")
	cues(t, before, sound.Toggle, sound.Tap, sound.Error)
	v.Set(Login{Email: "bob@example.com"})
	tt.Frame()
	holds(t, tt, "Email", "bob@example.com")
	heard(t, changed, 0, "the app's own login")
}

func TestLoginBoxFirstErrorIsSilent(t *testing.T) {
	before := uitest.Baseline()
	tt := open(t, 400, 500, func() {
		LoginBox(ui.NewSignal(Login{}), nop, LoginBoxOptions{Error: func() string { return "Signed out." }})
	})
	shown(t, tt, "Signed out.")
	cues(t, before)
}

func TestFeedbackForm(t *testing.T) {
	v, sent := ui.NewSignal(Feedback{}), 0
	before := uitest.Baseline()
	tt, changed := show(t, 400, 400, func() ui.Element { return FeedbackForm(v, counts(&sent), FeedbackFormOptions{}) })
	click(t, tt, "Send feedback")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	typeInto(t, tt, "Comment", "Nice")
	click(t, tt, "Send feedback")
	if sent != 1 || v.Peek() != (Feedback{2, "Nice"}) {
		t.Fatalf("sent %d, value %+v", sent, v.Peek())
	}
	heard(t, changed, 3, "two stars and a text")
	cues(t, before, sound.Select, sound.Select, sound.Send)
	v.Set(Feedback{Comment: "Hm"})
	tt.Frame()
	holds(t, tt, "Comment", "Hm")
	click(t, tt, "Send feedback")
	if sent != 1 {
		t.Error("sent unrated")
	}
	heard(t, changed, 0, "the app's own feedback")
}

func TestNewsletterForm(t *testing.T) {
	email, subscribed := text(""), 0
	before := uitest.Baseline()
	tt, changed := show(t, 400, 120, func() ui.Element {
		return NewsletterForm(email, counts(&subscribed), NewsletterFormOptions{})
	})
	typeInto(t, tt, "Email", "ada")
	click(t, tt, "Subscribe")
	if subscribed != 0 {
		t.Fatal("bad address subscribed")
	}
	typeInto(t, tt, "Email", "@example.com")
	heard(t, changed, 2, "typing twice")
	email.Set("bob@example.com")
	tt.Frame()
	holds(t, tt, "Email", "bob@example.com")
	heard(t, changed, 0, "the app's own address")
	click(t, tt, "Subscribe")
	uitest.Settles(t, tt, "NewsletterForm")
	hidden(t, tt, "Subscribe")
	if subscribed != 1 {
		t.Errorf("subscribed %d", subscribed)
	}
	shown(t, tt, "You're subscribed.")
	cues(t, before, sound.Success)
}

func TestPaymentForm(t *testing.T) {
	v, paid := ui.NewSignal(Payment{}), 0
	tt, changed := show(t, 600, 500, func() ui.Element { return PaymentForm(v, counts(&paid), PaymentFormOptions{}) })
	for _, s := range []string{"4242424242424242", "1230", "123"} {
		tt.Key(0, ui.KeyTab)
		tt.Type(s)
	}
	tt.Frame()
	heard(t, changed, 3, "three fields")
	click(t, tt, "Pay")
	if paid != 0 {
		t.Fatal("paid without a name")
	}
	typeInto(t, tt, "Name on card", "Ada Lovelace")
	before := uitest.Baseline()
	click(t, tt, "Pay")
	if paid != 1 || v.Peek() != (Payment{"4242 4242 4242 4242", "12/30", "123", "Ada Lovelace"}) {
		t.Fatalf("paid %d, value %+v", paid, v.Peek())
	}
	cues(t, before, sound.Success)
	heard(t, changed, 1, "the name")
	v.Set(Payment{Name: "Bob"})
	tt.Frame()
	holds(t, tt, "Name on card", "Bob")
	heard(t, changed, 0, "the app's own card")
}

func TestPayable(t *testing.T) {
	if !payable(Payment{"4242 4242 4242 4242", "12/30", "123", "Ada"}) {
		t.Fatal("good card refused")
	}
	for _, bad := range []Payment{
		{"4242 4242 4242", "12/30", "123", "Ada"},
		{"4242 4242 4242 4242", "13/30", "123", "Ada"},
		{"4242 4242 4242 4242", "12/30", "12a", "Ada"},
		{"4242 4242 4242 4242", "12/30", "12345", "Ada"},
		{"4242 4242 4242 4242", "12/30", "123", " "},
	} {
		if payable(bad) {
			t.Errorf("accepted %+v", bad)
		}
	}
}

func TestPaymentFormCopy(t *testing.T) {
	tt := open(t, 600, 500, func() {
		PaymentForm(ui.NewSignal(Payment{}), nop, PaymentFormOptions{Card: input.CardNumberFieldOptions{Label: "Kortnummer"},
			Expiry: input.ExpiryFieldOptions{Label: "Utgång"}, CVC: input.CVCFieldOptions{Label: "Kod"}})
	})
	for _, s := range []string{"Kortnummer", "Utgång", "Kod"} {
		shown(t, tt, s)
	}
}
