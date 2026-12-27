package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
	"luminarium/internal/ui/layout"
	"luminarium/internal/ui/paint"
)

// matrixPainter draws the pages of mixing, the matrix, row by row and the real board.
type matrixPainter interface {
	Matrix(h worded.Head, of application.MatrixPage) atlas.Drawn
	Geometry() layout.Geometry
}

func (a *pages) matrix(p Painter, _ string) atlas.Drawn {
	return p.Matrix(a.desk.Head(), a.desk.ThisMatrix())
}

// matrixTap answers a tap on one of them. A tap on the board is for the lamp nearest to it (FR-081).
func (a *pages) matrixTap(p Painter, s atlas.Spot, at image.Point) {
	d := a.desk
	switch s.Act {
	case paint.MatrixPages:
		d.SeeExperiment(application.MatrixViews[s.At])
	case paint.MatrixReset:
		d.ResetMatrix()
	case paint.MatrixLess:
		a.matrixChannel(s.At, -1)
	case paint.MatrixMore:
		a.matrixChannel(s.At, 1)
	case paint.MatrixTapBy:
		d.MatrixTapBy(s.At == 1)
	case paint.MatrixLamp:
		of := d.ThisMatrix().Grid
		d.TapLamp(p.Geometry().Matrix.Grid.Nearest(at, of.Across, of.Down))
	case paint.MatrixRight:
		d.MoveFrame(s.At, 0)
	case paint.MatrixDown:
		d.MoveFrame(0, s.At)
	case paint.MatrixSet:
		d.SetLamp()
	case paint.MatrixGlyph:
		d.PickGlyph(s.At)
	case paint.MatrixSize:
		d.SizeGrid(s.At == 1)
	case paint.MatrixClear:
		d.ClearGrid()
	case paint.MatrixStep:
		d.StepFrame(s.At)
	case paint.MatrixBits:
		d.DeepenFrame(s.At)
	case paint.MatrixValue:
		d.ValueLamps(s.At)
	}
}

// matrixChannel takes a channel n taps on: those of the first colour, of the second, then those of the
// next lamp.
func (a *pages) matrixChannel(at, n int) {
	each := len(application.MatrixChannels)
	if channel := at % each; at/each == 2 {
		a.desk.ColourNext(channel, n)
	} else {
		a.desk.MatrixMix(at/each == 1, channel, n)
	}
}
