package code

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	commitBase = s.Of(across, s.Gap(12), s.Padding(10, 8, 10, 12))
	hashBase   = s.Of(across, fixed, s.Gap(6), s.Padding(2, 8))
	accentTint = s.Of(s.Background(s.Palette.Accent.Alpha(0.1)), s.TextColor(s.Palette.Accent))
)

// CommitOptions are the copy knobs of Commit.
type CommitOptions struct {
	Copy string
	// Committed words the meta line, "%s" taking author then age.
	Committed string
	FormatAge func(age time.Duration) string
	// OnCopy runs once the hash is on the clipboard.
	OnCopy func()
}

// Commit is an author, message, age and hash; cue Pop.
func Commit(hash, message, author string, at time.Time, o CommitOptions) ui.Element {
	if hash == "" || message == "" || author == "" || at.IsZero() {
		panic(fmt.Sprintf("code: Commit %q needs a hash, message, author and time", hash))
	}
	def(&o.Copy, "Copy hash")
	def(&o.Committed, "%s committed %s")
	if o.FormatAge == nil {
		o.FormatAge = age
	}
	c := ui.Current()
	root := kit.Card().BaseStyle(commitBase).Style(fill).Role(ui.RoleGroup).Label(message)
	return kit.Arrive(root, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
		display.Avatar(author, nil).Style(square(32), font(0.75))
		ui.Column().BaseStyle(fileText).Style(grows).Children(func() {
			ui.Text(message).Style(bold, fill, single, font(0.9))
			kit.Muted(fmt.Sprintf(o.Committed, author, o.FormatAge(c.Now().Sub(at)))).Style(single, font(0.75))
		})
		ui.Row().BaseStyle(hashBase).Style(rounded(), accentTint).Children(func() {
			ui.Icon(iconCommit).Style(square(14))
			ui.Text(short(hash)).Style(mono, fixed, font(0.8))
		})
		button.CopyButton(o.Copy, hash, button.CopyButtonOptions{OnCopy: o.OnCopy})
	})
}

// short is the seven-rune hash prefix.
func short(hash string) string {
	r := []rune(hash)
	if len(r) > 7 {
		return string(r[:7])
	}
	return hash
}
