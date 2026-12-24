package account

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestTeamListsKeepIdentity(t *testing.T) {
	cards := state(Card{ID: "v", Brand: "Visa", Last4: "4242", Expiry: "08/28"}, Card{ID: "m", Brand: "Mastercard", Last4: "5555", Expiry: "01/27"})
	chosen := ui.NewSignal("")
	tt := show(t, func() { PaymentMethods(cards, chosen, PaymentMethodsOptions{}) }, 500, 400)
	swapUnderPress(t, tt, "Mastercard ending 5555", flip(cards))
	if chosen.Peek() == "v" {
		t.Error("PaymentMethods chose the card that slid in")
	}

	members := state(Member{ID: "a", Name: "Daniel Okafor", Email: "d@k.co", Role: "Admin"}, Member{ID: "b", Name: "Priya Nair", Email: "p@k.co", Role: "Editor"})
	tt = show(t, func() { TeamMembers(members, TeamMembersOptions{}) }, 500, 400)
	swapUnderPress(t, tt, "Remove Priya Nair", flip(members))
	if left := members.Peek(); len(left) == 1 && left[0].ID == "b" {
		t.Error("TeamMembers removed the row that slid in")
	}

	steps := state(Step{ID: "a", Title: "Add your logo"}, Step{ID: "b", Title: "Invite your team"})
	tt = show(t, func() { Onboarding(steps, OnboardingOptions{}) }, 500, 500)
	swapUnderPress(t, tt, "Invite your team", flip(steps))
	for _, it := range steps.Peek() {
		if it.ID == "a" && it.Done {
			t.Error("Onboarding ticked the row that slid in")
		}
	}

	settings := state(Setting{ID: "a", Title: "Show online status", Detail: "x"}, Setting{ID: "b", Title: "Share usage data", Detail: "y"})
	tt = show(t, func() { Privacy(settings, PrivacyOptions{}) }, 500, 400)
	swapUnderPress(t, tt, "Share usage data", flip(settings))
	for _, it := range settings.Peek() {
		if it.ID == "a" && it.On {
			t.Error("Privacy toggled the row that slid in")
		}
	}
}

func TestTeamRepeatsPanic(t *testing.T) {
	card := Card{ID: "a", Brand: "Visa", Last4: "4242", Expiry: "1/28"}
	role := Role{ID: "a", Name: "Admin", Description: "All"}
	named, twin := role, role
	named.ID, twin.Name = "b", "Editor"
	invite := Invite{ID: "a", Email: "a@k.co", Role: "R", Sent: "now"}
	org := Org{ID: "a", Name: "Kiln", Plan: "Free"}
	app := App{ID: "a", Name: "Slack", Access: "x", Since: "y"}
	event := AuditEvent{ID: "a", Actor: "Maya", Action: "x", Time: "now"}
	item := MenuItem{ID: "a", Label: "Profile", Icon: "user"}
	menu := func(items ...MenuItem) { AccountMenu("Maya", "m@k.co", items, func(string) {}, AccountMenuOptions{}) }
	for _, tc := range []struct {
		name, item string
		view       func()
	}{
		{"PaymentMethods", "a", func() { PaymentMethods([]Card{card, card}, ui.NewSignal(""), PaymentMethodsOptions{}) }},
		{"TeamMembers", "a", func() {
			TeamMembers(state(Member{ID: "a", Name: "A", Email: "a@k.co", Role: "R"}, Member{ID: "a", Name: "B", Email: "b@k.co", Role: "R"}), TeamMembersOptions{})
		}},
		{"RoleSelect", "Admin", func() { RoleSelect("Role", []Role{role, role}, ui.NewSignal("")) }},
		{"RoleSelect", "a", func() { RoleSelect("Role", []Role{role, twin}, ui.NewSignal("")) }},
		{"RoleSelect", "Admin", func() { RoleSelect("Role", []Role{role, named}, ui.NewSignal("")) }},
		{"PendingInvites", "a", func() { PendingInvites(state(invite, invite), PendingInvitesOptions{}) }},
		{"OrgSwitcher", "a", func() { OrgSwitcher([]Org{org, org}, ui.NewSignal("a"), OrgSwitcherOptions{}) }},
		{"NotifyPrefs", "a", func() {
			NotifyPrefs(state(Topic{ID: "a", Name: "Orders"}, Topic{ID: "a", Name: "Comments"}), NotifyPrefsOptions{})
		}},
		{"ConnectedApps", "a", func() { ConnectedApps(state(app, app), ConnectedAppsOptions{}) }},
		{"AuditLog", "a", func() { AuditLog([]AuditEvent{event, event}, AuditLogOptions{}) }},
		{"AccountMenu", "a", func() { menu(item, item) }},
	} {
		t.Run(tc.name+" "+tc.item, func(t *testing.T) { repeats(t, tc.name, tc.item, tc.view) })
	}
	panics(t, `account: AccountMenu item "signout" needs a label and icon, and signout is reserved`, func() {
		menu(MenuItem{ID: "signout", Label: "Out", Icon: "x"})
	})
	panics(t, `account: OrgSwitcher current "z" is not an organization`, func() {
		OrgSwitcher([]Org{org}, ui.NewSignal("z"), OrgSwitcherOptions{})
	})
	panics(t, `account: DataExport "" is ready without a URL`, func() {
		DataExport(ui.NewSignal(ExportReady), 1, DataExportOptions{})
	})
}

func TestOwnerStaysAndInvitesResendOnce(t *testing.T) {
	members := state(Member{ID: "a", Name: "Maya Chen", Email: "m@k.co", Role: "Owner", Owner: true})
	tt := show(t, func() { TeamMembers(members, TeamMembersOptions{}) }, 500, 300)
	if tt.HasText("Remove Maya Chen") {
		t.Error("the owner can be removed")
	}
	invites := state(Invite{ID: "a", Email: "jonas@berg.se", Role: "Editor", Sent: "now"})
	tt = show(t, func() { PendingInvites(invites, PendingInvitesOptions{}) }, 500, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Resend jonas@berg.se")
	uitest.Click(t, tt, "Resend jonas@berg.se")
	if !tt.HasExactText("Sent") {
		t.Errorf("no sent state: %q", tt.Texts())
	}
	uitest.Cues(t, before, sound.Send)
	uitest.Click(t, tt, "Revoke jonas@berg.se")
	uitest.Settles(t, tt, "row exit")
	if len(invites.Peek()) != 0 || !tt.HasExactText("No pending invites") {
		t.Errorf("revoke: %v %q", invites.Peek(), tt.Texts())
	}
}

func TestDangerZoneNeedsTypedName(t *testing.T) {
	action := ""
	tt := show(t, func() { DangerZone("kiln-co", func(a string) { action = a }, DangerZoneOptions{}) }, 500, 600)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Delete kiln-co")
	typed(t, tt, "Type kiln-co to confirm", "kiln")
	uitest.Click(t, tt, "Delete forever")
	if action != "" {
		t.Fatalf("deleted with a partial name: %q", action)
	}
	typed(t, tt, "Type kiln-co to confirm", "-co")
	uitest.Click(t, tt, "Delete forever")
	if action != "delete" {
		t.Errorf("action %q", action)
	}
	uitest.Cues(t, before, sound.Warning, sound.Delete)
}
