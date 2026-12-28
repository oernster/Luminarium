package layout

import (
	"remarkablepro-common/ui/atlas"
)

// Collection is where the parts of the pages of this subject sit.
type Collection struct {
	Choose Choose
}

func (g *Geometry) collection() {
	g.Collection.Choose.place(g)
}

// Choose is where what the objects are chosen by sits: a set of places for each heading, in the
// order of application.ChoiceBy. Every is a page of the last of them, the museums.
type Choose struct {
	Of    []atlas.Options
	Words atlas.Column
	Every atlas.Options
}

// under is where what follows some choices starts.
func under(o atlas.Options, apart int) int { return o.Of[len(o.Of)-1].Max.Y + apart }

func (c *Choose) place(g *Geometry) {
	const top = atlas.PageTop
	x, w := g.Across()
	every := 2
	if g.Wide() {
		const (
			left, right, rightX = 1040, 1014, 1106
			tall, apart         = 90, 11
			ages, near          = 80, 10
			next, wordsDown     = 21, 56
		)
		families := atlas.OptionsOf(x, top, left, 3, 4, tall, apart)
		world := atlas.OptionsOf(x, under(families, next), left, 3, 3, tall, apart)
		centuries := atlas.OptionsOf(rightX, top, right, 4, 5, ages, near)
		c.Of = []atlas.Options{families, world, centuries, atlas.OptionsOf(rightX, under(centuries, next), right, 2, 5, tall, near)}
		c.Words = atlas.Column{X: x, Room: left, TitleY: under(world, wordsDown)}
		every++
	} else {
		const apart, next, wordsDown = 12, 20, 48
		y := top
		for _, h := range []struct{ across, rows, tall int }{{3, 4, 80}, {3, 3, 80}, {5, 4, 80}, {2, 3, 78}} {
			at := atlas.OptionsOf(x, y, w, h.across, h.rows, h.tall, apart)
			c.Of, y = append(c.Of, at), under(at, next)
		}
		c.Words = atlas.Column{X: x, Room: w, TitleY: y - next + wordsDown}
	}
	room := g.End() - top - atlas.HeadBar
	c.Every = atlas.OptionsFrom(x, top, w, every, room/(atlas.OptionTall+atlas.OptionGap))
}
