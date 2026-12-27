// Package science is why there is light and how it is seen: the principles, with the figures that
// sources give of lamps and displays.
package science

import (
	"slices"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"
)

// Group is what a principle is about (FR-060).
type Group int

// The groups, in the order they are listed.
const (
	Waves Group = iota
	Giving
	Bending
	Polarised
	Seeing
	Measuring
	Detecting
	Groups // how many there are
)

// String is the group's name.
func (g Group) String() string {
	return [Groups]string{"Waves and photons", "Giving light", "Bending and spreading", "Polarisation", "Seeing and colour", "Measuring light", "Detecting light"}[g]
}

// Letter is one of a formula's with what it stands for and the unit it is in, empty for none.
type Letter struct{ Letter, Means, Unit string }

// Formula is one with each of its letters explained (FR-061).
type Formula struct {
	Text    string
	Letters []Letter
	From    cited.Source
}

// Principle is one of them. Formula is nil where it has none; Experiment is the ID of the one that
// shows it, empty for none.
type Principle struct {
	ID, Title        string
	Group            Group
	Words            []cited.Words
	Article          string
	Formula          *Formula
	Experiment       string
	Near, Mechanisms []string
}

// Figure is one as its source gives it, never apart from what it is of and what it was measured at
// (FR-025, FR-062). Thing is what it is a figure of. A count over a list has its Least, Middle and
// Most in Value and how many were counted in Count. Said is the sentence, for a figure that is
// taken from one.
type Figure struct {
	ID, Thing, Quantity string
	Value, Unit         string
	Of, Given           string
	Count               int
	Said                string
	From                cited.Source
}

// Efficacy is the quantity that says how much light a watt gives.
const Efficacy = "luminous efficacy"

// List is the principles, group by group, with the figures.
type List struct {
	*keyed.List[Principle]
	Figures *keyed.List[Figure]
}

// New is a list of principles and figures.
func New(all []Principle, figures []Figure) *List {
	return &List{keyed.New(all, func(p *Principle) string { return p.ID }), keyed.New(figures, func(f *Figure) string { return f.ID })}
}

// Of are the principles of a group; In those that a mechanism shows; Shown those that an experiment
// does.
func (l *List) Of(g Group) []*Principle {
	return l.Where(func(p *Principle) bool { return p.Group == g })
}

func (l *List) In(mechanism string) []*Principle {
	return l.Where(func(p *Principle) bool { return slices.Contains(p.Mechanisms, mechanism) })
}

func (l *List) Shown(experiment string) []*Principle {
	return l.Where(func(p *Principle) bool { return p.Experiment == experiment })
}
