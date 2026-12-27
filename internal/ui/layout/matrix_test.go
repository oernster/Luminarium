package layout

import (
	"image"
	"testing"

	"luminarium/internal/domain/laboratory"
)

// FR-081, FR-082: both boards stay on the page with their edge, in its room and above what is done to
// them, in each layout.
func TestTheBoardsStayInTheirRoom(t *testing.T) {
	t.Parallel()
	for _, g := range []Geometry{Landscape, Portrait} {
		page := image.Rect(0, 0, g.Width, g.End())
		for _, b := range []laboratory.Board{laboratory.SmallBoard, laboratory.LargeBoard} {
			_, side, board := g.Matrix.Grid.Lamps(b.Across, b.Down)
			if !board.In(page) || side <= 0 || board.Max.Y > g.Matrix.Grid.Moves[0].Min.Y {
				t.Errorf("%s: the matrix of %d rows is at %v", g.Layout, b.Down, board)
			}
			_, right, under, board := g.Matrix.Turns.Lamps(b.Across, b.Down)
			if !board.In(page) || right <= 0 || under < right || board.Overlaps(g.Matrix.Turns.Earlier) || board.Max.Y > g.Matrix.Turns.Turn.Min.Y {
				t.Errorf("%s: row by row, that of %d rows is at %v", g.Layout, b.Down, board)
			}
		}
	}
}

// FR-028, FR-035, FR-036: the parts of the pages of the pixels and of the lasers stand apart, above the
// strip of buttons.
func TestThePartsOfPixelsAndLasersStandApart(t *testing.T) {
	t.Parallel()
	for _, g := range []Geometry{Landscape, Portrait} {
		apart := func(what string, of ...image.Rectangle) {
			for i, r := range of {
				if r.Empty() || !r.In(image.Rect(0, 0, g.Width, g.End())) {
					t.Errorf("%s: %s, part %d is at %v", g.Layout, what, i, r)
				}
				for _, o := range of[:i] {
					if r.Overlaps(o) {
						t.Errorf("%s: %s: %v and %v overlap", g.Layout, what, r, o)
					}
				}
			}
		}
		apart("the pixels", append([]image.Rectangle{g.Pixels.Large}, g.Pixels.Tiles...)...)
		all := g.Lasers.All
		apart("the lasers", append(append([]image.Rectangle{all.Words, all.Story, all.Families}, all.Letters...), all.Tiles...)...)
		for _, one := range []LasersOne{g.Lasers.One, g.Lasers.Photo} {
			apart("a laser", one.Box, one.Beside, one.Axis)
			if !g.Wide() {
				apart("a laser on a tall page", one.Box, one.Beside, one.Under, one.Axis)
			}
		}
	}
}
