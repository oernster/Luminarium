package layout

import (
	"image"
	"testing"

	"remarkablepro-common/domain/surface"

	"luminarium/internal/application"
)

// FR-001, FR-019, FR-034: the object of the day, the first tile and the last stand where the
// approved drawing has them in each layout; no part leaves its box, no box lies over another and
// the line about the panel stands between them and the foot.
func TestTheFrontPageIsThatOfTheDrawing(t *testing.T) {
	t.Parallel()
	for l, want := range map[surface.Layout]struct{ day, photo, first, art, last image.Rectangle }{
		surface.Landscape: {rect(40, 146, 600, 1260), rect(60, 234, 560, 490), rect(656, 146, 477, 409), rect(676, 164, 437, 261), rect(1643, 997, 477, 409)},
		surface.Portrait:  {rect(60, 146, 1500, 560), rect(80, 166, 520, 520), rect(60, 722, 489, 397), rect(80, 740, 449, 249), rect(1071, 1549, 489, 397)},
	} {
		g := For(l)
		front, boxes := g.Front, []image.Rectangle{g.Front.Day.Box}
		if len(front.Tiles) != len(application.Subjects) {
			t.Fatalf("%s: %d tiles", l, len(front.Tiles))
		}
		first, last := front.Tiles[0], front.Tiles[len(front.Tiles)-1]
		for what, of := range map[string][2]image.Rectangle{
			"the day": {front.Day.Box, want.day}, "its photograph": {front.Day.Photo, want.photo},
			"the first tile": {first.Box, want.first}, "its drawing": {first.Art, want.art}, "the last tile": {last.Box, want.last},
		} {
			if !near(of[0], of[1]) {
				t.Errorf("%s: %s is at %v, not %v", l, what, of[0], of[1])
			}
		}
		if d := front.Day; !d.Photo.In(d.Box) || d.Told.X < d.Box.Min.X || d.Told.X+d.Told.Room > d.Box.Max.X || d.Told.TitleY > d.Box.Max.Y {
			t.Errorf("%s: a part of the object of the day leaves it", l)
		}
		for i, f := range front.Tiles {
			if !f.Art.In(f.Box) || f.NameY < f.Art.Max.Y || f.UnderY < f.NameY || f.UnderY > f.Box.Max.Y || f.Box.Max.Y > front.Panel.Y || front.Panel.Y > g.NavRule {
				t.Errorf("%s: the parts of tile %d leave it", l, i)
			}
			for _, o := range boxes {
				if f.Box.Overlaps(o) {
					t.Errorf("%s: %v and %v overlap", l, f.Box, o)
				}
			}
			boxes = append(boxes, f.Box)
		}
	}
}

// near says that two boxes are the same but for the pixel or two that a third of a width leaves
// over.
func near(a, b image.Rectangle) bool {
	const over = 2
	return a.In(b.Inset(-over)) && b.In(a.Inset(-over))
}
