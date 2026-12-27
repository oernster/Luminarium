package paint

import (
	"bytes"
	"image"
	"testing"

	"remarkablepro-common/ui/canvas"

	"luminarium/internal/ui/theme"
	"luminarium/testkit"
)

// FR-060, NFR-CORRECT-009: every principle has a drawing.
func TestEveryPrincipleHasADrawing(t *testing.T) {
	t.Parallel()
	var ids []string
	for _, p := range testkit.Sources().Science.All() {
		ids = append(ids, p.ID)
	}
	eachIsDrawn(t, ids, principleSketches, image.Pt(sketchWide, sketchTall))
}

// FR-090: so has every optical component.
func TestEveryComponentHasADrawing(t *testing.T) {
	t.Parallel()
	var ids []string
	for _, p := range testkit.Sources().Optics.All() {
		ids = append(ids, p.ID)
	}
	eachIsDrawn(t, ids, opticSketches, image.Pt(opticWide, opticTall))
}

// FR-091: so has every detector.
func TestEveryDetectorHasADrawing(t *testing.T) {
	t.Parallel()
	var ids []string
	for _, p := range testkit.Sources().Detectors.All() {
		ids = append(ids, p.ID)
	}
	eachIsDrawn(t, ids, detectorSketches, image.Pt(detectorWide, detectorTall))
}

// eachIsDrawn checks that every one of some things has a drawing, that no drawing is without its thing
// and that each keeps to its room, which it fills with something that no other has.
func eachIsDrawn(t *testing.T, ids []string, of map[string]func(canvas.Canvas), size image.Point) {
	t.Helper()
	const margin, line = 40, 8 // half the width of the widest line may leave the room
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	room := image.Rectangle{Max: size}.Add(image.Pt(margin, margin)).Inset(-line)
	seen := map[string][]byte{}
	for _, id := range ids {
		draw := of[id]
		if draw == nil {
			t.Errorf("%s has no drawing", id)
			continue
		}
		c := canvas.NewWhite(fonts, margin+size.X+margin, margin+size.Y+margin)
		draw(c.Within(1, size.Div(2).Add(image.Pt(margin, margin))))
		inked, outside := 0, image.Rectangle{}
		for y := range c.Img.Bounds().Dy() {
			for x := range c.Img.Bounds().Dx() {
				if c.Img.RGBAAt(x, y) == theme.White {
					continue
				}
				if inked++; !image.Pt(x, y).In(room) {
					outside = outside.Union(image.Rect(x, y, x+1, y+1))
				}
			}
		}
		if !outside.Empty() {
			t.Errorf("%s leaves its room at %v", id, outside.Sub(size.Div(2)).Sub(image.Pt(margin, margin)))
		}
		const least = 1200 // fewer dots than the plainest has
		if inked < least {
			t.Errorf("%s has %d dots", id, inked)
		}
		for other, pix := range seen {
			if bytes.Equal(pix, c.Img.Pix) {
				t.Errorf("%s and %s are one drawing", id, other)
			}
		}
		seen[id] = c.Img.Pix
	}
	if len(of) != len(ids) {
		t.Errorf("%d drawings for %d things", len(of), len(ids))
	}
}
