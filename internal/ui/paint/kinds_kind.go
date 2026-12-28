package paint

import (
	"fmt"
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
	"luminarium/internal/ui/layout"
)

const (
	figuresTitle = "Figures, each with its conditions"
	moreOfKind   = "More of this kind"
	overWays     = 24 // from what is over the ways to other pages
	overBar      = 18 // from the box of the picture to the figures under it
	overFigures  = 10 // from the words to the figures
)

// kindPart is a page of a kind's: some of its figures and the ways from one place to another. top is
// that of the figures' heading, 0 on a page that has none.
type kindPart struct {
	figures  []application.KindFigure
	from, to int
	top      int
}

// Kind draws one kind (FR-021): first its picture, its facts and its words, with as many of its
// figures and of the ways to other pages as have room; the pages after that have the rest.
func (p *Painter) Kind(h worded.Head, of application.KindPage, page int, says string) atlas.Drawn {
	s := p.head(h)
	plate := s.plateFor(of)
	parts := s.kindParts(of, s.wordsEnd(of, plate))
	page = min(max(0, page), len(parts)-1)
	part := parts[page]
	if page == 0 {
		p.kindFront(s, of, plate, part.top)
	}
	x, w := s.g.Across()
	at := s.wayPlaces(part, len(parts) > 1)
	if part.top > 0 {
		s.Barred(image.Rect(x, part.top, x+w, part.top+atlas.HeadBar), figuresTitle)
		s.figures(part.figures, part.top+atlas.HeadBar)
	} else { // nothing but ways, from the head of the page down
		s.Barred(image.Rect(x, atlas.PageTop, x+w, atlas.PageTop+atlas.HeadBar), moreOfKind)
		up := at[0].Min.Y - atlas.PageTop - atlas.HeadBar - overBar
		for i := range at {
			at[i] = at[i].Sub(image.Pt(0, up))
		}
	}
	for i := part.from; i < part.to; i++ {
		s.Linked(at[i-part.from], of.Ways[i], FollowKind, i)
	}
	if len(parts) > 1 {
		s.Linked(at[len(at)-1], fmt.Sprintf("%s: %d of %d", moreOfKind, page+1, len(parts)), atlas.Turn, (page+1)%len(parts))
	}
	var own []atlas.Button
	if of.Objects {
		own = append(own, atlas.Button{Label: "Objects of this kind", Act: SeeKindPieces})
	}
	if of.Beside {
		own = append(own, sideBySide)
	}
	s.Footed(own, of.Article, says)
	return s.Finish(h)
}

// wayPlaces are those of the ways of a part, with one more for the way to the next.
func (s *sheet) wayPlaces(of kindPart, more bool) []image.Rectangle {
	x, w := s.g.Across()
	n := of.to - of.from
	if more {
		n++
	}
	return s.g.WayRows(atlas.Column{X: x, Room: w}, n, s.g.Kinds.Kind.Ways)
}

// kindParts shares the figures and the ways among as few pages as they take. least is the highest
// that the figures of the first may start.
func (s *sheet) kindParts(of application.KindPage, least int) []kindPart {
	const mostRows = 8 // of ways on a page with no figures
	k := s.g.Kinds.Kind
	seats := k.Ways * k.MostRows
	foot := func(part kindPart, more bool) int {
		if at := s.wayPlaces(part, more); len(at) > 0 {
			return at[0].Min.Y - overWays
		}
		return s.g.End()
	}
	first := kindPart{to: min(len(of.Ways), seats)}
	var left []application.KindFigure
	start := func(more bool) {
		end := foot(first, more)
		first.top = max(least, end-atlas.HeadBar-s.figuresTall(of.Figures))
		if of.Picture.Lies != nil && s.g.Wide() { // a drawing that a taller box makes no larger
			first.top = least
		}
		first.figures, left = s.taken(of.Figures, end-first.top-atlas.HeadBar)
	}
	if start(false); len(left) == 0 && len(of.Ways) <= seats {
		return []kindPart{first}
	}
	first.to = min(first.to, seats-1)
	start(true)
	parts := []kindPart{first}
	for at := first.to; len(left) > 0 || at < len(of.Ways); {
		part := kindPart{from: at}
		if len(left) > 0 {
			part.top, part.to = atlas.PageTop, min(len(of.Ways), at+seats-1)
			part.figures, left = s.taken(left, foot(part, true)-part.top-atlas.HeadBar)
		} else {
			part.to = min(len(of.Ways), at+k.Ways*mostRows-1)
		}
		parts, at = append(parts, part), part.to
	}
	return parts
}

// The sizes of the words of a kind and what is between them and its facts.
const (
	underFacts          = 6
	saidMost, saidLeast = 38, atlas.AxisPx
)

// factSet is how the facts are set.
func (s *sheet) factSet() atlas.Set {
	const step = 45
	if s.g.Wide() {
		return atlas.Set{Px: 35, Step: step, Air: 22}
	}
	return atlas.Set{Px: 38, Step: step, Air: 16}
}

// wordsEnd is the highest that the figures may start: where they always do on a page that is wide,
// else under the first of the words.
func (s *sheet) wordsEnd(of application.KindPage, plate layout.KindPlate) int {
	if s.g.Wide() {
		return s.g.Kinds.Kind.FiguresY
	}
	c := plate.Facts
	c.TitleY = s.RecordEnd(of.Facts, c, plate.Names, s.factSet()) + underFacts
	if len(of.Said) == 0 {
		return c.TitleY + overFigures
	}
	return s.FlowEnd([]atlas.Said{{Words: of.Said[0]}}, atlas.Flow{Beside: c}, saidLeast) + overFigures
}

// kindFront draws what is told of a kind over its figures, whose heading is at top. What the words
// leave free is the picture's.
func (p *Painter) kindFront(s *sheet, of application.KindPage, plate layout.KindPlate, top int) {
	c, set := plate.Facts, s.factSet()
	c.TitleY = s.RecordEnd(of.Facts, c, plate.Names, set) + underFacts
	flow := atlas.Flow{Beside: c, Foot: top - overFigures}
	said, px, end := s.sayable(of.Said, flow, saidMost, saidLeast)
	if s.g.Wide() {
		plate.Box.Max.Y = top - overBar
	} else {
		free := max(0, flow.Foot-end)
		plate.Box.Max.Y += free
		plate.Facts.TitleY += free
		flow.Beside.TitleY += free
	}
	p.kindPlate(s, plate.Box, of)
	s.Record(of.Facts, plate.Facts, plate.Names, set)
	s.say(said, flow, px)
}
