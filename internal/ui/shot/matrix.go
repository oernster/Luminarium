package shot

import (
	"luminarium/internal/application"
	"luminarium/internal/domain/laboratory"
	"luminarium/internal/ui/paint"
)

// matrixShots draws the pages of mixing, the matrix, row by row and the real board with the settings of
// the approved drawings; those of the first start stand again after them.
func matrixShots(add adds, p *paint.Painter, d *application.Desk) {
	was := d.Page().Laboratory
	const full, half = laboratory.Full, 128
	shoot := func(name string, v application.LaboratoryView, set func(*application.LaboratoryAt)) {
		d.SeeExperiment(v)
		d.Set(set)
		add(name, p.Matrix(d.Head(), d.ThisMatrix()))
	}
	shoot("mixing", application.Mixing, func(at *application.LaboratoryAt) {
		at.Mixing = laboratory.MixingSet{First: laboratory.Colour{Red: full, Green: half}, Second: laboratory.Colour{Blue: full}}
	})
	shoot("matrix", application.TheMatrix, func(at *application.LaboratoryAt) {
		const column, row = 6, 5
		at.Matrix = laboratory.FirstMatrix.Framed(column, row)
		at.Matrix.Colour = laboratory.Colour{Red: full, Green: full}
	})
	shoot("rows", application.RowByRow, func(at *application.LaboratoryAt) {
		const step = 53 // the 54th of 64
		at.Matrix = laboratory.FirstMatrix.Sized(false).Stepped(step)
	})
	shoot("board", application.RealBoard, func(*application.LaboratoryAt) {})
	d.Set(func(at *application.LaboratoryAt) { *at = was })
}
