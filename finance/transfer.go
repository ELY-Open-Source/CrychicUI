package finance

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TransferOptions word the card; SentTo takes amount and account.
type TransferOptions struct{ Title, From, To, Amount, Confirm, Invalid, Done, SentTo string }

// Transfer moves an amount between accounts on confirm; cue Send.
func Transfer(from, to string, amount *ui.Signal[string], currency string, confirmed *ui.Signal[bool], o TransferOptions) ui.Element {
	if from == "" || to == "" || amount == nil || currency == "" || confirmed == nil {
		panic("finance: Transfer has invalid data")
	}
	def(&o.Title, "Transfer")
	def(&o.From, "From")
	def(&o.To, "To")
	def(&o.Amount, "Amount")
	def(&o.Confirm, "Confirm")
	def(&o.Invalid, "Enter a positive amount")
	def(&o.Done, "Sent")
	def(&o.SentTo, "%s sent to %s")
	parse := func() (float64, bool) {
		value, err := strconv.ParseFloat(strings.TrimSpace(amount.Get()), 64)
		return value, err == nil && value > 0 && finite(value)
	}
	valid := func() bool { _, ok := parse(); return ok }
	root := card(8)
	return root.Children(func() {
		kit.CardHead("arrow-left-right", o.Title, nil)
		ui.Column().BaseStyle(bodyBase).Style(filled).Children(func() {
			row(8, func() {
				account(o.From, from, s.Palette.Accent)
				ui.Box().BaseStyle(centered, s.Size(32)).Style(kept, pill, outlined).Children(func() { glyph("arrow-right", 14) })
				account(o.To, to, s.Palette.Success)
			})
			row(8, func() {
				ui.Text(currency).Style(muted, bold, kept)
				ui.TextInput(amount).OnChange(func() {
					root.SetChanged()
					kit.Log("Transfer", "edited", "runes", utf8.RuneCountInString(amount.Peek()))
				}).Label(o.Amount).Disabled(confirmed).Style(rem(1.2), s.Grow(1))
			})
			ui.Show(func() bool { return !valid() && strings.TrimSpace(amount.Get()) != "" }, func() {
				ui.Row().BaseStyle(across, s.Gap(6)).Style(s.TextColor(s.Palette.Danger)).Children(func() {
					glyph("circle-alert", 14)
					word(o.Invalid, 0.8)
				})
			})
			ui.Show(func() bool { return confirmed.Get() && valid() }, func() { sentNote(parse, to, currency, o.SentTo) })
			settleButton(always(o.Confirm), 8, confirmed.Get, func() bool { return !valid() || confirmed.Get() }).OnClick(func() {
				if confirmed.Peek() {
					return
				}
				if !valid() {
					panic("finance: Transfer confirmed an invalid amount")
				}
				confirmed.Set(true)
				root.SetChanged()
				sound.Play(sound.Send)
				kit.Log("Transfer", "confirmed")
			}).Children(func() {
				glyph(pick(confirmed.Get, "check", "send"), 16).ContentTransition(fading)
				ui.Text(pick(confirmed.Get, o.Done, o.Confirm)).Style(bold, kept).ContentTransition(fading)
			})
		})
	})
}

// account is one end of a transfer.
func account(label, name string, ink s.Color) {
	ui.Column().BaseStyle(s.Gap(6), s.Padding(10)).Style(share, corners(), surface).Children(func() {
		word(label, 0.7).Style(muted)
		row(8, func() {
			tile("landmark", always(ink), 8)
			line(name, 0.85).Style(bold, rest)
		})
	})
}

// sentNote is a banner with the amount sent.
func sentNote(amount func() (float64, bool), to, currency, format string) {
	text := moneyText(currency)
	var last float64
	note := ui.Row().BaseStyle(noteBase).Style(noteLook, corners())
	kit.Arrive(note, kit.From{Scale: 0.95, Fade: 1}, 0).Children(func() {
		glyph("circle-check", 16)
		ui.Text(func() string {
			if v, ok := amount(); ok {
				last = v
			}
			return fmt.Sprintf(format, text(last), to)
		}).Style(bold, rem(0.85), rest)
	})
}
