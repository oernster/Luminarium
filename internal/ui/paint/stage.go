package paint

import (
	"image"

	"remarkablepro-common/domain/outlines"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/domain/mechanisms"
)

var styles = atlas.CutLines{
	mechanisms.Wire:    {Width: 4.5},
	mechanisms.Thin:    {Width: 2.5, Dashes: screens.Dashes{On: 12, Off: 10}},
	mechanisms.Light:   {Width: 5, Casing: 11, Waves: true},
	mechanisms.Hidden:  {Width: 5, Casing: 11, Dashes: screens.Dashes{On: 12, Off: 8}, Waves: true},
	mechanisms.Charge:  {Width: 5, Casing: 11, Dashes: screens.Dashes{On: 6, Off: 7}},
	mechanisms.Current: {Width: 8, Casing: 14},
}

// stage draws one of a mechanism in the middle of r as large as fits, with no words (FR-023). It
// answers where a place of the drawing stands on the page.
func (s *sheet) stage(of *mechanisms.Stage, r image.Rectangle, grain float64) func(outlines.Point) [2]float64 {
	return s.Cutaway(of, r, grain, styles)
}
