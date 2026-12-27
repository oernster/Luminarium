package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// MatrixTurns is the page row by row: the board with the numbers of its rows, the arrows through the
// frame, the settings, the figures, the turn of one row bit by bit, the frame row by row and what is
// told of it.
type MatrixTurns struct {
	Room           image.Rectangle // of the lamps
	Key            image.Point     // the middle of the words under the board
	KeyRoom        int
	Earlier, Later image.Rectangle
	Step           image.Point // the middle of the words between the arrows
	Boards         []image.Rectangle
	Bits, Value    image.Rectangle
	Notes          image.Point // the middle of the first of two lines; none on a wide page
	Facts          atlas.Column
	FactsEnd       int
	Turn, Bar      image.Rectangle
	Under          image.Point // the first words under the bar
	Whole, Frame   image.Rectangle
	Told           []atlas.Column // of the formulas, of what is granted and of what is left out
}

// Lamps is the first lamp of the board, how far it is from one to the next and the whole board with its
// edge. The rows of the larger board stand further apart than its columns, so that each can be told.
func (m MatrixTurns) Lamps(across, down int) (first image.Point, right, under float64, of image.Rectangle) {
	r := m.Room
	return r.Min, float64(r.Dx()) / float64(across), float64(r.Dy()) / float64(down), r.Inset(-matrixEdge)
}

// The parts of the page that both layouts have, by how tall they are.
const (
	turnsArrow   = 130
	turnsChoice  = 84
	turnsStepper = 108
	turnsHead    = 52
	turnsBar     = 86
	turnsCell    = 54
)

// strips are the bar of one turn from y down and the frame from the other on.
func (m *MatrixTurns) strips(x, wide, y, frame int) {
	const words = 38
	m.Turn, m.Bar = rect(x, y, wide, turnsHead), rect(x, y+turnsHead, wide, turnsBar)
	m.Under = image.Pt(x, m.Bar.Max.Y+words)
	m.Whole, m.Frame = rect(x, frame, wide, turnsHead), rect(x, frame+turnsHead, wide, turnsCell)
}

func matrixTurnsWide(x int) MatrixTurns {
	const right, wide, sum, last = 690, 1430, 744, 940
	m := MatrixTurns{Room: rect(118, 176, 464, 464), Key: image.Pt(350, 692), KeyRoom: 630}
	m.Earlier, m.Later = atlas.Ends(rect(right, matrixTop, wide, turnsArrow), turnsArrow)
	m.Step = image.Pt(right+wide/2, 206)
	m.Boards = atlas.Grid(rect(right, 300, wide, turnsChoice), 2, 1, 14)
	set := atlas.Grid(rect(right, 402, wide, turnsStepper), 2, 1, 16)
	m.Bits, m.Value = set[0], set[1]
	m.Facts, m.FactsEnd = atlas.Column{X: right, Room: wide, TitleY: 556}, sum
	m.strips(x, 2080, sum, last)
	const words = 1086
	m.Told = []atlas.Column{{X: x, Room: 640, TitleY: words}, {X: 720, Room: 700, TitleY: words}, {X: 1460, Room: 660, TitleY: words}}
	return m
}

func matrixTurnsTall(x int) MatrixTurns {
	const right, wide, sum, last, all = 800, 760, 1062, 1258, atlas.SideRoom
	m := MatrixTurns{Room: rect(150, 176, 528, 528), Key: image.Pt(420, 762), KeyRoom: 720}
	m.Earlier, m.Later = atlas.Ends(rect(right, matrixTop, wide, turnsArrow), turnsArrow)
	m.Step = image.Pt(right+wide/2, 206)
	m.Boards = atlas.Grid(rect(right, 300, wide, turnsChoice), 2, 1, 14)
	m.Bits, m.Value = rect(right, 402, wide, turnsStepper), rect(right, 524, wide, turnsStepper)
	m.Notes = image.Pt(right+wide/2, 686)
	m.Facts, m.FactsEnd = atlas.Column{X: x, Room: all, TitleY: 836}, sum
	m.strips(x, all, sum, last)
	m.Told = []atlas.Column{{X: x, Room: all, TitleY: 1416}}
	return m
}

// MatrixBoard is the page of the board on sale: its name, two rates side by side, the turn of a row
// with its key and the facts, each with the word for where it is from.
type MatrixBoard struct {
	Name, Which atlas.Column
	Rates       []image.Rectangle
	Turn, Bar   image.Rectangle
	Keys        [2]image.Point
	KeyRoom     int
	Facts       []atlas.Column
	Fact        int // how far one is from the next, at least
	Clear       int // from the last line of a long one to the next
	End         int
}

func (g *Geometry) matrixBoard() MatrixBoard {
	x, w := g.Across()
	const name, which, head, high, keyDown, aside = 194, 242, 52, 90, 48, 900
	b := MatrixBoard{Name: atlas.Column{X: x, Room: w, TitleY: name}, Which: atlas.Column{X: x, Room: w, TitleY: which}, End: g.End()}
	rates, tall, turn, facts := 284, 270, 580, 834
	if b.Fact, b.Clear = 86, 45; !g.Wide() {
		rates, tall, turn, facts, b.Fact, b.Clear = 332, 334, 692, 950, 72, 72
	}
	const apart = 24
	b.Rates = atlas.Grid(rect(x, rates, w, tall), 2, 1, apart)
	b.Turn, b.Bar = rect(x, turn, w, head), rect(x, turn+head, w, high)
	b.Keys[0] = image.Pt(x, b.Bar.Max.Y+keyDown)
	b.Keys[1] = b.Keys[0].Add(image.Pt(aside, 0))
	if !g.Wide() {
		b.Keys[1].X = x + w/2
	}
	b.KeyRoom = b.Keys[1].X - x
	b.Facts = []atlas.Column{{X: x, Room: w, TitleY: facts}}
	if g.Wide() {
		for i, r := range b.Rates {
			if i == 0 {
				b.Facts = nil
			}
			b.Facts = append(b.Facts, atlas.Column{X: r.Min.X, Room: r.Dx(), TitleY: facts})
		}
	}
	return b
}
