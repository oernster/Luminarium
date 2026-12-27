package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Tile is a subject's on the front page, with a line under its name.
type Tile struct {
	Box, Art      image.Rectangle
	NameY, UnderY int
}

// Day is the object of the day: its photograph with what is told of it below, else beside it.
// Heading is the column of the title and of the name; Told is that of the sentences, whose TitleY is
// the lowest the last line may stand.
type Day struct {
	Box, Photo    image.Rectangle
	Heading, Told atlas.Column
	// Middled says that all but the sentences stand in the middle of the box.
	Middled bool
}

// Front is the page: the object of the day, the tiles of the subjects and the middle of the line
// under them.
type Front struct {
	Day   Day
	Tiles []Tile
	Panel image.Point
}

// front places the page: the object of the day down the side of a wide one and across the top of
// a tall one, with the subjects on a grid of three by three beside or under it.
func (g *Geometry) front() {
	const (
		top, footUp, apart = 146, 214, 16
		across, down       = 3, 3
		dayWide, dayTall   = 600, 560
		panelDown          = 38
	)
	r := image.Rect(g.edge(), top, g.Width-g.edge(), g.Height-footUp)
	g.Front.Panel = image.Pt(g.Width/2, r.Max.Y+panelDown)
	day, rest := r, r
	if g.Wide() {
		day.Max.X = r.Min.X + dayWide
		rest.Min.X = day.Max.X + apart
		g.Front.Day = dayDown(day)
	} else {
		day.Max.Y = r.Min.Y + dayTall
		rest.Min.Y = day.Max.Y + apart
		g.Front.Day = dayAcross(day)
	}
	for _, b := range atlas.Grid(rest, across, down, apart) {
		g.Front.Tiles = append(g.Front.Tiles, tile(b))
	}
}

func tile(b image.Rectangle) Tile {
	const aside, over, under, nameUp, underUp = 20, 18, 130, 66, 20
	return Tile{Box: b, Art: image.Rect(b.Min.X+aside, b.Min.Y+over, b.Max.X-aside, b.Max.Y-under), NameY: b.Max.Y - nameUp, UnderY: b.Max.Y - underUp}
}

// From the box of the object of the day to its photograph, then up to its last words.
const (
	daySides  = 20
	dayFootUp = 24
)

// dayDown is a tall box: the photograph under the title, the words under both.
func dayDown(box image.Rectangle) Day {
	const heading, photoDown, photoTall, inside = 60, 88, 490, 30
	photo := image.Rect(box.Min.X+daySides, box.Min.Y+photoDown, box.Max.X-daySides, box.Min.Y+photoDown+photoTall)
	return Day{
		Box: box, Photo: photo, Middled: true,
		Heading: atlas.Column{X: (box.Min.X + box.Max.X) / 2, Room: photo.Dx(), TitleY: box.Min.Y + heading},
		Told:    atlas.Column{X: box.Min.X + inside, Room: box.Dx() - inside - inside, TitleY: box.Max.Y - dayFootUp},
	}
}

// dayAcross is a wide box: the photograph on the left, all the words beside it.
func dayAcross(box image.Rectangle) Day {
	const heading, edge = 66, 30
	photo := image.Rect(box.Min.X+daySides, box.Min.Y+daySides, box.Min.X+box.Dy()-daySides, box.Max.Y-daySides)
	x := box.Min.X + box.Dy() + daySides
	room := box.Max.X - edge - x
	return Day{
		Box: box, Photo: photo,
		Heading: atlas.Column{X: x, Room: room, TitleY: box.Min.Y + heading},
		Told:    atlas.Column{X: x, Room: room, TitleY: box.Max.Y - dayFootUp},
	}
}
