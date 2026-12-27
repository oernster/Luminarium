package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Matrix is the pages of mixing, the matrix, row by row and the real board.
type Matrix struct {
	Mixing MatrixMixing
	Grid   MatrixGrid
	Turns  MatrixTurns
	Board  MatrixBoard
}

func (g *Geometry) matrix() {
	x, _ := g.Across()
	if g.Wide() {
		g.Matrix = Matrix{Mixing: matrixMixingWide(x, g.End()), Grid: matrixGridWide(x), Turns: matrixTurnsWide(x), Board: g.matrixBoard()}
	} else {
		g.Matrix = Matrix{Mixing: matrixMixingTall(x), Grid: matrixGridTall(x), Turns: matrixTurnsTall(x), Board: g.matrixBoard()}
	}
}

// matrixTop is where the parts of these pages start.
const matrixTop = atlas.PageTop

// MatrixChannel is one channel of one colour: its arrows, the bar of its light and the end of the
// words beside it.
type MatrixChannel struct {
	Arrows, Bar image.Rectangle
	Share       image.Point
}

// MatrixMixing is two colours with their sum, each in a column of its own, how far one tap goes, the
// curve and what is told of it.
type MatrixMixing struct {
	Heads  [3]image.Rectangle
	Names  [3]image.Point
	Rows   [3][3]MatrixChannel // a channel, then a colour
	Tap    image.Point
	Taps   [2]image.Rectangle
	Each   atlas.Column
	Chart  image.Rectangle
	Told   atlas.Column
	Closer bool // the words of Tap and of Each are the shorter ones
}

// matrixColumn is the place of a colour.
type matrixColumn struct{ x, wide int }

// matrixMixing places the colours in columns and their channels in rows, each so tall and with its arrows
// so far down.
func matrixMixing(of [3]matrixColumn, tall, down int, name image.Point) (m MatrixMixing) {
	const head, first, arrows, barDown, bar, words, shareDown = 56, 224, 92, 98, 36, 190, 129
	for i, c := range of {
		m.Heads[i] = rect(c.x, matrixTop, c.wide, head)
	}
	for channel := range m.Rows {
		y := first + channel*tall
		m.Names[channel] = image.Pt(name.X, y+name.Y)
		for i, c := range of {
			m.Rows[channel][i] = MatrixChannel{
				Arrows: rect(c.x, y+down, c.wide, arrows), Bar: rect(c.x, y+down+barDown, c.wide-words, bar), Share: image.Pt(c.x+c.wide, y+down+shareDown),
			}
		}
	}
	return m
}

func matrixMixingWide(x, end int) MatrixMixing {
	const tall, nameDown = 152, 66
	m := matrixMixing([3]matrixColumn{{x + 170, 570}, {x + 780, 570}, {x + 1390, 690}}, tall, 0, image.Pt(x, nameDown))
	const after, choice, foot = 688, 80, 82
	m.Tap = image.Pt(x, after+52)
	m.Taps = [2]image.Rectangle{rect(x+570, after, 210, choice), rect(x+794, after, 210, choice)}
	m.Each = atlas.Column{X: 1080, Room: 1040, TitleY: after + 32}
	m.Chart = image.Rect(150, 838, 1020, end-foot)
	m.Told = atlas.Column{X: 1080, Room: 1040, TitleY: after + 92}
	return m
}

func matrixMixingTall(x int) MatrixMixing {
	const tall, nameDown, down, wide, apart = 218, 32, 46, 480, 510
	m := matrixMixing([3]matrixColumn{{x, wide}, {x + apart, wide}, {x + 2*apart, wide}}, tall, down, image.Pt(x, nameDown))
	const after, choice = 886, 80
	m.Closer, m.Tap = true, image.Pt(x, after+52)
	m.Taps = [2]image.Rectangle{rect(x+200, after, 154, choice), rect(x+368, after, 154, choice)}
	m.Each = atlas.Column{X: x + 560, Room: 940, TitleY: after + 32}
	m.Chart = rect(160, 1060, 660, 700)
	m.Told = atlas.Column{X: 880, Room: 680, TitleY: 1060}
	return m
}

// MatrixGrid is the board over what is done to it. Room is the most that the lamps take.
type MatrixGrid struct {
	Room     image.Rectangle
	Moves    [4]image.Rectangle // to the left, right, up and down
	Set      image.Rectangle
	Next     image.Point
	Channels [3]MatrixChannel
	Choose   image.Point
	Glyphs   []image.Rectangle
	Under    []image.Rectangle // the two boards and what clears them
	Facts    atlas.Column
	Told     atlas.Column
}

// matrixEdge is how far the board goes on round its lamps.
const matrixEdge = 14

// Lamps is the square of the first lamp of a board: its side is from one lamp to the next. Of is the
// whole board with its edge.
func (m MatrixGrid) Lamps(across, down int) (first image.Point, side float64, of image.Rectangle) {
	return matrixLamps(m.Room, across, down)
}

func matrixLamps(room image.Rectangle, across, down int) (first image.Point, side float64, of image.Rectangle) {
	side = min(float64(room.Dx())/float64(across), float64(room.Dy())/float64(down))
	size := image.Pt(int(side*float64(across)+.5), int(side*float64(down)+.5))
	first = room.Min.Add(room.Size().Sub(size).Div(2))
	return first, side, image.Rectangle{Min: first, Max: first.Add(size)}.Inset(-matrixEdge)
}

// Nearest is the lamp nearest to a place on the page, from 0; it may lie off the board by one.
func (m MatrixGrid) Nearest(at image.Point, across, down int) (column, row int) {
	first, side, _ := m.Lamps(across, down)
	off := at.Sub(first)
	return int(float64(off.X) / side), int(float64(off.Y) / side)
}

// matrixGlyphs is how many buttons of them stand in a row.
const matrixGlyphs = 9

// controls are what is done to the grid from y down, in a column so wide; an arrow is move wide.
func (m *MatrixGrid) controls(x, y, wide, move int) {
	const tall, apart, close, small = 92, 16, 14, 6
	for i := range m.Moves {
		m.Moves[i] = rect(x+i*(move+apart), y, move, tall)
	}
	at := x + len(m.Moves)*(move+apart)
	m.Set = image.Rect(at, y, x+wide, y+tall)
	const next, arrows, high, bar, barDown = 144, 164, 108, 26, 118
	m.Next = image.Pt(x, y+next)
	for i, r := range atlas.Grid(rect(x, y+arrows, wide, high), len(m.Channels), 1, small) {
		m.Channels[i] = MatrixChannel{Arrows: r, Bar: rect(r.Min.X, r.Min.Y+barDown, r.Dx(), bar)}
	}
	const choose, buttons, button, under = 362, 382, 126, 528
	m.Choose = image.Pt(x, y+choose)
	m.Glyphs = atlas.Grid(rect(x, y+buttons, wide, button), matrixGlyphs, 1, close)
	m.Under = atlas.Grid(rect(x, y+under, wide, tall), len(m.Channels), 1, close)
}

func matrixGridWide(x int) MatrixGrid {
	m := MatrixGrid{Room: rect(73, 164, 2014, 418), Facts: atlas.Column{X: 1100, Room: 1020, TitleY: 660}, Told: atlas.Column{X: 1100, Room: 1020, TitleY: 926}}
	const y, wide, move = 618, 1020, 120
	m.controls(x, y, wide, move)
	return m
}

func matrixGridTall(x int) MatrixGrid {
	m := MatrixGrid{Room: rect(78, 164, 1464, 304), Facts: atlas.Column{X: x, Room: atlas.SideRoom, TitleY: 1178}, Told: atlas.Column{X: x, Room: atlas.SideRoom, TitleY: 1442}}
	const y, move = 504, 180
	m.controls(x, y, atlas.SideRoom, move)
	return m
}
