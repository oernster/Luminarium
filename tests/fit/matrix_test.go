package fit

import (
	"fmt"
	"testing"

	"luminarium/internal/application"
	"luminarium/internal/domain/laboratory"
)

// matrixParts is how many parts each of these tests is cut into.
const matrixParts = 4

func (r rig) matrix(what string) {
	r.Helper()
	r.Fits(what, r.p.Matrix(r.Head(), r.ThisMatrix()))
}

// FR-071, FR-072, FR-080: mixing holds its words at every code of a channel, beside each end of another.
func TestMixingFits(t *testing.T) {
	parted(t, matrixParts, func(r rig, part int) {
		r.SeeExperiment(application.Mixing)
		for code := part; code <= laboratory.Full; code += matrixParts {
			c := uint8(code)
			r.Set(func(at *application.LaboratoryAt) {
				at.Mixing = laboratory.MixingSet{First: laboratory.Colour{Red: c, Green: laboratory.Full, Blue: 1}, Second: laboratory.Colour{Red: c, Blue: c}, Coarse: code%2 == 0}
			})
			r.matrix(fmt.Sprint("mixing with ", code))
		}
	})
}

// FR-081: the matrix holds its words on both boards with the frame in every corner, with each glyph
// chosen, with every lamp lit in the longest numbers and with none.
func TestTheMatrixFits(t *testing.T) {
	over(t, func(r rig) {
		r.SeeExperiment(application.TheMatrix)
		white := laboratory.Colour{Red: laboratory.Full, Green: laboratory.Full, Blue: laboratory.Full}
		for _, large := range []bool{true, false} {
			r.SizeGrid(large)
			for glyph := range laboratory.Glyphs {
				r.PickGlyph(glyph)
				r.matrix(fmt.Sprint("the matrix with glyph ", glyph))
			}
			r.PickGlyph(len(laboratory.Glyphs) - 1)
			r.ClearGrid()
			r.matrix("the matrix cleared")
			r.Set(func(at *application.LaboratoryAt) { at.Matrix.Colour = white })
			b := r.Page().Laboratory.Matrix.Board()
			for row := range b.Down {
				for column := range b.Across {
					r.TapLamp(column, row)
				}
			}
			r.matrix("the matrix full")
			r.TapLamp(0, 0)
			r.matrix("the matrix at its first lamp")
		}
	})
}

// FR-082: row by row holds its words on both boards, in every number of bits, at every bit of the first
// row and of the last, at the least value, the highest and one of many bits.
func TestRowByRowFits(t *testing.T) {
	const parts = 7
	parted(t, parts, func(r rig, part int) {
		r.SeeExperiment(application.RowByRow)
		for bits := laboratory.FrameBits.Least + part; bits <= laboratory.FrameBits.Most; bits += parts {
			for _, large := range []bool{true, false} {
				r.Set(func(at *application.LaboratoryAt) { at.Matrix = at.Matrix.Sized(large).Deep(bits) })
				f := r.Page().Laboratory.Matrix.Frame()
				for _, value := range []int{0, f.Highest() - 1, f.Highest()} {
					for bit := range bits {
						for _, row := range []int{0, f.Down - 1} {
							r.Set(func(at *application.LaboratoryAt) { at.Matrix.Value, at.Matrix.Step = max(value, 0), row*bits+bit })
							r.matrix(fmt.Sprintf("%d bits, large %t, value %d, row %d, bit %d", bits, large, value, row, bit))
						}
					}
				}
			}
		}
	})
}

// FR-083: the page of the board on sale holds its words.
func TestTheRealBoardFits(t *testing.T) {
	over(t, func(r rig) {
		r.SeeExperiment(application.RealBoard)
		for _, f := range r.ThisMatrix().Board.Facts {
			r.Letters("a fact", f.Words)
		}
		r.matrix("the real board")
	})
}
