package game

import (
	"fmt"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Rarity grades an item.
type Rarity int

const (
	Common Rarity = iota
	Uncommon
	Rare
	Epic
	Legendary
)

// rarityInks returns the color of each grade.
func rarityInks() func(Rarity) s.Color {
	epic := blend(s.Palette.Accent, s.Palette.Danger, 0.5)
	return func(r Rarity) s.Color {
		if r == Epic {
			return epic()
		}
		return [...]s.Color{s.Palette.TextMuted, s.Palette.Success, s.Palette.Accent, {}, s.Palette.Warning}[r]
	}
}

func validRarity(component, label string, r Rarity) {
	if r < Common || r > Legendary {
		panic(fmt.Sprintf("game: %s %q rarity %d is not Common to Legendary", component, label, r))
	}
}

// Suit is a playing card suit.
type Suit int

const (
	SuitSpades Suit = iota
	SuitHearts
	SuitDiamonds
	SuitClubs
)

// Card is one playing card; Rank is printed, as "Q".
type Card struct {
	ID, Rank string
	Suit     Suit
}

func validCard(component string, k Card) {
	if strings.TrimSpace(k.Rank) == "" || k.Suit < SuitSpades || k.Suit > SuitClubs {
		panic(fmt.Sprintf("game: %s card %q needs a rank and a suit", component, k.Rank))
	}
}

func suitMark(s Suit) string { return [...]string{"spade", "heart", "diamond", "club"}[s] }

func suitInk(k Suit) s.Color {
	if k == SuitHearts || k == SuitDiamonds {
		return s.Palette.Danger
	}
	return s.Palette.Text
}

// suitNames fills in the default words.
func suitNames(suits *[4]string) {
	for i, name := range [...]string{"spades", "hearts", "diamonds", "clubs"} {
		def(&suits[i], name)
	}
}

// face is a card's front, units spaces wide.
func face(k func() Card, units float32) {
	mark := func() string { return suitMark(k().Suit) }
	pip := func(share float32) { glyph(mark, 16).Style(s.Size(kit.Space(units * share))) }
	ui.Column().Style(filled, s.Height(s.Fill), s.Align(s.Start), s.Padding(kit.Space(units*0.06)),
		s.TextColor(func() s.Color { return suitInk(k().Suit) })).Children(func() {
		ui.Column().Style(kept, s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return k().Rank }).Style(s.FontSize(kit.Space(units*0.2)), bold, kept)
			pip(0.14)
		})
		ui.Box().Style(centered, s.Grow(1), filled).Children(func() { pip(0.38) })
	})
}

// back is a card's patterned back.
func back() {
	ui.Box().BaseStyle(s.Padding(4)).Style(filled, s.Height(s.Fill)).Children(func() {
		b := ui.Box().Style(centered, filled, s.Height(s.Fill), s.Radius(kit.Radius(0.6)), s.Background(s.Palette.Accent))
		b.Draw(func(p *ui.Painter, r ui.Rect) {
			step := p.Theme().Space(2)
			kit.Inside(p.Theme().Radius*0.6, func(p *ui.Painter, r ui.Rect) {
				for y := r.Y + step/2; y < r.Y+r.H; y += step {
					for x := r.X + step/2; x < r.X+r.W; x += step {
						p.FillPath(ring(x, y, step*0.18), s.Palette.AccentText.Alpha(0.35))
					}
				}
			})(p, r)
		})
		b.Children(func() { glyph("sparkles", 20).Style(inked(s.Palette.AccentText)) })
	})
}
