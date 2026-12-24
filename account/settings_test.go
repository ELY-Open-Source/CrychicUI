package account

import (
	"fmt"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestDangerZoneReportsCommandsOnly(t *testing.T) {
	var actions []string
	tt := show(t, func() {
		DangerZone("kiln-co", func(a string) { actions = append(actions, a) }, DangerZoneOptions{})
	}, 500, 600)
	uitest.Click(t, tt, "Transfer kiln-co")
	uitest.Click(t, tt, "Delete kiln-co")
	uitest.Click(t, tt, "Cancel")
	if len(actions) != 1 || actions[0] != "transfer" {
		t.Errorf("actions %q, want one transfer", actions)
	}
}

func TestResendMarksTheInvite(t *testing.T) {
	invites := state(Invite{ID: "a", Email: "jonas@berg.se", Role: "Editor", Sent: "now"}, Invite{ID: "b", Email: "ana@kiln.co", Role: "Viewer", Sent: "now"})
	tt := show(t, func() { PendingInvites(invites, PendingInvitesOptions{}) }, 500, 400)
	uitest.Click(t, tt, "Resend ana@kiln.co")
	if got := invites.Peek(); got[0].Resent || !got[1].Resent {
		t.Errorf("resent flags %v %v", got[0].Resent, got[1].Resent)
	}
}

func TestLanguageRegionNamedLikeKeys(t *testing.T) {
	for _, region := range []string{"region", "language", "note"} {
		uitest.Open(t, func() {
			LanguagePrefs([]string{"English"}, ui.NewSignal("English"), []string{region}, ui.NewSignal(region), LanguagePrefsOptions{})
		}, 500, 500)
	}
}

func TestLongAccountMenuReachesSignOut(t *testing.T) {
	items := make([]MenuItem, 40)
	for i := range items {
		items[i] = MenuItem{ID: fmt.Sprint(i), Label: fmt.Sprint("Item ", i), Icon: "settings"}
	}
	chosen := ""
	tt := show(t, func() {
		AccountMenu("Maya Chen", "m@k.co", items, func(id string) { chosen = id }, AccountMenuOptions{})
	}, 500, 400)
	uitest.Click(t, tt, "Account menu")
	uitest.Settles(t, tt, "menu")
	if r := uitest.Find(t, tt, "Sign out"); r.H == 0 || r.Y+r.H > 400 {
		t.Fatalf("Sign out out of reach: %+v", r)
	}
	uitest.Click(t, tt, "Sign out")
	if chosen != "signout" {
		t.Errorf("chosen %q", chosen)
	}
}

func TestAppearancePreviewsFollowMode(t *testing.T) {
	for _, dark := range []bool{false, true} {
		tt := uitest.Open(t, uitest.Padded(func() {
			Appearance(ui.NewSignal(ThemeLight), ui.NewSignal(DensityComfortable), AppearanceOptions{})
		}), 600, 500)
		tt.SetDark(dark)
		uitest.Settles(t, tt, "arrival")
		img := tt.Image()
		luma := func(name string) int {
			r := uitest.Find(t, tt, name)
			p := img.RGBAAt(int(r.X+r.W-14), int(r.Y+16))
			return int(p.R) + int(p.G) + int(p.B)
		}
		if light, darker := luma("Light"), luma("Dark"); light <= darker {
			t.Errorf("dark mode %v: Light preview %d not brighter than Dark %d", dark, light, darker)
		}
	}
}
