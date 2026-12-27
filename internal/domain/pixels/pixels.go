// Package pixels is how the coloured parts of a display's pixels lie: one cell that is repeated over
// the whole panel (FR-029).
package pixels

import (
	"math"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"
	"remarkablepro-common/domain/outlines"
)

// Part is one coloured part of a cell. Its letter tells it without its colour.
type Part struct {
	Name, Colour, Pattern string
	Shapes                []outlines.Shape
}

// Letter is the first of the colour's name.
func (p Part) Letter() string { return string(p.Name[0] - 'a' + 'A') }

// Layout is one of them, in pixels across to the right and down. Cell is what is repeated, with
// Pixels of the display's own in it; Outline goes round one pixel. Chosen says what of the drawing
// no source gives. Shown is how much of it a small drawing shows, so that a letter has room.
type Layout struct {
	ID, Name, Whole string
	Words           []cited.Words
	Article         string
	Cell, Shown     [2]float64
	Pixels          int
	Parts           []Part
	Outline         []outlines.Point
	Chosen          string
}

// Colours are the names of the colours in it, each once, in the order they come.
func (l *Layout) Colours() (out []Part) {
	seen := map[string]bool{}
	for _, p := range l.Parts {
		if !seen[p.Name] {
			seen[p.Name] = true
			out = append(out, p)
		}
	}
	return out
}

// OutlinesOne says that the outline goes round one pixel. That of a layout whose parts serve several
// goes round them all.
func (l *Layout) OutlinesOne() bool {
	var twice float64
	for i, p := range l.Outline {
		next := l.Outline[(i+1)%len(l.Outline)]
		twice += p[0]*next[1] - next[0]*p[1]
	}
	const half = 0.5 // of a pixel more or less: a layout may be drawn round its parts
	return math.Abs(math.Abs(twice)/2-l.Cell[0]*l.Cell[1]/float64(l.Pixels)) < half
}

// List is the layouts in the order they are shown.
type List = keyed.List[Layout]

// New is a list of layouts.
func New(all []Layout) *List {
	return keyed.New(all, func(l *Layout) string { return l.ID })
}
