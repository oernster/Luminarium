// Package people is those who found out what light is and who made lamps, lasers and displays, with
// the houses some of them worked in.
package people

import (
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"
)

// Portrait is a picture of somebody. Later says that it was imagined after the sitter's life
// (FR-054). Part is what is taken of the copy, by its left, top, right and foot; all 0 for the whole.
type Portrait struct {
	Picture cited.Picture
	Later   bool
	Part    [4]int
}

// Person is one of them, else a house. Life is the dates of birth and death or that of the founding
// as a source prints them, empty where none does; Begun sorts them, 0 where no source has the year. Portrait is nil where no free
// one without doubt is held. Disputed is what the sources do not agree on about what they did; Credit are their own words on
// it (FR-055).
type Person struct {
	ID, Name, Role, Life string
	House                bool
	Place                string // of a house
	Begun                int
	Words                []cited.Words
	Article, Disputed    string
	Credit               []cited.Words
	Portrait             *Portrait
}

// List is the people by birth, then the houses by founding.
type List struct{ *keyed.List[Person] }

// New is a list of people and houses.
func New(all []Person) *List {
	return &List{keyed.New(all, func(p *Person) string { return p.ID })}
}

// Houses are the institutions, else the people.
func (l *List) Houses(houses bool) []*Person {
	return l.Where(func(p *Person) bool { return p.House == houses })
}

// Photograph is the key the portrait is kept by.
func (p *Person) Photograph() string { return "portrait-" + p.ID }
