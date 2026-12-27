package laboratory

import (
	"encoding/hex"
	"strings"
)

// Board is a grid of lamps.
type Board struct{ Across, Down int }

// The two grids of the app (FR-081). The larger has as many lamps as the board of the last page.
var (
	SmallBoard = Board{8, 8}
	LargeBoard = Board{Columns, Rows}
)

// Lamps is how many it has.
func (b Board) Lamps() int { return b.Across * b.Down }

// Has says that a place is on the board, counted from 0.
func (b Board) Has(column, row int) bool {
	return column >= 0 && column < b.Across && row >= 0 && row < b.Down
}

// Picture is what is drawn on a board: three bytes a lamp in hexadecimal digits, row by row from the
// top, without the dark lamps at the end. It is a text so that a page can hold it and be compared.
type Picture string

// digits are those of one lamp; dark is one that is off.
const (
	digits = 6
	dark   = "000000"
)

// Holds says that p is a picture for a board.
func (p Picture) Holds(b Board) bool {
	_, err := hex.DecodeString(string(p))
	return err == nil && len(p)%digits == 0 && len(p) <= b.Lamps()*digits
}

// At is the colour of a lamp; dark off the board.
func (p Picture) At(b Board, column, row int) Colour {
	at := (row*b.Across + column) * digits
	if !b.Has(column, row) || at >= len(p) {
		return Colour{}
	}
	of, err := hex.DecodeString(string(p[at : at+digits]))
	if err != nil {
		return Colour{}
	}
	return Colour{of[0], of[1], of[2]}
}

// With is p with one lamp set; p itself for a place off the board.
func (p Picture) With(b Board, column, row int, c Colour) Picture {
	if !b.Has(column, row) {
		return p
	}
	at := (row*b.Across + column) * digits
	all := string(p)
	if short := at + digits - len(all); short > 0 {
		all += strings.Repeat("0", short)
	}
	all = all[:at] + hex.EncodeToString([]byte{c.Red, c.Green, c.Blue}) + all[at+digits:]
	for strings.HasSuffix(all, dark) {
		all = strings.TrimSuffix(all, dark)
	}
	return Picture(all)
}

// Glyph is a small drawing of this app's for the boards, a 1 for each lamp that is lit.
type Glyph struct {
	Name string
	Rows [7]string
}

// Glyphs are all of them.
var Glyphs = []Glyph{
	{"L", [7]string{"10000", "10000", "10000", "10000", "10000", "10000", "11111"}},
	{"U", [7]string{"10001", "10001", "10001", "10001", "10001", "10001", "01110"}},
	{"X", [7]string{"10001", "10001", "01010", "00100", "01010", "10001", "10001"}},
	{"Sun", [7]string{"0010100", "1001001", "0011100", "0111110", "0011100", "1001001", "0010100"}},
	{"Bulb", [7]string{"01110", "10001", "10001", "01010", "01110", "01110", "00100"}},
	{"Wave", [7]string{"0000000", "0110000", "1001000", "1001001", "0001001", "0000110", "0000000"}},
	{"Arrow", [7]string{"00100", "00110", "11111", "11111", "00110", "00100", "00000"}},
	{"Star", [7]string{"00100", "00100", "11111", "01110", "01110", "11011", "10001"}},
	{"Heart", [7]string{"0110110", "1111111", "1111111", "0111110", "0011100", "0001000", "0000000"}},
}

// Lit are the lamps of a glyph that are lit, each by its column and its row.
func (g Glyph) Lit() (out [][2]int) {
	for row, line := range g.Rows {
		for column, v := range line {
			if v == '1' {
				out = append(out, [2]int{column, row})
			}
		}
	}
	return out
}

// Place is p with a glyph drawn, its upper left corner at a lamp; what lies off the board is left
// out.
func (p Picture) Place(b Board, g Glyph, column, row int, c Colour) Picture {
	for _, at := range g.Lit() {
		p = p.With(b, column+at[0], row+at[1], c)
	}
	return p
}
