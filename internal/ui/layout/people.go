package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// People is where the parts of the pages of the people and the institutions sit.
type People struct {
	All      image.Rectangle // of the list, whose rows each have two
	Apart    int             // between the two
	HouseRow int             // how high the row of two institutions is
	Portrait int             // how wide a portrait in the list is
	Person   Person
}

// Person is where the parts of the page of one of them sit. Its moments stand beside its words in
// Moments, else under them in rows so high; where there are none its words have the whole width.
type Person struct {
	X, Room  int
	Photo    image.Rectangle
	Aside    int // from the portrait to the words
	Left     int // how wide the words are beside its moments
	Moments  image.Rectangle
	Row      int // how high the row of a moment is under the words; 0 beside them
	RowLeast int
	Leads    atlas.Leads
}

func (g *Geometry) people() {
	const (
		over, apart                = 8, 40
		wideHouse, tallHouse       = 138, 176
		widePortrait, tallPortrait = 150, 220
		wide, wideTall             = 330, 446
		narrow, narrowTall         = 320, 432
		left, aside, row, least    = 1250, 36, 78, 60
	)
	all := g.Page(atlas.PageTop)
	all.Max.Y += over
	x, w := g.Across()
	p := People{All: all, Apart: apart, HouseRow: wideHouse, Portrait: widePortrait}
	one := Person{X: x, Room: w, Photo: rect(x, atlas.PageTop, wide, wideTall), Aside: aside, Left: left, Leads: g.Leads(x, w)}
	one.Moments = image.Rect(x+left+apart, atlas.PageTop, x+w, g.End())
	if !g.Wide() {
		p.HouseRow, p.Portrait = tallHouse, tallPortrait
		one.Photo, one.Left, one.Row, one.RowLeast = rect(x, atlas.PageTop, narrow, narrowTall), w, row, least
		one.Moments = all
	}
	p.Person = one
	g.People = p
}
