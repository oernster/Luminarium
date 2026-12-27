// Package moments is the story of light: dated events, each as its source tells it.
package moments

import (
	"slices"
	"strings"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"
)

// Sorts are what a moment may be, in the order they are offered (FR-051).
var Sorts = []string{"publication", "demonstration", "experiment", "patent granted", "sale", "making", "patent filed", "adoption", "ruling", "founding", "award", "proposal"}

// Regions are the parts of the world, in the order of their lines of time (FR-048).
var Regions = []string{"Europe", "Asia", "Africa", "North America"}

// Record is a paper or a patent of which only the number, the title and the dates are taken.
type Record struct{ Kind, Number, Title, Date, Address string }

// Other is a date that another source gives for the same event or that a record does; Words has no
// sentence where only the date is taken (FR-050).
type Other struct {
	Date  string
	Words cited.Words
}

// Moment is one of them. Exact says how well its date is known. Region is one or two parts of the
// world with "and" between them. Disputed is what is not settled about who did it.
type Moment struct {
	ID, Label, Date string
	Year            int
	Exact           string
	Place, Region   string
	Sort            string
	Words           []cited.Words
	Article         string
	Kinds, People   []string
	Disputed        string
	Record          *Record
	Others          []Other
}

// Parts are the parts of the world a moment stands in.
func (m *Moment) Parts() []string { return strings.Split(m.Region, " and ") }

// Story is a chosen row of moments, step by step (FR-046).
type Story struct {
	ID, Name string
	Moments  []string
}

// List is the moments by date with the stories.
type List struct {
	*keyed.List[Moment]
	Stories *keyed.List[Story]
}

// New is a list of moments and stories.
func New(all []Moment, stories []Story) *List {
	return &List{keyed.New(all, func(m *Moment) string { return m.ID }), keyed.New(stories, func(s *Story) string { return s.ID })}
}

// Of are the moments of a kind; With those that somebody had a part in.
func (l *List) Of(kind string) []*Moment {
	return l.Where(func(m *Moment) bool { return slices.Contains(m.Kinds, kind) })
}

func (l *List) With(person string) []*Moment {
	return l.Where(func(m *Moment) bool { return slices.Contains(m.People, person) })
}

// Told are the stories a moment is in.
func (l *List) Told(moment string) []*Story {
	return l.Stories.Where(func(s *Story) bool { return slices.Contains(s.Moments, moment) })
}
