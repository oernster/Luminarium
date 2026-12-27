// Package optics is what steers light and what finds it: the optical components and the detectors.
package optics

import (
	"slices"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"

	"luminarium/internal/domain/science"
)

// Fact is a short line in the app's own words, as "Made of" with what it is made of.
type Fact struct{ Name, Value string }

// Part is an optical component (FR-090). Short says what it does, for the list; Shows is the
// principle whose formula its page has, empty for none; Experiment is the one of the laboratory
// that tries it and Kinds are the kinds of light or display it is found in. Key says what the marks of
// its drawing are, empty for one that has its own.
type Part struct {
	ID, Name, Short string
	Also            []string // other names it is found by
	Facts           []Fact
	Words           []cited.Words
	Article         string
	Principles      []string
	Shows           string
	Experiment      string
	Key             string
	Kinds           []string
}

// List is the components in their order.
type List struct{ *keyed.List[Part] }

// New is a list of components.
func New(all []Part) *List {
	return &List{keyed.New(all, func(p *Part) string { return p.ID })}
}

// Figure is a figure of a detector with what it holds for: none stands alone.
type Figure struct{ What, Value, Given string }

// Detector is what finds light or its neighbours (FR-091). Picture says that it is used for a
// picture, which is worked on from its readings; any other is used for a reading alone. Bands are
// those its article names a use in; Steps say how it works, as its drawing numbers them; Key says what
// the other marks of that drawing are.
type Detector struct {
	ID, Name   string
	Also       []string // other names it is found by
	Picture    bool
	Bands      []string
	Steps      []string
	Key        string
	Facts      []Fact
	Figures    []Figure
	Words      []cited.Words
	Article    string
	Principles []string
}

// Serves says that it is used in a band.
func (d *Detector) Serves(band string) bool { return slices.Contains(d.Bands, band) }

// Saying is what a source says of what the detectors give, such as a reading.
type Saying struct {
	ID    string
	Words []cited.Words
}

// Detectors are they in their order with what is said of what they give.
type Detectors struct {
	*keyed.List[Detector]
	Said *keyed.List[Saying]
}

// NewDetectors is a list of detectors.
func NewDetectors(all []Detector, said []Saying) *Detectors {
	return &Detectors{keyed.New(all, func(d *Detector) string { return d.ID }), keyed.New(said, func(s *Saying) string { return s.ID })}
}

// Serving are the detectors of a band, those that serve the fewest others first.
func (l *Detectors) Serving(band string) []*Detector {
	of := l.Where(func(d *Detector) bool { return d.Serves(band) })
	slices.SortStableFunc(of, func(a, b *Detector) int { return len(a.Bands) - len(b.Bands) })
	return of
}

// FormulaOf is the formula that a component's page shows; nil for none.
func (p *Part) FormulaOf(from *science.List) *science.Formula {
	if of := from.One(p.Shows); of != nil {
		return of.Formula
	}
	return nil
}
