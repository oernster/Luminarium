package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Pixels is the layouts of pixels: a tile for each over the one showing, magnified, with what is said
// of it. Showing is how many pixels of the display it shows across and down.
type Pixels struct {
	Tiles   []image.Rectangle
	Inside  int // from a tile's edge to its picture
	Foot    int // what a tile has under its picture for the name
	Large   image.Rectangle
	Showing [2]float64
	Whole   atlas.Column
	Step    int // from line to line of what is told
	Ends    [2]image.Rectangle
	Place   image.Point
}

// pixelsLayouts is how many there are.
const pixelsLayouts = 8

func (g *Geometry) pixels() {
	const apart, under, arrow, down, inside = 14, 12, 110, 64, 10
	x, w := g.Across()
	p := Pixels{Inside: inside, Foot: 76} // with room for two lines
	across, tall := pixelsLayouts, 262
	if !g.Wide() {
		across, tall, p.Foot = pixelsLayouts/2, 263, 56
	}
	rows := pixelsLayouts / across
	all := rows*tall + (rows-1)*apart
	p.Tiles = atlas.Grid(rect(x, atlas.PageTop, w, all), across, rows, apart)
	top := atlas.PageTop + all + apart + under
	if g.Wide() {
		const wide, beside, whole, step = 1080, 40, 38, 48
		p.Large = image.Rect(x, top, x+wide, g.End())
		p.Showing = [2]float64{3, 3 * float64(p.Large.Dy()) / wide}
		p.Whole, p.Step = atlas.Column{X: p.Large.Max.X + beside, Room: x + w - p.Large.Max.X - beside, TitleY: top + whole}, step
	} else {
		const tall, whole, step = 450, 58, 47
		p.Large = rect(x, top, w, tall)
		p.Showing = [2]float64{4, 4 * float64(tall) / float64(w)}
		p.Whole, p.Step = atlas.Column{X: x, Room: w, TitleY: top + tall + whole}, step
	}
	strip := g.Along(1)[0]
	p.Ends[0], p.Ends[1] = atlas.Ends(strip, arrow)
	p.Place = image.Pt(strip.Min.X+strip.Dx()/2, strip.Min.Y+down)
	g.Pixels = p
}
