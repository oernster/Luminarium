package paint

import (
	"image"
	"testing"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/domain/mechanisms"
	"luminarium/internal/ui/layout"
	"luminarium/internal/ui/theme"
	"luminarium/testkit"
)

// marked is how many pixels of a frame are not white but for those within r.
func marked(s *sheet, r image.Rectangle) (n int) {
	b := s.Img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if !image.Pt(x, y).In(r) && s.Img.RGBAAt(x, y) != theme.White {
				n++
			}
		}
	}
	return n
}

// coloured says that a box has a colour that is neither black nor white.
func coloured(s *sheet, r image.Rectangle) bool {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if c := s.Img.RGBAAt(x, y); c.R != c.G || c.G != c.B {
				return true
			}
		}
	}
	return false
}

// FR-023, FR-029: every stage of every mechanism is drawn within its room, as is every layout of
// pixels.
func TestEveryDrawingKeepsToItsRoom(t *testing.T) {
	t.Parallel()
	// The casing of an arrow and the line round a surface go out so far.
	const over = 16
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	p := New(layout.Landscape, fonts, screens.About{})
	all, r := testkit.Sources(), image.Rect(400, 300, 1300, 900)
	for _, m := range all.Mechanisms.All() {
		for i, v := range all.Mechanisms.Drawn(m.ID) {
			s := p.over(p.Blank())
			if s.stage(&v, r, 1); marked(s, r.Inset(-over)) > 0 || marked(s, image.Rectangle{}) == 0 {
				t.Errorf("%s: stage %d leaves its room or is not drawn", m.ID, i+1)
			}
		}
	}
	for _, v := range all.Pixels.All() {
		s := p.over(p.Blank())
		box, k := s.pixels(&v, r, v.Shown, 1, 40)
		if marked(s, r) > 0 || !box.In(r) || k <= 0 || s.Img.RGBAAt(box.Min.X, box.Min.Y) != theme.Black || !coloured(s, box) {
			t.Errorf("%s leaves its room or is not drawn", v.ID)
		}
	}
}

// NFR-COLOUR-004: every pattern is drawn apart from the others; every style of a line is drawn.
func TestEveryPatternIsItsOwn(t *testing.T) {
	t.Parallel()
	seen := map[string]mechanisms.Pattern{}
	for _, of := range mechanisms.Patterns {
		fill, looks := patterned("ffff00", of, 1), ""
		for y := range atlas.PatternSquare {
			for x := range atlas.PatternSquare {
				looks += map[bool]string{true: "#", false: "."}[fill(float64(x)+.5, float64(y)+.5) == theme.Black]
			}
		}
		if other, there := seen[looks]; there {
			t.Errorf("%s looks as %s does", of, other)
		}
		seen[looks] = of
	}
	for _, of := range mechanisms.Styles {
		if as := styles[of]; as.Width == 0 || of.Moves() != (as.Casing > 0) {
			t.Errorf("%s is drawn as %+v", of, as)
		}
	}
}
