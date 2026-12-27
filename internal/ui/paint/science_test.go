package paint

import (
	"bytes"
	"image"
	"testing"

	"remarkablepro-common/ui/canvas"

	"luminarium/internal/ui/theme"
	"luminarium/testkit"
)

// FR-060, NFR-CORRECT-009: every principle has a drawing, no drawing is without its principle and
// each keeps to its room, which it fills with something that no other has.
func TestEveryPrincipleHasADrawing(t *testing.T) {
	t.Parallel()
	const margin, line = 40, 4 // a line's width may leave the room
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	room := image.Rect(margin-line, margin-line, margin+sketchWide+line, margin+sketchTall+line)
	all, seen := testkit.Sources().Science.All(), map[string][]byte{}
	for _, p := range all {
		draw := principleSketches[p.ID]
		if draw == nil {
			t.Errorf("%s has no drawing", p.ID)
			continue
		}
		c := canvas.NewWhite(fonts, margin+sketchWide+margin, margin+sketchTall+margin)
		draw(c.Within(1, image.Pt(margin+sketchWide/2, margin+sketchTall/2)))
		inked := 0
		for y := range c.Img.Bounds().Dy() {
			for x := range c.Img.Bounds().Dx() {
				if c.Img.RGBAAt(x, y) == theme.White {
					continue
				}
				if inked++; !image.Pt(x, y).In(room) {
					t.Fatalf("%s leaves its room at %d, %d", p.ID, x-margin-sketchWide/2, y-margin-sketchTall/2)
				}
			}
		}
		const least = 1200 // fewer dots than the plainest has
		if inked < least {
			t.Errorf("%s has %d dots", p.ID, inked)
		}
		for id, other := range seen {
			if bytes.Equal(other, c.Img.Pix) {
				t.Errorf("%s and %s are one drawing", p.ID, id)
			}
		}
		seen[p.ID] = c.Img.Pix
	}
	if len(principleSketches) != len(all) {
		t.Errorf("%d drawings for %d principles", len(principleSketches), len(all))
	}
}
