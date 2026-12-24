package choice

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestOption(t *testing.T) {
	plan := ui.NewSignal("free")
	changes, changed := count()
	tt := uitest.Open(t, func() {
		ui.Column().Children(func() {
			Option("Free plan", "free", plan).OnChange(changed)
			Option("Pro plan", "pro", plan).OnChange(changed)
		})
	}, 300, 200)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Pro plan")
	if plan.Peek() != "pro" || *changes != 1 {
		t.Errorf("pick gave %q after %d changes", plan.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Select)
	uitest.Settles(t, tt, "Option dot")
	before = uitest.Baseline()
	uitest.Click(t, tt, "Pro plan")
	if plan.Peek() != "pro" || *changes != 1 {
		t.Errorf("picking the picked option gave %q after %d changes", plan.Peek(), *changes)
	}
	uitest.Cues(t, before)
	rejects(t, `choice: Option "Free plan" needs a label and selection`, func() { Option("Free plan", "free", nil) })
	rejects(t, `choice: Option "" needs a label and selection`, func() { Option("", "free", plan) })
}
