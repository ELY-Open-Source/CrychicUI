package account

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DangerZoneOptions word the card; Confirm and Label are formats.
type DangerZoneOptions struct {
	Title, Transfer, TransferNote, TransferAction string
	Delete, DeleteNote, DeleteAction, Confirm     string
	Forever, Cancel, Label                        string
}

var (
	dangerBase = s.Of(row, s.Gap(12), s.Padding(12, 16))
	dangerTint = s.Of(filled, s.Background(s.Palette.Danger.Alpha(0.05)))
)

// DangerZone transfers or deletes an account; cue Warning, Delete.
func DangerZone(account string, onAction func(action string), o DangerZoneOptions) ui.Element {
	if account == "" || onAction == nil {
		panic(fmt.Sprintf("account: DangerZone %q needs an account and action", account))
	}
	def(&o.Title, "Danger zone")
	def(&o.Transfer, "Transfer ownership")
	def(&o.TransferNote, "Hand this workspace to another admin.")
	def(&o.TransferAction, "Transfer")
	def(&o.Delete, "Delete account")
	def(&o.DeleteNote, "Removes all data. This cannot be undone.")
	def(&o.DeleteAction, "Delete")
	def(&o.Confirm, "Type %s to confirm")
	def(&o.Forever, "Delete forever")
	def(&o.Cancel, "Cancel")
	def(&o.Label, "%s %s")
	armed, typed := ui.NewSignal(false), ui.NewSignal("")
	return card().Style(s.BorderColor(s.Palette.Danger.Alpha(0.5))).Role(ui.RoleGroup).Children(func() {
		ui.Row().BaseStyle(dangerBase, s.Gap(8)).Style(dangerTint, s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(s.Palette.Danger.Alpha(0.3)), s.TextColor(s.Palette.Danger)).Children(func() {
			glyph("shield-alert", 16)
			ui.Text(o.Title).Style(size(0.85), bold, kept)
		})
		dangerRow(o.Transfer, o.TransferNote, func() {
			b := outline(fmt.Sprintf(o.Label, o.TransferAction, account), o.TransferAction, "arrow-left-right", s.Palette.Text)
			kit.OnClick(b, sound.Warning, func() {
				kit.Log("DangerZone", "transfer")
				onAction("transfer")
			})
		})
		rule().Style(filled)
		dangerRow(o.Delete, o.DeleteNote, func() {
			b := outline(fmt.Sprintf(o.Label, o.DeleteAction, account), o.DeleteAction, "trash-2", s.Palette.Danger)
			kit.OnClick(b.Disabled(armed), sound.Warning, func() {
				typed.Set("")
				armed.Set(true)
				kit.Log("DangerZone", "armed")
			})
		})
		ui.Show(armed, func() {
			panel := ui.Column().BaseStyle(s.Gap(12), s.Padding(12, 16, 16, 16)).Style(dangerTint)
			kit.Arrive(panel, kit.From{Y: -8, Fade: 1}, 0).Children(func() {
				// Delete turned off under the focus.
				field(fmt.Sprintf(o.Confirm, account), "keyboard", typed, false).AutoFocus()
				ui.Row().BaseStyle(row, s.Gap(8), s.Justify(s.End)).Style(filled).Children(func() {
					kit.OnClick(outline(o.Cancel, o.Cancel, "", s.Palette.Text), sound.Close, func() {
						armed.Set(false)
						kit.Log("DangerZone", "cancelled")
					})
					forever := kit.Press(ui.ButtonBase().BaseStyle(primaryBase).Label(o.Forever).Style(rounded(1),
						s.Background(s.Palette.Danger), s.TextColor(s.Palette.AccentText),
						hoverMix(s.Background[s.Color], s.Palette.Danger, s.Palette.Text, 0.15)))
					forever.Disabled(func() bool { return typed.Get() != account }).Children(func() { content(o.Forever, "trash-2") })
					kit.OnClick(forever, sound.Delete, func() {
						armed.Set(false)
						kit.Log("DangerZone", "deleted")
						onAction("delete")
					})
				})
			})
		})
	})
}

// dangerRow is a command's title and note beside its button.
func dangerRow(title, note string, action func()) {
	ui.Row().BaseStyle(dangerBase, s.Wrap(true)).Style(filled).Children(func() {
		ui.Column().BaseStyle(s.Gap(2), s.MinWidth(160)).Style(s.Grow(1)).Children(func() {
			ui.Text(title).Style(size(0.88), bold, filled)
			kit.Muted(note).Style(size(0.78), filled)
		})
		action()
	})
}
