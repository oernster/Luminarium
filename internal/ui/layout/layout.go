// Package layout is where everything sits on the app's screens, in pixels, in each layout: the
// places of the approved drawings. It draws nothing.
package layout

import (
	"image"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"
)

func rect(x, y, w, h int) image.Rectangle { return screens.Rect(x, y, w, h) }

// Geometry is one layout: what the apps share, then each of this one's pages.
type Geometry struct {
	atlas.Geometry

	Front      Front
	Kinds      Kinds
	Pixels     Pixels
	Spectrum   Spectrum
	Lasers     Lasers
	Collection Collection
	Object     Object
	Timeline   Timeline
	People     People
	Science    Science
	Optics     Optics
	Detectors  Detectors
	Laboratory Laboratory
	Matrix     Matrix
}

// The two layouts.
var (
	Landscape = of(surface.Landscape)
	Portrait  = of(surface.Portrait)
)

// For is the geometry of layout l.
func For(l surface.Layout) Geometry {
	if l == surface.Portrait {
		return Portrait
	}
	return Landscape
}

func of(l surface.Layout) Geometry {
	g := Geometry{Geometry: atlas.For(l)}
	for _, place := range []func(){g.front, g.kinds, g.pixels, g.spectrum, g.lasers, g.collection, g.object, g.timeline, g.people, g.science, g.optics, g.detectors, g.laboratory, g.matrix} {
		place()
	}
	return g
}

// edge is how far the pages keep from the sides of the screen.
func (g *Geometry) edge() int {
	if g.Wide() {
		return atlas.Margin
	}
	return atlas.Side
}
