package paint

import (
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"luminarium/internal/application"
)

// How the figures are set: the size of what is measured and of the value, that of what they hold for
// and from line to line of each.
const (
	figurePx, figureStep = atlas.AsidePx, 44
	termsPx, termsStep   = atlas.AppNamePx, 40
	figureAir            = 14
)

// figureLines are the lines of one with how tall it is.
func (s *sheet) figureLines(f application.KindFigure) (what, value, terms []string, tall int) {
	k := s.g.Kinds.Kind
	what = s.Broken(f.What, k.What.Room, figurePx, canvas.Sans)
	value = s.Broken(f.Value, k.Values.Room, figurePx, canvas.SansBold)
	if k.Terms.Room == 0 {
		terms = s.Broken(f.Terms, k.Values.Room, termsPx, canvas.Sans)
		return what, value, terms, max(len(what)*figureStep, len(value)*figureStep+len(terms)*termsStep) + figureAir
	}
	terms = s.Broken(f.Terms, k.Terms.Room, termsPx, canvas.Sans)
	return what, value, terms, max(max(len(what), len(value))*figureStep, len(terms)*termsStep) + figureAir
}

func (s *sheet) figuresTall(of []application.KindFigure) (all int) {
	for _, f := range of {
		_, _, _, tall := s.figureLines(f)
		all += tall
	}
	return all
}

// taken are as many figures as have so much room, one at least; left are the others.
func (s *sheet) taken(of []application.KindFigure, room int) (taken, left []application.KindFigure) {
	for i, f := range of {
		_, _, _, tall := s.figureLines(f)
		if tall > room && i > 0 {
			return of[:i], of[i:]
		}
		if tall > room {
			s.Cut = append(s.Cut, f.What+": "+f.Terms)
		}
		room -= tall
	}
	return of, nil
}

// figures draws them from a height on: what is measured, the value and what it holds for (FR-025).
func (s *sheet) figures(of []application.KindFigure, y int) {
	const down, rule = 40, 6 // the first baseline; the line over the next
	k, x0 := s.g.Kinds.Kind, 0
	x, w := s.g.Across()
	put := func(lines []string, c atlas.Column, y, px, step int, st canvas.Style) {
		for i, l := range lines {
			s.Label(l, image.Pt(x+x0+c.X, y+i*step), c.Room, px, st, canvas.Start)
		}
	}
	for _, f := range of {
		what, value, terms, tall := s.figureLines(f)
		put(what, k.What, y+down, figurePx, figureStep, canvas.Sans)
		put(value, k.Values, y+down, figurePx, figureStep, canvas.SansBold)
		if k.Terms.Room == 0 {
			put(terms, k.Values, y+down+len(value)*figureStep-(figureStep-termsStep), termsPx, termsStep, canvas.Sans)
		} else {
			put(terms, k.Terms, y+down, termsPx, termsStep, canvas.Sans)
		}
		y += tall
		s.Ruled(x, x+w, y-rule)
	}
}
