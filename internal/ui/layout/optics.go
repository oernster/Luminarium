package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Optics is where the parts of the pages of the optical components sit.
type Optics struct {
	Cards   []image.Rectangle // those of one page of the list
	Drawing image.Rectangle   // a component's drawing over a table
	Alone   image.Rectangle   // the same where there is none
	Facts   atlas.Column
	Names   int       // how much of the facts their names take
	Set     atlas.Set // the size of the facts
	Beside  bool      // the formula has its letters beside it, not under it
	Told    atlas.Column
	Between int // the two columns of the sentences under a table; 0 for one
	Px      int // the size of the sentences under a table
	Cell    int // how tall a colour of the table is
}

func (g *Geometry) optics() {
	const between, down = 20, 36
	x, w := g.Across()
	y := atlas.PageTop
	o := Optics{Told: atlas.Column{X: x, Room: w}, Cell: 118}
	if g.Wide() {
		const across, rows, left, tall, alone, apart = 4, 3, 1080, 600, 700, 40
		o.Cards = atlas.Grid(image.Rect(x, y, x+w, g.End()), across, rows, between)
		o.Drawing, o.Alone = rect(x, y, left, tall), rect(x, y, left, alone)
		o.Facts = atlas.Column{X: x + left + apart, Room: w - left - apart, TitleY: y + down}
		o.Names, o.Set = 236, atlas.Set{Px: 36, Step: 45, Air: 24}
		o.Between, o.Px = apart, 36
	} else {
		const across, rows, tall, alone, under = 3, 4, 560, 760, 52
		o.Cards = atlas.Grid(image.Rect(x, y, x+w, g.End()), across, rows, between)
		o.Drawing, o.Alone = rect(x, y, w, tall), rect(x, y, w, alone)
		o.Facts = atlas.Column{X: x, Room: w, TitleY: under}
		o.Names, o.Set = 260, atlas.Set{Px: 38, Step: 47, Air: 24}
		o.Beside, o.Px = true, 38
	}
	g.Optics = o
}

// Detectors is where the parts of the pages of the detectors sit.
type Detectors struct {
	Lead    atlas.Column
	Halves  int // the columns that the list stands in
	Cell    int // how wide a band's place in the list is
	Gives   int // how wide the place of what a detector gives is
	Drawing image.Rectangle
	Most    int          // the tallest its drawing may be where there is room
	Steps   atlas.Column // how it works, beside the drawing
	Names   int          // how much of the facts their names take
	Set     atlas.Set
	Given   Given
}

// Given is where the parts of the page on what a detector gives sit: a place for each of the three
// ways to show the numbers.
type Given struct {
	Titles []image.Point // the baselines
	Grids  []image.Rectangle
	Words  []atlas.Column
}

func (g *Geometry) detectors() {
	const lead, apart, stepDown = 36, 40, 40
	x, w := g.Across()
	y := atlas.PageTop
	d := Detectors{Lead: atlas.Column{X: x, Room: w, TitleY: y + lead}}
	const first, toGrid, title = 212, 56, 36 // the place of the first way; from it to its numbers and to its title
	place := func(x, y, wide, tall int, words atlas.Column) {
		d.Given.Titles = append(d.Given.Titles, image.Pt(x, y+title))
		d.Given.Grids = append(d.Given.Grids, rect(x, y+toGrid, wide, tall))
		d.Given.Words = append(d.Given.Words, words)
	}
	const ways = 3
	if g.Wide() {
		const left, tall, most, numbers, under = 880, 700, 860, 504, 50
		d.Halves, d.Cell, d.Gives = 2, 48, 150
		d.Drawing, d.Most = rect(x, y, left, tall), most
		d.Steps = atlas.Column{X: x + left + apart, Room: w - left - apart, TitleY: y + stepDown}
		d.Names, d.Set = 280, atlas.Set{Px: 37, Step: 46, Air: 20}
		wide := (w - (ways-1)*apart) / ways
		for i := range ways {
			at := x + (wide+apart)*i
			foot := first + toGrid + numbers
			place(at, first, wide, numbers, atlas.Column{X: at, Room: wide, TitleY: foot + under})
		}
	} else {
		const left, tall, most, side, each, words, beside = 780, 760, 900, 58, 516, 30, 44
		const across, down = 8, 7
		d.Halves, d.Cell, d.Gives = 1, 72, 190
		d.Drawing, d.Most = rect(x, y, left, tall), most
		d.Steps = atlas.Column{X: x + left + apart, Room: w - left - apart, TitleY: y + stepDown}
		d.Names, d.Set = 290, atlas.Set{Px: 38, Step: 47, Air: 22}
		for i := range ways {
			const more = 44 // the words above take a line more here
			at, wide := first+more+each*i, side*across
			place(x, at, wide, side*down, atlas.Column{X: x + wide + beside, Room: w - wide - beside, TitleY: at + toGrid + words})
		}
	}
	g.Detectors = d
}
