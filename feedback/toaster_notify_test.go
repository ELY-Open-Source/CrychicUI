package feedback

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// Steps: +A adds, ~A adds briefly, -A closes, dot waits.
func TestToasterNotifiesNewToastsOnly(t *testing.T) {
	ran := 0
	for _, tc := range []struct {
		name  string
		steps []string
		want  int
	}{
		{"repeated alone", []string{"+A", ".", "+A", ".", "+A"}, 1},
		{"repeated at once", []string{"+A", "+A"}, 1},
		{"repeated in the middle", []string{"+A", "+B", "+C", ".", "+B", "."}, 3},
		{"repeated last of three", []string{"+A", "+B", "+C", ".", "+C", "."}, 3},
		{"repeated first of three", []string{"+A", "+B", "+C", ".", "+A", "."}, 3},
		{"closed, added again", []string{"+A", ".", "-A", "+A"}, 2},
		{"closed, added again late", []string{"+A", ".", "-A", ".", "+A"}, 2},
		{"last closed, added again", []string{"+A", "+B", "+C", ".", "-C", "+C"}, 4},
		{"hidden, back", []string{"+A", "+B", "+C", "+D", ".", "-C", "."}, 4},
		{"hidden, back at once", []string{"+A", "+B", "+C", ".", "+D", "-D", "."}, 4},
		{"two hidden, back", []string{"+A", "+B", "+C", "+D", "+E", ".", "-D", ".", "-E", "."}, 5},
		{"hidden, repeated there, back", []string{"+A", "+B", "+C", "+D", ".", "+A", ".", "-C", "."}, 4},
		{"hidden, back, repeated", []string{"+A", "+B", "+C", "+D", ".", "-D", ".", "+A", "."}, 4},
		{"hidden, back, closed, added again", []string{"+A", "+B", "+C", "+D", "-D", "-A", ".", "+A"}, 5},
		{"closed while hidden, added again", []string{"+A", "+B", "+C", "+D", ".", "-A", "+A", "."}, 5},
		{"timed out while hidden, added again", []string{"~A", "+B", "+C", "+D", ".", ".", ".", ".", ".", ".", "+A", "."}, 5},
		{"closed while hidden, added into room", []string{"+A", "+B", "+C", "+D", ".", "-A", "-B", ".", "+A", "."}, 5},
		{"all closed, added again", []string{"+A", "+B", "+C", "+D", ".", "-", ".", "+A"}, 5},
	} {
		for _, still := range []bool{false, true} {
			name := tc.name
			if still {
				name += ", Reduce Motion"
			}
			t.Run(name, func(t *testing.T) {
				ran++
				tt, show, end := toasts(t, ToasterOptions{})
				tt.SetReduceMotion(still)
				before := uitest.Baseline()
				for _, step := range tc.steps {
					switch id := step[1:]; step[0] {
					case '+':
						show(ui.Toast{ID: id, Title: "Toast " + id, Timeout: -1})
					case '~':
						show(ui.Toast{ID: id, Title: "Toast " + id})
					case '-':
						end(id)
					case '.':
						tt.Advance(time.Second)
					}
				}
				tt.Advance(time.Second)
				want := make([]sound.Cue, tc.want)
				for i := range want {
					want[i] = sound.Notify
				}
				uitest.Cues(t, before, want...)
			})
		}
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}
