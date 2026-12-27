package app

import (
	"fmt"
	"image"
	"testing"
	"time"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"

	"luminarium/internal/application"
	"luminarium/internal/domain/laboratory"
	"luminarium/internal/ui/layout"
	"luminarium/internal/ui/paint"
	"luminarium/testkit"
)

// Matrix says what a tap may have changed.
func (p drawn) Matrix(h worded.Head, of application.MatrixPage) atlas.Drawn {
	is := map[application.LaboratoryView]string{
		application.Mixing:    of.Mixed.Colours[0][0].Code.Value + " by " + fmt.Sprint(of.Mixed.Coarse),
		application.TheMatrix: fmt.Sprint(of.Grid.Column, ",", of.Grid.Row, " of ", of.Grid.Across), application.RowByRow: of.Turns.Step,
	}[of.View]
	return p.Said(p.Painter.Matrix(h, of), "%s: %s", h.Title, is)
}

// FR-006, FR-008, FR-071: a page of the matrix is shown from its bookmark and turns with the tablet; the
// four lead to one another and a tap changes a setting, which Reset takes back.
func TestMatrixOpens(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	at := application.LaboratoryAt{
		View: application.TheMatrix, Photon: laboratory.FirstPhoton, Body: laboratory.FirstBody, Border: laboratory.FirstBorder, Mixing: laboratory.FirstMixing,
		Matrix: laboratory.FirstMatrix, Surface: laboratory.FirstSurface, Size: laboratory.FirstSize,
	}
	r.store.State.Bookmarks = []application.Page{{Subject: application.Laboratory, Laboratory: at}}
	r.start()
	r.Sees("front")
	r.Does(atlas.Go, atlas.NavBookmarks)
	r.Sees("bookmarks 1")
	r.Does(atlas.Bookmark, 0)
	r.Sees("The matrix: 0,0 of 53")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("The matrix: 0,0 of 53")
	r.Does(paint.MatrixRight, 1)
	r.Sees("The matrix: 1,0 of 53")
	r.Does(paint.MatrixReset, 0)
	r.Sees("The matrix: 0,0 of 53")
	r.Does(paint.MatrixPages, 2)
	r.Sees("Row by row: Step 1 of 88")
	r.Does(paint.MatrixStep, 1)
	r.Sees("Row by row: Step 2 of 88")
	r.Does(paint.MatrixPages, 3)
	r.Sees("A real board: ")
}

// NFR-STILL-001: the page of the lamps lit row by row, the one that tells of blinking, shows no
// frame of its own accord.
func TestNothingMovesByItself(t *testing.T) {
	t.Parallel()
	const watched = 2 * time.Second
	r := opened(t, application.Laboratory)
	r.Sees("laboratory: ")
	r.Does(paint.SeeExperiment, int(application.TheMatrix))
	r.Sees("The matrix: ")
	r.Does(paint.MatrixPages, 2)
	r.Sees("Row by row: Step 1 of 88")
	shown := r.Screen.Frames()
	time.Sleep(watched)
	if now := r.Screen.Frames(); now != shown {
		t.Errorf("%d frames came without a tap", now-shown)
	}
}

// lasersDesk is the desk over what is built in, with nothing kept.
func lasersDesk() *application.Desk {
	return application.Open(testkit.Sources(), testkit.NewOwn().Kept(), shots.Nowhere[application.Page]{}, &shots.Notebooks{}, &commonkit.Log{})
}

// placed is a painter that has places alone.
type placed struct {
	Painter
	g layout.Geometry
}

func (p placed) Geometry() layout.Geometry { return p.g }

// FR-081: a tap anywhere on the board, its edge too, frames the lamp nearest to it and sets it, on both
// boards in both layouts.
func TestATapFindsTheNearestLamp(t *testing.T) {
	t.Parallel()
	for _, g := range []layout.Geometry{layout.Landscape, layout.Portrait} {
		for _, large := range []bool{true, false} {
			desk := lasersDesk()
			desk.SeeExperiment(application.TheMatrix)
			desk.SizeGrid(large)
			desk.ClearGrid()
			b := desk.Page().Laboratory.Matrix.Board()
			first, side, board := g.Matrix.Grid.Lamps(b.Across, b.Down)
			for _, c := range []struct {
				at          image.Point
				column, row int
			}{
				{board.Min, 0, 0}, {board.Max.Sub(image.Pt(1, 1)), b.Across - 1, b.Down - 1},
				{first.Add(image.Pt(int(3.6*side), int(5.4*side))), 3, 5}, {first.Add(image.Pt(int(4.1*side), int(4.9*side))), 4, 4},
			} {
				(&pages{desk: desk}).matrixTap(placed{g: g}, atlas.Spot{Act: paint.MatrixLamp}, c.at)
				m := desk.Page().Laboratory.Matrix
				if m.Column != c.column || m.Row != c.row || m.Drawn().At(b, c.column, c.row).Dark() {
					t.Errorf("%s: a tap at %v is for %d, %d", g.Layout, c.at, m.Column, m.Row)
				}
			}
		}
	}
}

// FR-071, FR-072, FR-081, FR-082: every other button does what it says.
func TestEveryButtonOfTheMatrix(t *testing.T) {
	t.Parallel()
	first := laboratory.FirstMatrix
	for name, c := range map[string]struct {
		view application.LaboratoryView
		spot atlas.Spot
		done func(at application.LaboratoryAt) bool
	}{
		"less of the first colour":  {application.Mixing, atlas.Spot{Act: paint.MatrixLess, At: 0}, func(at application.LaboratoryAt) bool { return at.Mixing.First != laboratory.FirstMixing.First }},
		"more of the second colour": {application.Mixing, atlas.Spot{Act: paint.MatrixMore, At: 3}, func(at application.LaboratoryAt) bool { return at.Mixing.Second != laboratory.FirstMixing.Second }},
		"a longer tap":              {application.Mixing, atlas.Spot{Act: paint.MatrixTapBy, At: 1}, func(at application.LaboratoryAt) bool { return at.Mixing.Coarse }},
		"more of the next lamp":     {application.TheMatrix, atlas.Spot{Act: paint.MatrixMore, At: 8}, func(at application.LaboratoryAt) bool { return at.Matrix.Colour != first.Colour }},
		"down":                      {application.TheMatrix, atlas.Spot{Act: paint.MatrixDown, At: 1}, func(at application.LaboratoryAt) bool { return at.Matrix.Row == first.Row+1 }},
		"set":                       {application.TheMatrix, atlas.Spot{Act: paint.MatrixSet}, func(at application.LaboratoryAt) bool { return at.Matrix.Drawn() != first.Drawn() }},
		"a glyph":                   {application.TheMatrix, atlas.Spot{Act: paint.MatrixGlyph, At: 2}, func(at application.LaboratoryAt) bool { return at.Matrix.Glyph == 3 }},
		"the smaller board":         {application.TheMatrix, atlas.Spot{Act: paint.MatrixSize}, func(at application.LaboratoryAt) bool { return !at.Matrix.Large }},
		"clear":                     {application.TheMatrix, atlas.Spot{Act: paint.MatrixClear}, func(at application.LaboratoryAt) bool { return at.Matrix.Drawn().Lit(at.Matrix.Board()) == 0 }},
		"fewer bits":                {application.RowByRow, atlas.Spot{Act: paint.MatrixBits, At: -1}, func(at application.LaboratoryAt) bool { return at.Matrix.Bits == first.Bits-1 }},
		"a lower value":             {application.RowByRow, atlas.Spot{Act: paint.MatrixValue, At: -1}, func(at application.LaboratoryAt) bool { return at.Matrix.Value < first.Value }},
	} {
		desk := lasersDesk()
		desk.SeeExperiment(c.view)
		(&pages{desk: desk}).matrixTap(nil, c.spot, image.Point{})
		if !c.done(desk.Page().Laboratory) {
			t.Errorf("%s does nothing", name)
		}
	}
}
