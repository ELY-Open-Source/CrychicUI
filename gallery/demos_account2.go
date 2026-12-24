package gallery

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/account"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var accountEntries2 = []Entry{
	{ID: 1246, Name: "PaymentMethods", Category: "account", Summary: "Cards with default mark; cue Select.", Demo: demoAccountPaymentMethods},
	{ID: 1247, Name: "TeamMembers", Category: "account", Summary: "Members with roles and remove; cue Delete.", Demo: demoAccountTeamMembers},
	{ID: 1248, Name: "RoleSelect", Category: "account", Summary: "Role with description; cue Select.", Demo: demoAccountRoleSelect},
	{ID: 1249, Name: "PendingInvites", Category: "account", Summary: "Invites with resend and revoke; cue Send.", Demo: demoAccountPendingInvites},
	{ID: 1250, Name: "OrgSwitcher", Category: "account", Summary: "Organizations with logos; cue Select.", Demo: demoAccountOrgSwitcher},
	{ID: 1251, Name: "DangerZone", Category: "account", Summary: "Delete account and transfer; cue Warning.", Demo: demoAccountDangerZone},
	{ID: 1252, Name: "DataExport", Category: "account", Summary: "Request export with status; cue Success.", Demo: demoAccountDataExport},
	{ID: 1253, Name: "Privacy", Category: "account", Summary: "Privacy toggles; cue Toggle.", Demo: demoAccountPrivacy},
	{ID: 1254, Name: "NotifyPrefs", Category: "account", Summary: "Email, push, SMS by topic; cue Toggle.", Demo: demoAccountNotifyPrefs},
	{ID: 1255, Name: "Appearance", Category: "account", Summary: "Theme and density choices; cue Select.", Demo: demoAccountAppearance},
	{ID: 1256, Name: "LanguagePrefs", Category: "account", Summary: "Language and region; cue Select.", Demo: demoAccountLanguagePrefs},
	{ID: 1257, Name: "Accessibility", Category: "account", Summary: "Motion, contrast, text size; cue Toggle.", Demo: demoAccountAccessibility},
	{ID: 1258, Name: "ConnectedApps", Category: "account", Summary: "Apps with disconnect; cue Close.", Demo: demoAccountConnectedApps},
	{ID: 1259, Name: "AuditLog", Category: "account", Summary: "Account events.", Demo: demoAccountAuditLog},
	{ID: 1260, Name: "Onboarding", Category: "account", Summary: "Getting started checklist; cue Toggle.", Demo: demoAccountOnboarding},
	{ID: 1261, Name: "Welcome", Category: "account", Summary: "Welcome screen with next; cue Tap.", Demo: demoAccountWelcome},
	{ID: 1262, Name: "VerifyBanner", Category: "account", Summary: "Verify email banner with resend; cue Send.", Demo: demoAccountVerifyBanner},
	{ID: 1263, Name: "AccountMenu", Category: "account", Summary: "Avatar menu with sign out; cue Open.", Demo: demoAccountAccountMenu},
	{ID: 1264, Name: "Lockout", Category: "account", Summary: "Too many attempts with countdown.", Demo: demoAccountLockout},
	{ID: 1265, Name: "SignOut", Category: "account", Summary: "Signed out state with sign in; cue Tap.", Demo: demoAccountSignOut},
}

func init() { register(accountEntries2...) }

func demoAccountPaymentMethods(log func(string)) {
	chosen := ui.NewSignal("visa")
	cards := []account.Card{{ID: "visa", Brand: "Visa", Last4: "4242", Expiry: "08/28"},
		{ID: "mastercard", Brand: "Mastercard", Last4: "5555", Expiry: "01/27"},
		{ID: "amex", Brand: "Amex", Last4: "0005", Expiry: "11/29"}}
	ui.Column().Style(s.Width(420)).Children(func() {
		account.PaymentMethods(cards, chosen, account.PaymentMethodsOptions{}).OnChange(func() { log("default " + chosen.Peek()) })
	})
}

func demoAccountTeamMembers(log func(string)) {
	members := ui.NewSignalFunc([]account.Member{
		{ID: "maya", Name: "Maya Chen", Email: "maya.chen@kiln.co", Role: "Owner", Owner: true},
		{ID: "daniel", Name: "Daniel Okafor", Email: "daniel@kiln.co", Role: "Admin"},
		{ID: "priya", Name: "Priya Nair", Email: "priya@kiln.co", Role: "Editor"},
		{ID: "lucas", Name: "Lucas Martin", Email: "lucas@kiln.co", Role: "Viewer"},
		{ID: "sofia", Name: "Sofia Rossi", Email: "sofia@kiln.co", Role: "Editor"},
	}, slices.Equal)
	ui.Column().Style(s.Width(460)).Children(func() {
		account.TeamMembers(members, account.TeamMembersOptions{}).OnChange(func() { log("members " + fmt.Sprint(len(members.Peek()))) })
	})
}

func demoAccountRoleSelect(log func(string)) {
	chosen := ui.NewSignal("editor")
	roles := []account.Role{{ID: "admin", Name: "Admin", Icon: "shield", Description: "Full access, including billing and team settings."},
		{ID: "editor", Name: "Editor", Icon: "pencil", Description: "Create and edit products, posts and pages."},
		{ID: "viewer", Name: "Viewer", Icon: "eye", Description: "Read-only access to everything in the studio."}}
	ui.Column().Style(s.Width(420)).Children(func() {
		account.RoleSelect("Role for Jonas Berg", roles, chosen).OnChange(func() { log("role " + chosen.Peek()) })
	})
}

func demoAccountPendingInvites(log func(string)) {
	invites := ui.NewSignalFunc([]account.Invite{{ID: "jonas", Email: "jonas@bergfurniture.se", Role: "Editor", Sent: "2 days ago"},
		{ID: "ana", Email: "ana.lima@kiln.co", Role: "Viewer", Sent: "yesterday"},
		{ID: "noah", Email: "noah.kim@kiln.co", Role: "Admin", Sent: "5 minutes ago"}}, slices.Equal)
	left := len(invites.Peek())
	ui.Column().Style(s.Width(460)).Children(func() {
		account.PendingInvites(invites, account.PendingInvitesOptions{}).OnChange(func() {
			if n := len(invites.Peek()); n != left {
				left = n
				log("invites " + fmt.Sprint(n))
			} else {
				log("resent")
			}
		})
	})
}

func demoAccountOrgSwitcher(log func(string)) {
	current := ui.NewSignal("kiln")
	orgs := []account.Org{{ID: "kiln", Name: "Kiln & Co.", Plan: "Studio plan · 5 seats"},
		{ID: "berg", Name: "Berg Furniture", Plan: "Pro plan · 12 seats"},
		{ID: "potters", Name: "Studio Potters", Plan: "Free plan"}}
	ui.Column().Style(s.Width(340)).Children(func() {
		account.OrgSwitcher(orgs, current, account.OrgSwitcherOptions{}).OnChange(func() { log("org " + current.Peek()) })
	})
}

func demoAccountDangerZone(log func(string)) {
	ui.Column().Style(s.Width(460)).Children(func() {
		account.DangerZone("kiln-co", func(action string) { log("action " + action) }, account.DangerZoneOptions{})
	})
}

func demoAccountDataExport(log func(string)) {
	status, progress := ui.NewSignal(account.ExportIdle), ui.NewSignal(0.0)
	c, stop := ui.Current(), func() {}
	ui.OnCleanup(func() { stop() })
	var started time.Time
	var tick func()
	tick = func() {
		progress.Set(min(1, float64(c.Now().Sub(started))/float64(4*time.Second)))
		if progress.Peek() >= 1 {
			status.Set(account.ExportReady)
			return
		}
		stop = c.After(100*time.Millisecond, tick)
	}
	report := func() { log("status " + fmt.Sprint(int(status.Peek()))) }
	ui.Column().Style(s.Width(420)).Children(func() {
		account.DataExport(status, progress, account.DataExportOptions{
			URL:        func() string { return "https://kiln.co/exports/maya-chen-2026-10-25.zip" },
			OnDownload: report,
		}).OnChange(func() {
			started = c.Now()
			tick()
			report()
		})
	})
}

func demoAccountPrivacy(log func(string)) {
	settings := ui.NewSignalFunc([]account.Setting{
		{ID: "search", Title: "Show profile in search", Detail: "Search engines can list your public shop.", Icon: "globe", On: true},
		{ID: "online", Title: "Show online status", Detail: "Teammates see when you are active.", Icon: "eye", On: true},
		{ID: "usage", Title: "Share usage data", Detail: "Help improve Kiln & Co. with anonymous stats.", Icon: "activity"},
		{ID: "ads", Title: "Personalized offers", Detail: "Tailor partner offers to your shop.", Icon: "megaphone"},
	}, slices.Equal)
	ui.Column().Style(s.Width(440)).Children(func() {
		account.Privacy(settings, account.PrivacyOptions{}).OnChange(func() {
			on := 0
			for _, it := range settings.Peek() {
				if it.On {
					on++
				}
			}
			log("on " + fmt.Sprint(on))
		})
	})
}

func demoAccountNotifyPrefs(log func(string)) {
	topics := ui.NewSignalFunc([]account.Topic{
		{ID: "orders", Name: "Orders", Detail: "New orders and refunds", Email: true, Push: true},
		{ID: "comments", Name: "Comments", Detail: "Replies and mentions", Push: true},
		{ID: "updates", Name: "Product updates", Detail: "Release notes, once a month", Email: true},
		{ID: "security", Name: "Security alerts", Detail: "Sign-ins and password changes", Email: true, Push: true, SMS: true},
	}, slices.Equal)
	ui.Column().Style(s.Width(460)).Children(func() {
		account.NotifyPrefs(topics, account.NotifyPrefsOptions{}).OnChange(func() {
			n := 0
			for _, tp := range topics.Peek() {
				for _, on := range []bool{tp.Email, tp.Push, tp.SMS} {
					if on {
						n++
					}
				}
			}
			log("channels " + fmt.Sprint(n))
		})
	})
}

func demoAccountAppearance(log func(string)) {
	mode, density := ui.NewSignal(account.ThemeSystem), ui.NewSignal(account.DensityComfortable)
	ui.Column().Style(s.Width(440)).Children(func() {
		account.Appearance(mode, density, account.AppearanceOptions{}).OnChange(func() {
			log(fmt.Sprintf("theme %d density %d", mode.Peek(), density.Peek()))
		})
	})
}

func demoAccountLanguagePrefs(log func(string)) {
	lang, region := ui.NewSignal("English (US)"), ui.NewSignal("United States")
	langs := []string{"English (US)", "English (UK)", "Deutsch", "Español", "Français", "日本語"}
	regions := []string{"United States", "United Kingdom", "Germany", "Spain", "France", "Japan"}
	ui.Column().Style(s.Width(420)).Children(func() {
		account.LanguagePrefs(langs, lang, regions, region, account.LanguagePrefsOptions{}).OnChange(func() {
			log("language " + lang.Peek() + " region " + region.Peek())
		})
	})
}

func demoAccountAccessibility(log func(string)) {
	value := ui.NewSignal(account.A11y{TextSize: 1})
	ui.Column().Style(s.Width(420)).Children(func() {
		account.Accessibility(value, account.AccessibilityOptions{}).OnChange(func() {
			v := value.Peek()
			log(fmt.Sprintf("motion %v contrast %v size %d", v.ReduceMotion, v.HighContrast, v.TextSize))
		})
	})
}

func demoAccountConnectedApps(log func(string)) {
	apps := ui.NewSignalFunc([]account.App{
		{ID: "slack", Name: "Slack", Access: "Posts order alerts", Since: "Since Mar 2", Icon: "message-square"},
		{ID: "drive", Name: "Google Drive", Access: "Reads and writes files", Since: "Since Jan 14", Icon: "hard-drive"},
		{ID: "shopify", Name: "Shopify", Access: "Syncs products and stock", Since: "Since Sep 30", Icon: "shopping-bag"},
		{ID: "figma", Name: "Figma", Access: "Views design files", Since: "Since Jun 8", Icon: "pen-tool"},
	}, slices.Equal)
	ui.Column().Style(s.Width(460)).Children(func() {
		account.ConnectedApps(apps, account.ConnectedAppsOptions{}).OnChange(func() { log("apps " + fmt.Sprint(len(apps.Peek()))) })
	})
}

func demoAccountAuditLog(log func(string)) {
	events := []account.AuditEvent{
		{ID: "e5", Actor: "Maya Chen", Action: "signed in from Portland, OR", Time: "Today, 09:12", Kind: account.AuditSignIn},
		{ID: "e4", Actor: "Maya Chen", Action: "turned on two-step verification", Time: "Yesterday, 18:40", Kind: account.AuditSecurity},
		{ID: "e3", Actor: "Daniel Okafor", Action: "changed the shop name to Kiln & Co.", Time: "Oct 22, 14:05", Kind: account.AuditChange},
		{ID: "e2", Actor: "Maya Chen", Action: "upgraded to the Studio plan", Time: "Oct 12, 10:31", Kind: account.AuditBilling},
		{ID: "e1", Actor: "Priya Nair", Action: "signed in from Seattle, WA", Time: "Oct 11, 08:57", Kind: account.AuditSignIn},
	}
	ui.Column().Style(s.Width(440)).Children(func() { account.AuditLog(events, account.AuditLogOptions{}) })
}

func demoAccountOnboarding(log func(string)) {
	steps := ui.NewSignalFunc([]account.Step{
		{ID: "logo", Title: "Add your logo", Detail: "Shown on receipts and your shop header.", Done: true},
		{ID: "product", Title: "Create your first product", Done: true},
		{ID: "payment", Title: "Connect a payment method", Detail: "Get paid out every Friday."},
		{ID: "team", Title: "Invite your team"},
		{ID: "publish", Title: "Publish your shop"},
	}, slices.Equal)
	ui.Column().Style(s.Width(420)).Children(func() {
		account.Onboarding(steps, account.OnboardingOptions{}).OnChange(func() {
			n := 0
			for _, it := range steps.Peek() {
				if it.Done {
					n++
				}
			}
			log("done " + fmt.Sprint(n))
		})
	})
}

func demoAccountWelcome(log func(string)) {
	page := ui.NewSignal(0)
	slides := []account.Slide{
		{Icon: "sparkles", Title: "Welcome to Kiln & Co.", Text: "Your studio's shop, orders and team in one place."},
		{Icon: "package", Title: "Add your products", Text: "Photos, prices and stock in a few taps."},
		{Icon: "users", Title: "Bring your team", Text: "Invite makers and give each the right role."},
	}
	ui.Column().Style(s.Width(400)).Children(func() {
		account.Welcome(slides, page, account.WelcomeOptions{}).OnChange(func() { log("page " + fmt.Sprint(page.Peek())) })
	})
}

func demoAccountVerifyBanner(log func(string)) {
	resent := ui.NewSignal(0)
	ui.Column().Style(s.Width(460)).Children(func() {
		account.VerifyBanner("maya.chen@kiln.co", resent, account.VerifyBannerOptions{}).OnChange(func() {
			log("resent " + fmt.Sprint(resent.Peek()))
		})
	})
}

func demoAccountAccountMenu(log func(string)) {
	items := []account.MenuItem{{ID: "profile", Label: "Profile", Icon: "user-round"}, {ID: "settings", Label: "Settings", Icon: "settings"},
		{ID: "billing", Label: "Billing", Icon: "credit-card"}, {ID: "shortcuts", Label: "Keyboard shortcuts", Icon: "keyboard"}}
	ui.Column().Style(s.Width(360), s.Align(s.End)).Children(func() {
		account.AccountMenu("Maya Chen", "maya.chen@kiln.co", items, func(id string) { log("chose " + id) }, account.AccountMenuOptions{})
	})
}

func demoAccountLockout(log func(string)) {
	from := ui.Untrack(ui.Current().Now).Add(-time.Minute)
	ui.Column().Style(s.Width(380)).Children(func() {
		account.Lockout(from, from.Add(5*time.Minute), account.LockoutOptions{})
	})
}

func demoAccountSignOut(log func(string)) {
	ui.Column().Style(s.Width(380)).Children(func() {
		account.SignOut("Maya", func() { log("signin") }, account.SignOutOptions{})
	})
}
