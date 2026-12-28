package paint

import (
	"image/color"

	"remarkablepro-common/domain/outlines"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"luminarium/internal/domain/mechanisms"
	"luminarium/internal/ui/theme"
)

// patterned is what a surface of a colour has at each place of the page.
func patterned(colour string, of mechanisms.Pattern, grain float64) func(x, y float64) color.RGBA {
	return atlas.Patterned(theme.Named(colour), of, grain)
}

// mapped are the points of an outline where they stand on the page.
func mapped(of []outlines.Point, at func(outlines.Point) [2]float64) (out points) {
	for _, q := range of {
		out = append(out, at(q))
	}
	return out
}

// shaped fills a shape but for its holes and draws a line round it and round them.
func shaped(c canvas.Canvas, of outlines.Shape, at func(outlines.Point) [2]float64, fill func(x, y float64) color.RGBA, edge float64) {
	atlas.Shaped(c, of, at, fill, edge)
}
