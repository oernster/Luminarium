package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Lasers is the page of all the families of masers and lasers and that of one.
type Lasers struct {
	All LasersAll
	One LasersOne
	// Photo is that of a family with a photograph, which leaves more room beside it on a wide page.
	Photo LasersOne
}

func (g *Geometry) lasers() {
	const drawn, narrow = 890, 640
	g.Lasers = Lasers{All: g.lasersAll(), One: g.lasersOne(drawn), Photo: g.lasersOne(drawn)}
	if g.Wide() {
		g.Lasers.Photo = g.lasersOne(narrow)
	}
}

// LasersAll is what the letters stand for with the sentences on them, the way to the story, a tile
// for each family with what the tiles show under them and the two buttons.
type LasersAll struct {
	Words     image.Rectangle
	Letters   []image.Rectangle // the first is for the two that differ
	Told      atlas.Column
	ToldPx    int
	ToldStep  int
	ToldLines int
	Story     image.Rectangle
	Families  image.Rectangle
	Tiles     []image.Rectangle
	NamePx    int
	NameDown  int // from the top of a tile to the baseline of its name
	Note      atlas.Column
	NoteLines int
}

func (g *Geometry) lasersAll() LasersAll {
	const bar, letters = 52, 5
	x, w := g.Across()
	a := LasersAll{Words: rect(x, atlas.PageTop, w, bar)}
	top := atlas.PageTop + bar
	if g.Wide() {
		const tall, told, story, families, note = 144, 392, 550, 652, 1218
		a.Letters = atlas.Grid(rect(x, top, w, tall), letters, 1, 0)
		a.Told, a.ToldPx, a.ToldStep, a.ToldLines = atlas.Column{X: x, Room: w, TitleY: told}, 36, 44, 4
		a.Story, a.Families = rect(x, story, w, 86), rect(x, families, w, bar)
		a.Tiles = atlas.Grid(image.Rect(x, families+bar, x+w, g.End()-84), 6, 3, 0)
		a.NamePx, a.NameDown = 35, 34
		a.Note, a.NoteLines = atlas.Column{X: x, Room: w, TitleY: note}, 2
		return a
	}
	const tall, told, story, families, note = 170, 420, 640, 780, 1726
	const first, second = 318, 324 // their words are the longest
	a.Letters = []image.Rectangle{rect(x, top, first, tall), rect(x+first, top, second, tall)}
	a.Letters = append(a.Letters, atlas.Grid(image.Rect(x+first+second, top, x+w, top+tall), letters-len(a.Letters), 1, 0)...)
	a.Told, a.ToldPx, a.ToldStep, a.ToldLines = atlas.Column{X: x, Room: w, TitleY: told}, 38, 48, 5
	a.Story, a.Families = rect(x, story, w, 124), rect(x, families, w, bar)
	a.Tiles = atlas.Grid(image.Rect(x, families+bar, x+w, g.End()-136), 3, 6, 0)
	a.NamePx, a.NameDown = 38, 44
	a.Note, a.NoteLines = atlas.Column{X: x, Room: w, TitleY: note}, 3
	return a
}

// LasersOne is the page of a family: its picture in a box or its words there, with what is told of it
// beside that, under it on a tall page too. Axis is the bar of the bands; Ways leads on.
type LasersOne struct {
	Box    image.Rectangle
	Beside image.Rectangle // baselines may stand from its top to its foot
	Under  image.Rectangle // empty on a wide page
	Label  int             // how wide the heads of the passages are
	Axis   image.Rectangle
	Ways   atlas.Leads
}

// lasersOne is it with its picture so wide.
func (g *Geometry) lasersOne(wide int) LasersOne {
	const tall, down = 816, 32
	x, w := g.Across()
	o := LasersOne{Box: rect(x, atlas.PageTop, wide, tall), Ways: g.Leads(x, w)}
	foot := o.Box.Max.Y
	if g.Wide() {
		const aside, axis, high = 40, 1048, 72
		o.Beside, o.Label = image.Rect(o.Box.Max.X+aside, atlas.PageTop+down, x+w, foot), 170
		o.Axis = rect(x, axis, w, high)
		return o
	}
	const aside, axis, high, under = 34, 1542, 70, 54
	o.Beside, o.Label = image.Rect(o.Box.Max.X+aside, atlas.PageTop+down, x+w, foot), 180
	o.Under = image.Rect(x, foot+under, x+w, axis-94)
	o.Axis = rect(x, axis, w, high)
	return o
}
