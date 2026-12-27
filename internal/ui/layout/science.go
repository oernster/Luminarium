package layout

import (
	"image"
	"slices"

	"remarkablepro-common/ui/atlas"
)

// Science is where the parts of the pages of the science sit.
type Science struct {
	Drawing image.Rectangle // a principle's drawing beside its formula
	Alone   image.Rectangle // the same where there is no formula
	Formula image.Rectangle // the formula's room, in whose middle it stands
	Letters atlas.Column    // what its letters are; TitleY is the first line
	Told    atlas.Flow      // the words where there is no formula
	Leads   atlas.Leads
	Total   Total
	x, w    int
	most    int  // cells in a row of the list
	shorter bool // of two rows the one with fewer comes first
}

// Total is where the parts of the page of total internal reflection sit.
type Total struct {
	Rays     image.Rectangle
	Formula  image.Rectangle
	Letters  atlas.Column
	Keys     atlas.Column // what each ray does; no TitleY where they follow the letters
	KeyStep  int
	Px       int // the size of the sentences
	Fibre    image.Point
	CaseTall int
}

func (g *Geometry) science() {
	const between, lineDown = 44, 34
	x, w := g.Across()
	y := atlas.PageTop
	s := Science{x: x, w: w, Leads: g.Leads(x, w)}
	if g.Wide() {
		const left, tall, formula = 900, 440, 150
		s.most = 6
		s.Drawing = rect(x, y, left, tall)
		s.Alone = s.Drawing
		right := x + left + between
		s.Formula = rect(right, y, w-left-between, formula)
		s.Letters = atlas.Column{X: right, Room: w - left - between, TitleY: 344}
		s.Told = atlas.Flow{
			Beside: atlas.Column{X: right, Room: w - left - between, TitleY: y + lineDown},
			Under:  atlas.Column{X: x, Room: w}, Turn: y + tall,
		}
	} else {
		const left, tall, whole, formula = 700, 480, 600, 190
		s.most, s.shorter = 4, true
		s.Drawing = rect(x, y, left, tall)
		s.Alone = rect(x, y, w, whole)
		right := x + left + between
		s.Formula = rect(right, y, w-left-between, formula)
		s.Letters = atlas.Column{X: right, Room: w - left - between, TitleY: 390}
		s.Told = atlas.Flow{Beside: atlas.Column{X: x, Room: w, TitleY: y + whole + lineDown + between/2}}
	}
	s.Total = g.total(x, w)
	g.Science = s
}

func (g *Geometry) total(x, w int) Total {
	y := atlas.PageTop
	if g.Wide() {
		const left, tall, between, formula = 1000, 566, 44, 150
		right, room := x+left+between, w-left-between
		return Total{
			Rays: rect(x, y, left, tall), Formula: rect(right, y, room, formula),
			Letters: atlas.Column{X: right, Room: room, TitleY: 352}, Keys: atlas.Column{X: right, Room: room}, KeyStep: 60,
			Px: atlas.AsidePx, Fibre: image.Pt(900, 84), CaseTall: 62,
		}
	}
	const tall, keys, between, formula, down, letters = 536, 850, 40, 190, 50, 278
	foot := y + tall
	return Total{
		Rays: rect(x, y, w, tall), Formula: rect(x+keys+between, foot+between/2, w-keys-between, formula),
		Letters: atlas.Column{X: x, Room: w, TitleY: foot + letters}, Keys: atlas.Column{X: x, Room: keys, TitleY: foot + down}, KeyStep: 70,
		Px: atlas.KeyPx, Fibre: image.Pt(560, 104), CaseTall: 104,
	}
}

// Principles are the places of a page of the list: for each group of so many the bar with its name
// and a cell for each.
func (g Geometry) Principles(groups []int) (bars []image.Rectangle, cells [][]image.Rectangle) {
	const apart = 20
	s, rows, lines := g.Science, make([][]int, len(groups)), 0
	for i, n := range groups {
		rows[i] = s.rows(n)
		lines += len(rows[i])
	}
	y := atlas.PageTop
	high := (g.End() - y - len(groups)*atlas.HeadBar - (len(groups)-1)*apart) / lines
	for _, row := range rows {
		bars = append(bars, rect(s.x, y, s.w, atlas.HeadBar))
		y += atlas.HeadBar
		var of []image.Rectangle
		for _, n := range row {
			for k := range n { // they share their edges, so none is cut to a whole width of its own
				of = append(of, image.Rect(s.x+s.w*k/n, y, s.x+s.w*(k+1)/n, y+high))
			}
			y += high
		}
		cells = append(cells, of)
		y += apart
	}
	return bars, cells
}

// rows are how many of a group stand in each row, as even as they go. A narrow page has the shorter
// of two rows first, where the names are the longest.
func (s Science) rows(n int) (out []int) {
	lines := (n + s.most - 1) / s.most
	for i := range lines {
		out = append(out, (n+lines-1-i)/lines)
	}
	const two = 2
	if s.shorter && lines == two {
		slices.Reverse(out)
	}
	return out
}
