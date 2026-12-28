// Package mechanisms is how a light source or a display works: words step by step; for some of them
// a schematic drawing of each stage too.
package mechanisms

import (
	"slices"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/cutaway"
	"remarkablepro-common/domain/keyed"
)

// Part is one of a mechanism's with what it does.
type Part struct {
	Name  string
	Words cited.Words
}

// Step is one of how it works, with the stages of the drawing it is told of, from 1.
type Step struct {
	Words  cited.Words
	Stages []int
}

// Mechanism is one of them. Stages is how many its drawing has, 0 for one with no drawing.
type Mechanism struct {
	ID, Name                         string
	Display                          bool
	Explains                         []cited.Words
	Parts                            []Part
	Steps                            []Step
	History, Disputed, Forms, Differ []cited.Words
	Article                          string
	Stages                           int
	Unlike                           string // how the drawing departs from what a sentence tells, for the reader
}

// At are the steps told of a stage, from 1.
func (m *Mechanism) At(stage int) (out []Step) {
	for _, s := range m.Steps {
		if slices.Contains(s.Stages, stage) {
			out = append(out, s)
		}
	}
	return out
}

// The parts of a drawing are the shared ones.
type (
	Pattern = cutaway.Pattern
	Style   = cutaway.Style
	Surface = cutaway.Surface
	Line    = cutaway.Line
	Label   = cutaway.Label
	Stage   = cutaway.Stage
)

// Patterns and Styles are all that the drawings use.
var (
	Patterns = cutaway.Patterns
	Styles   = []Style{Wire, Thin, Light, Hidden, Charge, Current}
)

// The styles: a wire or an edge, a help line, light on its way, light that nobody sees, a charge
// that moves and a current.
const (
	Wire          = cutaway.Wire
	Thin          = cutaway.Thin
	Light   Style = "light"
	Hidden  Style = "hidden"
	Charge  Style = "charge"
	Current Style = "current"
)

// List is the mechanisms with their drawings, each by the ID of its own.
type List struct {
	*keyed.List[Mechanism]
	drawn map[string][]Stage
}

// New is a list of mechanisms with the drawings of those that have one.
func New(all []Mechanism, drawn map[string][]Stage) *List {
	return &List{keyed.New(all, func(m *Mechanism) string { return m.ID }), drawn}
}

// Drawn are the stages of a mechanism's drawing; none for one without.
func (l *List) Drawn(id string) []Stage { return l.drawn[id] }

// Of are the mechanisms of the displays, else those of the light sources.
func (l *List) Of(displays bool) []*Mechanism {
	return l.Where(func(m *Mechanism) bool { return m.Display == displays })
}
