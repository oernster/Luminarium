package paint

import (
	"image"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"luminarium/internal/application"
)

// What a tap on these pages asks for. The comment says what a Spot's At is.
const (
	SeePrinciple    = ScienceActs + iota // the principle's place among all of them
	FollowPrinciple                      // the way's place on the page
	TryIt                                // nothing
)

// Science draws a page of the list of the principles, the one of the principle last looked at where
// page is less than nought (FR-060).
func (p *Painter) Science(h worded.Head, of application.SciencePage, page int) atlas.Drawn {
	s := p.head(h)
	at := atlas.PlaceIn(len(of.Pages), 1, page, of.Chosen)
	groups := of.Pages[at.Page]
	counts := make([]int, len(groups))
	for i, g := range groups {
		counts[i] = len(g.Cells)
	}
	bars, cells := p.g.Principles(counts)
	for i, g := range groups {
		s.Barred(bars[i], g.Name)
		for k, c := range g.Cells {
			s.principleCell(c, cells[i][k])
		}
	}
	s.Turning(at)
	return s.Finish(h)
}

// principleCell draws a principle over its name.
func (s *sheet) principleCell(of application.PrincipleCell, r image.Rectangle) {
	const (
		edge, inside, down       = 3, 7, 8
		words                    = 100 // what the name takes of the foot
		most, least              = atlas.KeyPx, atlas.LeastPx
		alone, ofTwo, step, side = 34, 18, 40, 10
	)
	framed(s.Canvas, r, edge)
	big := 1.
	if !s.g.Wide() {
		big = 1.22
	}
	s.principleSketched(of.ID, image.Rect(r.Min.X+inside, r.Min.Y+down+inside, r.Max.X-inside, r.Max.Y-words+down), big)
	room, x := r.Dx()-side-side, r.Min.X+r.Dx()/2
	px := most
	for px > least && s.widestOf(nameHalved(s, of.Title, room, px), px) > room {
		px--
	}
	lines, foot := nameHalved(s, of.Title, room, px), r.Max.Y-alone
	if len(lines) > 1 {
		foot = r.Max.Y - ofTwo
	}
	for i, l := range lines {
		s.Label(l, image.Pt(x, foot-(len(lines)-1-i)*step), room, px, canvas.SansBold, canvas.Middle)
	}
	s.Spot(r, SeePrinciple, of.At)
}

// widestOf is how wide the widest of some bold lines is.
func (s *sheet) widestOf(lines []string, px int) (w int) {
	for _, l := range lines {
		w = max(w, s.WidthOf(l, px, canvas.SansBold))
	}
	return w
}

// nameHalved is a bold name in one line where it has the room, else in the two that are the most alike.
func nameHalved(s *sheet, name string, room, px int) []string {
	words := strings.Fields(name)
	best := []string{name}
	if s.WidthOf(name, px, canvas.SansBold) <= room || len(words) == 1 {
		return best
	}
	for i := 1; i < len(words); i++ {
		if two := []string{strings.Join(words[:i], " "), strings.Join(words[i:], " ")}; s.widestOf(two, px) < s.widestOf(best, px) {
			best = two
		}
	}
	return best
}
