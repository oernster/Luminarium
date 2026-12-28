package application

import (
	"slices"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/keyed"
)

// MostBeside is how many things stand side by side; leastCompared how few can (FR-044, FR-098).
const (
	MostBeside    = 3
	leastCompared = 2
)

// Asking is what a tap on one of the things side by side answers.
type Asking int

const (
	NothingAsked Asking = iota // it opens the page of its own
	WhichChanges               // another takes its place
	WhichGoes
)

// ComparePage is two or three things side by side. Rows say the same of them, in fewer words from
// one to the next, for a page with no room for more.
type ComparePage[T any] struct {
	Of   []T
	Rows [][]atlas.Compared
	Asks string // the question a tap on one of them answers; empty for none
	// More and Fewer say that one can be added and one taken out.
	More, Fewer bool
}

// besideRow is a row of what is told of each; empty is what no source gives.
type besideRow[T any] struct {
	name string
	told func(T) string
}

// cellLetters are how much of a long record a cell may hold: more than any has, then less where
// the page has no room.
var cellLetters = []int{1000, 200, 140, 90, 60, 40}

// sideBySide is such a page while a is asked, the rows in the one order they are given in.
func sideBySide[T, V any](of []T, a Asking, shown func(T) V, rows []besideRow[T]) ComparePage[V] {
	const rest = " (the rest is on its page)"
	page := ComparePage[V]{More: len(of) < MostBeside, Fewer: len(of) > leastCompared}
	switch a {
	case WhichChanges:
		page.Asks = "Which one gives way? Tap it."
	case WhichGoes:
		page.Asks = "Which one goes? Tap it."
	}
	for _, o := range of {
		page.Of = append(page.Of, shown(o))
	}
	for _, most := range cellLetters {
		var some []atlas.Compared
		for _, r := range rows {
			row := atlas.Compared{Name: r.name}
			for _, o := range of {
				whole := or(r.told(o), NotKnown)
				cell := atlas.Shortened(whole, most)
				if cell != whole {
					cell += rest
				}
				row.Cells = append(row.Cells, cell)
			}
			some = append(some, row)
		}
		page.Rows = append(page.Rows, some)
	}
	return page
}

// PickGroup is some things to pick from under a name.
type PickGroup[T any] struct {
	Name string
	Of   []T
}

// PickPage asks which thing stands beside the others: every one that does not yet. Near is the
// group of what is compared.
type PickPage[T any] struct {
	Asks   string
	Groups []PickGroup[T]
	Near   int
	ids    []string
}

// add has some more to pick from, if there are any; near says that what is compared is of these.
func (p *PickPage[T]) add(name string, some []T, id func(T) string, near bool) {
	if len(some) == 0 {
		return
	}
	if near {
		p.Near = len(p.Groups)
	}
	p.Groups = append(p.Groups, PickGroup[T]{name, some})
	for _, one := range some {
		p.ids = append(p.ids, id(one))
	}
}

// ID is that of the thing in place i among all of them; empty past the last.
func (p PickPage[T]) ID(i int) string {
	if i >= len(p.ids) {
		return ""
	}
	return p.ids[i]
}

// standing is what there is to show of the things side by side.
type standing int

const (
	together standing = iota // enough of them
	picking                  // the page that asks for another
	alone                    // one, on the page of its own
	gone                     // none
)

// Sides are the things of a subject that stand side by side. there says that a thing is held here;
// show goes to the page for a standing, with the ID of one alone; fromNone says that the first can be
// asked for with none chosen before.
type Sides struct {
	of       *[MostBeside]string
	place    *int
	there    func(id string) bool
	show     func(to standing, id string)
	fromNone bool
}

// ids are theirs, each once, without those that are not here.
func (s Sides) ids() (ids []string) {
	for _, id := range s.of {
		if s.there(id) && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids
}

func (s Sides) set(ids []string) {
	*s.of = [MostBeside]string{}
	copy(s.of[:], ids)
}

// Start puts a thing beside those chosen before; where there is no place left the one that has stood
// there longest gives way. With none to stand beside it, it asks for one.
func (s Sides) Start(id string) {
	if s.there(id) {
		s.set(keyed.Into(s.ids(), id, MostBeside, MostBeside))
	}
	s.asked()
}

// asked shows them where there are enough, else asks for one more.
func (s Sides) asked() {
	if len(s.ids()) < leastCompared {
		s.PickFor(MostBeside)
		return
	}
	s.show(together, "")
}

// Back shows them; one that stands alone on the page of its own.
func (s Sides) Back() { s.settle(together) }

// settle goes to a page of them where there are enough of them for it.
func (s Sides) settle(to standing) {
	switch ids := s.ids(); {
	case len(ids) >= leastCompared || to == picking && (len(ids) > 0 || s.fromNone):
		s.show(to, "")
	case len(ids) > 0:
		s.show(alone, ids[0])
	default:
		s.show(gone, "")
	}
}

// TakeOut takes out the one in place i.
func (s Sides) TakeOut(i int) {
	s.set(slices.Delete(s.ids(), i, i+1))
	s.Back()
}

// PickFor asks which thing stands in place i; past the last one it is that of one more.
func (s Sides) PickFor(i int) {
	*s.place = min(i, len(s.ids()))
	s.show(picking, "")
}

// Picked puts a thing where one was asked for.
func (s Sides) Picked(id string) {
	s.set(keyed.Into(s.ids(), id, *s.place, MostBeside))
	s.asked()
}

// mend puts back what a page kept from before has of them and no longer holds. on says which of
// their pages it is, if it is one.
func (s Sides) mend(to standing, on bool) {
	ids := s.ids()
	s.set(ids)
	*s.place = min(max(0, *s.place), len(ids), MostBeside-1)
	if on {
		s.settle(to)
	}
}
