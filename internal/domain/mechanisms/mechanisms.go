// Package mechanisms is how a light source or a display works: words step by step; for some of them
// a schematic drawing of each stage too.
package mechanisms

import (
	"slices"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"
	"remarkablepro-common/domain/outlines"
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

// Pattern is what tells a surface apart without its colour (NFR-004); Style how a line is drawn.
type (
	Pattern string
	Style   string
)

// Patterns and Styles are all that the drawings use.
var (
	Patterns = []Pattern{"plain", "up", "down", "cross", "level", "upright", "grid", "dots", "dashes", "waves", "wide_up", "checks"}
	Styles   = []Style{Wire, Thin, Light, Hidden, Charge, Current}
)

// The styles: a wire or an edge, a help line, light on its way, light that nobody sees, a charge
// that moves and a current.
const (
	Wire    Style = "wire"
	Thin    Style = "thin"
	Light   Style = "light"
	Hidden  Style = "hidden"
	Charge  Style = "charge"
	Current Style = "current"
)

// Moves says that a line of the style ends in an arrow.
func (s Style) Moves() bool { return s != Wire && s != Thin }

// Surface is a part as it is drawn at one stage. Its colour is six hexadecimal digits.
type Surface struct {
	Name, Colour string
	Pattern      Pattern
	Shapes       []outlines.Shape
}

// Line goes along its points.
type Line struct {
	Name, Colour string
	Style        Style
	Points       []outlines.Point
}

// Label is what stands at one side of a drawing with a line to a place on it.
type Label struct {
	Words string
	Right bool
	To    outlines.Point
}

// Stage is one of the drawings of a mechanism: across to the right and down, in its own units.
type Stage struct {
	Name     string
	Surfaces []Surface
	Lines    []Line
	Labels   []Label
}

// Box is the room that the surfaces and the lines take: left, top, right and foot.
func (s Stage) Box() (box [4]float64) {
	first := true
	take := func(points []outlines.Point) {
		for _, p := range points {
			if first {
				box, first = [4]float64{p[0], p[1], p[0], p[1]}, false
			}
			box = [4]float64{min(box[0], p[0]), min(box[1], p[1]), max(box[2], p[0]), max(box[3], p[1])}
		}
	}
	for _, v := range s.Surfaces {
		for _, g := range v.Shapes {
			take(g.Outline)
		}
	}
	for _, l := range s.Lines {
		take(l.Points)
	}
	return box
}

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
