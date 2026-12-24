package marketing

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChangeKind sorts a release note.
type ChangeKind int

const (
	ChangeNew ChangeKind = iota
	ChangeImproved
	ChangeFixed
)

// Change is one release note.
type Change struct {
	ID   string
	Kind ChangeKind
	Text string
}

// Release is one version's notes.
type Release struct {
	ID, Version, Title string
	Date               time.Time
	Changes            []Change
}

// ChangelogOptions word the log; Kinds name New, Improved, Fixed.
type ChangelogOptions struct {
	Title, Date, Latest string
	Kinds               [3]string
}

// Changelog lists release notes, newest first.
func Changelog(releases []Release, o ChangelogOptions) ui.Element {
	def(&o.Date, "Jan 2, 2006")
	def(&o.Latest, "Latest")
	for i, d := range [3]string{"New", "Improved", "Fixed"} {
		def(&o.Kinds[i], d)
	}
	if len(releases) == 0 {
		panic(fmt.Sprintf("marketing: Changelog %q needs releases", o.Title))
	}
	for _, r := range releases {
		if r.Date.IsZero() || len(r.Changes) == 0 {
			panic(fmt.Sprintf("marketing: Changelog release %q needs a date and changes", r.Version))
		}
		for _, ch := range r.Changes {
			if ch.Kind < ChangeNew || ch.Kind > ChangeFixed || blank(ch.Text) {
				panic(fmt.Sprintf("marketing: Changelog release %q has a change without a known kind or text", r.Version))
			}
		}
		kit.Unique(r.Changes, func(ch Change) string { return ch.ID }, fmt.Sprintf("marketing: Changelog %q", r.Version))
	}
	distinct("Changelog", o.Title, releases, func(r Release) string { return r.Version }, func(r Release) string { return r.ID })
	return section(16).Children(func() {
		heading(always(o.Title), "")
		ui.Column().BaseStyle(s.Gap(12)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			for i, r := range releases {
				row := surface(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(16), s.Padding(16))
				arrive(row).Children(func() { releaseRow(r, i == 0, o) })
			}
		})
	})
}

// releaseRow is a version and date beside its changes.
func releaseRow(r Release, latest bool, o ChangelogOptions) {
	ui.Column().BaseStyle(s.Width(88), s.Gap(4)).Style(kept).Children(func() {
		ink := s.Palette.TextMuted
		if latest {
			ink = s.Palette.Accent
		}
		ui.Box().BaseStyle(across, s.MaxWidth(88), s.Padding(1, 8)).
			Style(s.AlignSelf(s.Start), s.MinWidth(0), pill, s.Background(ink.Alpha(0.12))).
			Children(func() { say(r.Version, 0.7, bold, line, s.TextColor(ink)) })
		mute(r.Date.Format(o.Date), 0.72, fullLine)
		if latest {
			say(o.Latest, 0.68, bold, accented, fullLine)
		}
	})
	ui.Column().BaseStyle(s.Gap(8)).Style(flexible).Children(func() {
		if r.Title != "" {
			say(r.Title, 0.92, bold, filled)
		}
		for _, ch := range r.Changes {
			ink := [3]s.Color{s.Palette.Success, s.Palette.Accent, s.Palette.Warning}[ch.Kind]
			ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(8)).Style(filled).Children(func() {
				say(o.Kinds[ch.Kind], 0.66, bold, kept, line, pill, s.TextAlign(s.Center), s.TextColor(ink), s.Background(ink.Alpha(0.12))).
					BaseStyle(s.Width(72), s.Padding(2, 4))
				say(ch.Text, 0.8, flexible)
			})
		}
	})
}
