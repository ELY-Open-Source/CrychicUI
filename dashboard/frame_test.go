package dashboard

import (
	"math"
	"strings"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestWidgetFrameMenuSurvivesNote(t *testing.T) {
	note, changes := ui.NewSignal(""), 0
	tt := open(t, func() {
		WidgetFrame("Signups", WidgetFrameOptions{Note: note.Get}, func() { ui.Text("1,246") }).OnChange(func() { changes++ })
	}, 500, 300)
	uitest.Click(t, tt, "Widget actions")
	note.Set("Updated 2m ago")
	tt.Frame()
	shows(t, tt, "Updated 2m ago")
	if err := tt.ChooseMenuItem("Refresh"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if changes != 1 {
		t.Errorf("refresh after a note: %d changes, want 1", changes)
	}
}

func TestMRRNetIsExact(t *testing.T) {
	for _, tc := range []struct {
		new, expansion, churn float64
		want                  string
	}{
		{1 << 53, 1, 1 << 53, "Net new +USD 1.00"},
		{1e308, 1e308, 1e308, "Net new +USD"},
	} {
		tt := uitest.Open(t, uitest.Padded(func() { MRR(1000, tc.new, tc.expansion, tc.churn, "USD", MRROptions{}) }), 500, 400)
		tt.Frame()
		found := false
		for _, s := range tt.Texts() {
			if strings.HasPrefix(s, tc.want) {
				found = true
			}
		}
		if !found {
			t.Errorf("MRR %g+%g-%g: texts %q, want %q", tc.new, tc.expansion, tc.churn, tt.Texts(), tc.want)
		}
	}
	panicsSaying(t, `"MRR" net overflows`, func() { MRR(0, math.MaxFloat64, math.MaxFloat64, 0, "USD", MRROptions{}) })
}

func TestWidgetFramePanicNamesTitle(t *testing.T) {
	panicsSaying(t, `"Revenue"`, func() { WidgetFrame("Revenue", WidgetFrameOptions{}, nil) })
}
