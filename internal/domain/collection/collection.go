// Package collection is the lamps, tubes, lasers and displays that museums hold.
package collection

import (
	"slices"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/keyed"
)

// Family is the objects that belong together; Object is the ID of the one its card shows.
type Family struct{ ID, Name, Object string }

// Object is one thing in a museum. A text is as its museum's record has it and empty where the
// record has nothing; Year is where it stands among the others, below 0 before our era.
type Object struct {
	ID, Name, Maker, Date, Place string
	Materials, Size              string
	Museum, Own, Number          string // no Museum for a piece that is none of a museum's; Own is its name where that is not English
	Family, Kind, Region         string // no Kind where the record does not say; no Region where it is only guessed
	Year                         int
	Dated                        bool
	Is                           string // what the record says it is, as "patent model"
	Notice                       string // the word for what is not an original; empty for one
	Strong                       bool   // its photograph is good enough for the front page
	Page, Record                 string // the address of its record and that record's licence
	Words                        *cited.Words
	Picture                      *cited.Picture
	Makers                       []string // the people its record names as its makers without doubt
}

// Undated is the century of an object whose record has no date.
const Undated = "undated"

// Century is the one an object is from, as dates has it; Undated for none. A span that starts
// with a round hundred is of the century that follows it, as people say it.
func (o *Object) Century() string {
	if !o.Dated {
		return Undated
	}
	if o.Year > 0 {
		return dates.Century(o.Year + 1)
	}
	return dates.Century(o.Year)
}

// List is the families and the objects, the objects by date with those of none last.
type List struct {
	Families *keyed.List[Family]
	Objects  *keyed.List[Object]
}

// New is a list of these.
func New(families []Family, objects []Object) *List {
	return &List{
		Families: keyed.New(families, func(f *Family) string { return f.ID }),
		Objects:  keyed.New(objects, func(o *Object) string { return o.ID }),
	}
}

// OfKind are the objects of a kind; By those somebody made.
func (l *List) OfKind(id string) []*Object {
	return l.Objects.Where(func(o *Object) bool { return o.Kind == id })
}

func (l *List) By(maker string) []*Object {
	return l.Objects.Where(func(o *Object) bool { return slices.Contains(o.Makers, maker) })
}
