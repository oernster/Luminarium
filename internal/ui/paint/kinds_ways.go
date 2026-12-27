package paint

import (
	"fmt"

	"remarkablepro-common/ui/atlas"
)

// wayPages are ways to other pages in so many rows, page after page where they take more. The last
// place of each page is then for the way on.
type wayPages struct {
	across, rows int
	names        []string
}

// each is how many stand on a page; seats how many places the rows need.
func (w wayPages) each(more bool) int {
	if more {
		return w.across*w.rows - 1
	}
	return w.across * w.rows
}

func (w wayPages) seats(more bool) int {
	n := min(len(w.names), w.each(more))
	if more {
		n++
	}
	return n
}

func (w wayPages) pages(more bool) int {
	return max(1, (len(w.names)+w.each(more)-1)/w.each(more))
}

// ways draws a page of them along the foot of a page; label is what the way to the next is called.
func (s *sheet) ways(of wayPages, c atlas.Column, page, pages int, label string) {
	more := pages > 1
	at := s.g.WayRows(c, of.seats(more), of.across)
	from := min(page, of.pages(more)-1) * of.each(more)
	for i, name := range of.names[from:min(len(of.names), from+of.each(more))] {
		s.Linked(at[i], name, FollowKind, from+i)
	}
	if more {
		s.Linked(at[len(at)-1], fmt.Sprintf("%s: %d of %d", label, page+1, pages), atlas.Turn, (page+1)%pages)
	}
}
