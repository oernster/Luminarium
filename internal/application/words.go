package application

import (
	"fmt"

	"luminarium/internal/domain/kinds"
)

// Subtitle is the line under the app's name on the front page and on About.
const Subtitle = "Explore the making of light."

// Kinds of page (FR-002).
const (
	sourced = "Sources"
	worked  = "Worked out"
	// schematic is of a drawing of the app's own.
	schematic = "Schematic"
)

const (
	// notFor ends every subject's part of About these figures.
	notFor = "This is for exploring. It does not hold every important lamp or display. The objects are those that open collections let everybody use; how many there are of a kind or from a place says nothing about how many were made there. Luminarium is not connected with any museum nor with any maker of lamps or displays."
	// panel is what no page can show (FR-034).
	panel = "This panel shows neither the true colour nor the brightness of light."
)

// NotKnown stands for what no source gives (FR-005).
const NotKnown = "not known"

// NotAnObject marks a photograph of a kind that is no museum's piece (FR-022).
const NotAnObject = "no object of this kind here"

var names = [subjects]string{
	Light: "Light sources", Displays: "Displays", Spectrum: "Spectrum", Lasers: "Masers and lasers", Collection: "Collection",
	Timeline: "Timeline", People: "People", Science: "Science", Laboratory: "Laboratory",
	Optics: "Optics", Detectors: "Detectors",
}

func (s Subject) String() string { return names[s] }

// under are the lines under the subjects' names on their tiles, with how many of each are built
// in.
func (d *Desk) under() (out [subjects]string) {
	return [subjects]string{
		Light:      fmt.Sprintf("%d kinds", len(d.Kinds.In(kinds.Sources))),
		Displays:   fmt.Sprintf("%d kinds", len(d.Kinds.In(kinds.Displays))),
		Spectrum:   fmt.Sprintf("%d bands", len(d.Spectrum.All())),
		Lasers:     fmt.Sprintf("%d families", len(d.Lasers.All())),
		Collection: fmt.Sprintf("%d objects", len(d.Collection.Objects.All())),
		Timeline:   fmt.Sprintf("%d moments", len(d.Moments.All())),
		People:     fmt.Sprintf("%d lives, %d institutions", len(d.People.Houses(false)), len(d.People.Houses(true))),
		Science:    fmt.Sprintf("%d principles", len(d.Science.All())),
		Laboratory: fmt.Sprintf("%d experiments", len(experiments)),
		Optics:     fmt.Sprintf("%d components", len(d.Optics.All())),
		Detectors:  fmt.Sprintf("%d kinds", len(d.Detectors.All())),
	}
}

// or is words; it is others where there are none.
func or(words, others string) string {
	if words == "" {
		return others
	}
	return words
}
