package agent

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProposedDiffOptions name the buttons and outcomes.
type ProposedDiffOptions struct {
	Apply, Reject, Applied, Rejected string
}

var (
	diffHead  = s.Of(across, s.Gap(8), s.Padding(8, 12))
	lineBase  = s.Of(s.Direction(s.Horizontal), s.Gap(8), s.Padding(0, 12))
	underline = s.Of(filled, s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	overline  = s.Of(filled, s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
)

// ProposedDiff shows a diff with Apply and Reject.
func ProposedDiff(path, diff string, decision *ui.Signal[Decision], o ProposedDiffOptions) ui.Element {
	bad := fmt.Sprintf("agent: ProposedDiff %q needs a path, a diff and a decision", path)
	if path == "" || diff == "" || decision == nil {
		panic(bad)
	}
	known(decision, bad)
	def(&o.Apply, "Apply")
	def(&o.Reject, "Reject")
	def(&o.Applied, "Applied")
	def(&o.Rejected, "Rejected")
	lines := strings.Split(strings.TrimRight(diff, "\n"), "\n")
	kinds := diffKinds(lines)
	added, removed := strings.Count(string(kinds), "+"), strings.Count(string(kinds), "-")
	root := kit.Card().Style(filled, s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(path)
	decide := func(d Decision, cue sound.Cue, event string, args ...any) func() {
		return func() {
			decision.Set(d)
			root.SetChanged()
			sound.Play(cue)
			kit.Log("ProposedDiff", event, args...)
		}
	}
	return root.Children(func() {
		ui.Row().BaseStyle(diffHead).Style(underline).Children(func() {
			glyph("file-code").Style(muted)
			ui.Text(path).Style(mono, rem(0.85), bold, restLine)
			kit.Numeric("+"+strconv.Itoa(added)).Style(rem(0.8), s.TextColor(s.Palette.Success))
			kit.Numeric("−"+strconv.Itoa(removed)).Style(rem(0.8), s.TextColor(s.Palette.Danger))
		})
		ui.Column().BaseStyle(s.Padding(4, 0)).Style(filled).Children(func() {
			for i, text := range lines {
				diffLine(i+1, text, kinds[i])
			}
		})
		ui.Row().BaseStyle(diffHead, s.Justify(s.End)).Style(overline).Children(func() {
			verdict(decision, o.Applied, o.Rejected, func() {
				textButton(o.Reject, 4, 12, quiet, s.Attr{}).OnClick(decide(Denied, sound.Close, "rejected"))
				textButton(o.Apply, 4, 12, solid, bold).OnClick(decide(Allowed, sound.Success, "applied", "added", added, "removed", removed))
			})
		})
	})
}

// diffLine is a numbered line, tinted if added or removed.
func diffLine(n int, text string, kind byte) {
	row, ink := ui.Row().BaseStyle(lineBase).Style(filled), s.Palette.Text
	switch kind {
	case '+':
		row.Style(s.Background(s.Palette.Success.Alpha(0.1)))
	case '-':
		row.Style(s.Background(s.Palette.Danger.Alpha(0.1)))
	default:
		ink = s.Palette.TextMuted
	}
	row.Children(func() {
		lineNumber(n)
		ui.Text(text).Style(mono, rem(0.8), flexible, s.TextColor(ink))
	})
}

// lineNumber is a code line's number.
func lineNumber(n int) {
	kit.Numeric(strconv.Itoa(n)).BaseStyle(s.Width(20)).Style(mono, rem(0.75), muted, kept)
}

// diffKinds marks added and removed lines; file headers stay plain.
func diffKinds(lines []string) []byte {
	out, inHunk := make([]byte, len(lines)), false
	for i, l := range lines {
		out[i] = ' '
		switch {
		case strings.HasPrefix(l, "@@"):
			inHunk = true
		case !inHunk && (strings.HasPrefix(l, "+++") || strings.HasPrefix(l, "---")):
		case strings.HasPrefix(l, "+"):
			out[i] = '+'
		case strings.HasPrefix(l, "-"):
			out[i] = '-'
		}
	}
	return out
}
