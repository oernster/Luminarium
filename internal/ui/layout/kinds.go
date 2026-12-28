package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
)

// Kinds is where the parts of the pages of the light sources and of the displays sit.
type Kinds struct {
	Across, FamilyAcross int // tiles in a row of families; in a row of kinds
	GivesY               int // the baseline of how a family gives light
	Kind                 Kind
	Mechanism            Mechanism
	Beside               KindsBeside
	Pick                 atlas.Picking
}

// KindsBeside is where the kinds side by side stand: Lines of a drawing's name have room under it; Says is
// the sentence under the rows.
type KindsBeside struct {
	atlas.Abreast
	Lines int
	Says  atlas.Column
}

// Kind is the page of one kind: the box of its picture, which is another where that has both a
// drawing and a photograph, how wide the photograph's part is then, the heading of its figures where
// that has a place of its own and how many ways to other pages stand in a row and one over another.
type Kind struct {
	One, Both    KindPlate
	Beside       int
	FiguresY     int // 0 where they follow the words
	Ways         int
	MostRows     int
	What, Values atlas.Column // of a figure: from the page's edge
	Terms        atlas.Column // no room where they stand under the value
}

// KindPlate is the box of a picture with the facts beside it or under it; Names is how much of their
// room their names take.
type KindPlate struct {
	Box   image.Rectangle
	Facts atlas.Column
	Names int
}

// Mechanism is the page of one: the box of its drawing, the column of its stages, how many of those
// and of the ways to other pages stand in a row and where the strip of buttons is parted.
type Mechanism struct {
	Plate          image.Rectangle
	Side           atlas.Column // TitleY is its top
	Stages, Ways   int          // in a row
	WayRows        int
	Split          int
	Left, Right    int // what the names of the parts take of the box
	NamesL, NamesR int // the longest line of a name on each side
}

// displayFamilies is how many families there are to pick from.
const displayFamilies = 8

func (g *Geometry) kinds() {
	x, w := g.Across()
	k := &g.Kinds
	k.GivesY = 194
	k.beside(*g)
	if g.Wide() {
		k.Across, k.FamilyAcross = 4, 4
		k.Kind = Kind{
			One:      KindPlate{Box: rect(x, atlas.PageTop, 1040, 624), Facts: atlas.Column{X: 1116, Room: 1004, TitleY: 190}, Names: 246},
			Both:     KindPlate{Box: rect(x, atlas.PageTop, 1290, 624), Facts: atlas.Column{X: 1366, Room: 754, TitleY: 190}, Names: 246},
			Beside:   372,
			FiguresY: 792, Ways: 3, MostRows: 2,
			What: atlas.Column{X: 4, Room: 350}, Values: atlas.Column{X: 370, Room: 580}, Terms: atlas.Column{X: 970, Room: w - 974},
		}
		k.Mechanism = Mechanism{
			Plate: rect(x, atlas.PageTop, 1300, 1112), Side: atlas.Column{X: 1376, Room: 744, TitleY: atlas.PageTop},
			Stages: 1, Ways: 1, WayRows: 3, Split: 1340, Left: 344, Right: 250, NamesL: 262, NamesR: 172,
		}
		return
	}
	k.Across, k.FamilyAcross = 3, 3
	plate := KindPlate{Box: rect(x, atlas.PageTop, w, 500), Facts: atlas.Column{X: x, Room: w, TitleY: 696}, Names: 300}
	k.Kind = Kind{
		One: plate, Both: plate, Beside: 440,
		Ways: 2, MostRows: 3,
		What: atlas.Column{X: 4, Room: 340}, Values: atlas.Column{X: 360, Room: w - 364},
	}
	k.Mechanism = Mechanism{
		Plate: rect(x, atlas.PageTop, w, 1040), Side: atlas.Column{X: x, Room: w, TitleY: 1206},
		Stages: 2, Ways: 2, WayRows: 2, Split: 700, Left: 380, Right: 330, NamesL: 285, NamesR: 200,
	}
}

// beside sets the kinds side by side and those to pick from. The names of their families, with how many
// each has, ask for more room than a fifth of a page or a third.
func (k *Kinds) beside(g Geometry) {
	x, w := g.Across()
	photo, air, lines, across := 266, 24, 1, 4
	says := 62 // from the end of the rows to that of the page
	if !g.Wide() {
		photo, air, lines, across, says = 414, 40, 2, 2, 104
	}
	const down, tall, wider = 44, 96, 16 // wider: the longest name of a row has one line
	k.Beside = KindsBeside{Abreast: g.Abreast(application.MostBeside, photo, air), Lines: lines}
	k.Beside.Foot -= says
	k.Beside.Side.Max.X += wider
	k.Beside.Heads = atlas.Grid(rect(k.Beside.Side.Max.X, atlas.PageTop, x+w-k.Beside.Side.Max.X, photo), application.MostBeside, 1, 0)
	k.Beside.Says = atlas.Column{X: x, Room: w, TitleY: k.Beside.Foot + down}
	k.Pick = g.Picking(displayFamilies)
	rows := (displayFamilies + across - 1) / across
	groups := rect(x, k.Pick.Groups[0].Min.Y, w, rows*(tall+TileGap)-TileGap)
	k.Pick.Groups = atlas.Grid(groups, across, rows, TileGap)
	cards, last := k.Pick.Cards[0].Union(k.Pick.Cards[len(k.Pick.Cards)-1]), groups.Max.Y+TileGap+TileGap/2
	abreast := 0
	for _, c := range k.Pick.Cards {
		if c.Min.Y == cards.Min.Y {
			abreast++
		}
	}
	cards.Min.Y = last
	k.Pick.Cards = atlas.Grid(cards, abreast, len(k.Pick.Cards)/abreast, TileGap)
}

// TileGap is the space between two tiles.
const TileGap = 16

// Tiles are so many places, so many in a row, from top to the end of a page, with what is left of
// the last row. There is always some.
func (g Geometry) Tiles(n, across, top int) (tiles []image.Rectangle, left image.Rectangle) {
	x, w := g.Across()
	all := atlas.Grid(image.Rect(x, top, x+w, g.End()), across, n/across+1, TileGap)
	return all[:n], image.Rect(all[n].Min.X, all[n].Min.Y, x+w, all[n].Max.Y)
}

// Group is a heading over the tiles that belong together.
type Group struct {
	Bar   image.Rectangle
	Tiles []image.Rectangle
}

// Groups are places for groups of so many tiles in their order: one goes on beside the last where
// its row has room for all of it. What the last row leaves is for words, else a strip under them all.
func (g Geometry) Groups(of []int) (out []Group, words image.Rectangle) {
	const strip = 92
	x, w := g.Across()
	across, rows, at := g.Kinds.Across, 1, 0
	var first []int // the place of each group's first tile
	for _, n := range of {
		if at+n > rows*across {
			at, rows = rows*across, rows+1
		}
		first, at = append(first, at), at+n
	}
	full := at == rows*across
	r := image.Rect(x, atlas.PageTop, x+w, g.End())
	if full {
		words = image.Rect(x, r.Max.Y-strip, r.Max.X, r.Max.Y)
		r.Max.Y = words.Min.Y
	}
	cells := atlas.Grid(r, across, rows, TileGap)
	for i, n := range of {
		mine := append([]image.Rectangle(nil), cells[first[i]:first[i]+n]...)
		bar := image.Rect(mine[0].Min.X, mine[0].Min.Y, mine[n-1].Max.X, mine[0].Min.Y+atlas.HeadBar)
		for j := range mine {
			mine[j].Min.Y = bar.Max.Y
		}
		out = append(out, Group{Bar: bar, Tiles: mine})
	}
	if !full {
		words = image.Rect(cells[at].Min.X, cells[at].Min.Y, x+w, cells[at].Max.Y)
	}
	return out, words
}

// WayRows are the places of n ways to other pages in rows of so many whose last ends with the page.
// A last one alone in its row has all of it.
func (g Geometry) WayRows(c atlas.Column, n, across int) (out []image.Rectangle) {
	const apart = 12
	if n == 0 {
		return nil
	}
	rows := (n + across - 1) / across
	tall := rows*(atlas.LeadTall+apart) - apart
	out = atlas.Grid(image.Rect(c.X, g.End()-tall, c.X+c.Room, g.End()), across, rows, apart)[:n]
	if n%across == 1 {
		out[n-1].Max.X = c.X + c.Room
	}
	return out
}
