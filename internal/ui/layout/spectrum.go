package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Spectrum is where the parts of the pages of the spectrum sit.
type Spectrum struct {
	Marked  image.Point       // the words before the choices
	Choices []image.Rectangle // what the axis is marked in
	NotAll  int               // the line by the ends of the axis
	Axis    image.Rectangle   // the row of bands
	Beside  int               // how tall the band under that row is
	Small   bool              // the smaller marks have room for their names
	Low     int               // where the lines from the visible part to the strip turn
	Strip   image.Rectangle   // the visible part, magnified
	Named   image.Point       // the middle of the line over the strip
	Stepper image.Rectangle
	Facts   atlas.Column // under the stepper
	Told    atlas.Column // the sentences
	Agreed  atlas.Column // what a border is; no room where it follows the sentences
	Px      int          // the size of the sentences
	Foot    int          // the lowest they reach
	Bands   []image.Rectangle
	Band    Band
}

// Band is where the parts of the page of one sit.
type Band struct {
	Portrait image.Rectangle // the picture's place in Frame, over whose it is
	Frame    image.Rectangle
	Told     atlas.Flow   // what it is, beside the portrait, then under it
	Whole    atlas.Column // where there is no portrait
	Chart    Chart
	Serves   atlas.Column // what gives, detects and uses it; TitleY is the least of its rule
	Harm     atlas.Column // no room where it follows what serves
	Px       int          // the size of the sentences
	Leads    atlas.Leads
}

// Chart is where the borders of a band stand: from X over Room, the sources' names in the first
// Names of it. Top is the least of its heading.
type Chart struct{ X, Room, Names, Top, Step int }

const (
	choiceTall = 84
	buttonTall = 96
	bandGap    = 16
)

func (g *Geometry) spectrum() {
	const markedIn, markedDown, choices = 460, 56, 3
	x, w := g.Across()
	y := atlas.PageTop
	s := Spectrum{
		Marked: image.Pt(x, y+markedDown), Choices: atlas.Row(x+markedIn, y, w-markedIn, choiceTall, choices),
		Beside: 64, Small: g.Wide(), Band: g.band(),
	}
	const fromAxis, stepperTall, namedUp = 72, 104, 16
	if g.Wide() {
		const left, apart, bandsY = 900, 60, 1256
		s.NotAll, s.Axis, s.Strip = 290, rect(x, 380, w, 110), rect(x, 654, w, 110)
		s.Named = image.Pt(x+w/2, s.Strip.Min.Y-namedUp)
		s.Stepper = rect(x, 888, left, stepperTall)
		s.Facts = atlas.Column{X: x, Room: left, TitleY: 1042}
		s.Told = atlas.Column{X: x + left + apart, Room: w - left - apart, TitleY: 918}
		s.Agreed = atlas.Column{X: x, Room: left, TitleY: 1222}
		s.Px, s.Foot = atlas.KeyPx, bandsY-bandGap
		s.Bands = atlas.Grid(rect(x, bandsY, w, buttonTall), bandsAcross+bandsAcross, 1, bandApart)
	} else {
		const bandsY, middle = 1680, 47
		s.NotAll, s.Axis, s.Strip = 304, rect(x, 404, w, 132), rect(x, 718, w, 126)
		s.Named = image.Pt(x+w*middle/100, s.Strip.Min.Y-namedUp)
		s.Stepper = rect(x, 998, w, stepperTall)
		s.Facts = atlas.Column{X: x, Room: w, TitleY: 1146}
		s.Told = atlas.Column{X: x, Room: w, TitleY: 1352}
		s.Px, s.Foot = atlas.SmallPx, bandsY-bandGap
		for _, y := range []int{bandsY, bandsY + buttonTall + bandGap - 4} {
			s.Bands = append(s.Bands, atlas.Row(x, y, w, buttonTall, bandsAcross)...)
		}
	}
	s.Low = s.Axis.Max.Y + fromAxis
	g.Spectrum = s
}

// bandsAcross is how many of the buttons to the bands stand in a row where there are two rows.
const bandsAcross, bandApart = 4, 14

func (g *Geometry) band() Band {
	const lineDown, inside, apart = 34, 6, 30
	x, w := g.Across()
	y := atlas.PageTop
	b := Band{Leads: g.Leads(x, w)}
	var column atlas.Column
	var wide, tall, under int
	if g.Wide() {
		const left, between, served = 1000, 40, 606
		column = atlas.Column{X: x + left + between, Room: w - left - between, TitleY: y + lineDown}
		wide, tall, under = 316, 332, 128
		b.Chart = Chart{X: x, Room: left, Names: 330, Top: y, Step: 70}
		b.Serves = atlas.Column{X: column.X, Room: column.Room, TitleY: served}
		b.Harm = atlas.Column{X: x, Room: left}
		b.Px = atlas.KeyPx
	} else {
		column = atlas.Column{X: x, Room: w, TitleY: y + lineDown}
		wide, tall, under = 290, 278, 112
		b.Chart = Chart{X: x, Room: w, Names: 330, Top: y + tall + under + bandGap, Step: 72}
		b.Serves = atlas.Column{X: x, Room: w}
		b.Px = atlas.SmallPx
	}
	b.Frame = rect(x+w-wide, y, wide, tall+under)
	b.Portrait = rect(b.Frame.Min.X+inside, y+inside, wide-inside-inside, tall-inside)
	b.Whole = column
	beside := column
	beside.Room -= wide + apart
	b.Told = atlas.Flow{Beside: beside, Under: column, Turn: b.Frame.Max.Y}
	return b
}
