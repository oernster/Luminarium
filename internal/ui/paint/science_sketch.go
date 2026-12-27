package paint

import (
	"image"
	"image/color"
	"maps"
	"math"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/ui/theme"
)

// A sketch is the drawing of one principle, about its middle in a room of sketchWide by sketchTall.
// The numbers in one are places in that room. None is to scale (FR-060).
type principleSketch = func(c canvas.Canvas)

const sketchWide, sketchTall = 290, 140

// sketchAt is a place on a sketch.
type sketchAt = [2]float64

// The widths of what a sketch is drawn with; sketchHead is the head of an arrow.
const (
	sketchFine = 4
	sketchThin = 5
	sketchLine = 6
	sketchBold = 7
	sketchHead = 20
)

// sketchDash is a line that is not all there: a second thing, a way or a normal.
var sketchDash = screens.Dashes{On: 12, Off: 7}

// principleSketches are the drawings by the ID of their principle.
var principleSketches = func() map[string]principleSketch {
	all := map[string]principleSketch{}
	for _, of := range []map[string]principleSketch{waveSketches, givingSketches, bendingSketches, polarisedSketches, seeingSketches, measuringSketches, detectingSketches} {
		maps.Copy(all, of)
	}
	return all
}()

// principleSketched draws the principle with an ID in a box, as large as it goes up to most times its size.
func (s *sheet) principleSketched(id string, r image.Rectangle, most float64) {
	draw := principleSketches[id]
	if draw == nil {
		s.Cut = append(s.Cut, "the drawing of "+id)
		return
	}
	k := min(most, float64(r.Dx())/sketchWide, float64(r.Dy())/sketchTall)
	draw(s.Within(k, r.Min.Add(r.Size().Div(2))))
}

// sketchLines draws lines from place to place.
func sketchLines(c canvas.Canvas, col color.Color, width float64, lines ...points) {
	screens.Strokes(c, col, width, lines...)
}

// sketchDashes draws a line in dashes.
func sketchDashes(c canvas.Canvas, col color.Color, width float64, line points) {
	screens.Dashed(c, line, width, sketchDash, col)
}

// sketchBox is a box with its corner at x, y.
func sketchBox(c canvas.Canvas, x, y, w, h float64, fill color.Color) {
	edged(c, points{{x, y}, {x + w, y}, {x + w, y + h}, {x, y + h}}, fill, sketchFine)
}

// sketchPlain is one with no line round it.
func sketchPlain(c canvas.Canvas, x, y, w, h float64, fill color.Color) {
	c.Polygon(points{{x, y}, {x + w, y}, {x + w, y + h}, {x, y + h}}, fill)
}

// sketchDot is a round thing.
func sketchDot(c canvas.Canvas, at sketchAt, radius float64, fill color.Color) {
	screens.Dot(c, at, radius, sketchFine, fill, theme.Black)
}

// sketchElectron is a charge: a round thing with a minus.
func sketchElectron(c canvas.Canvas, at sketchAt) {
	const round, half = 15, 7
	sketchDot(c, at, round, theme.Yellow)
	c.Line(at[0]-half, at[1], at[0]+half, at[1], sketchFine, theme.Black)
}

// sketchArrow is a plain arrow.
func sketchArrow(c canvas.Canvas, a, b sketchAt) {
	pointed(c, a, b, sketchThin, sketchHead, theme.Black)
}

// sketchPhoton is a light on its way, in so many turns.
func sketchPhoton(c canvas.Canvas, a, b sketchAt, turns int, col color.Color) {
	const swing = 10
	photon(c, a, b, sketchLine, swing, turns, col)
}

// sketchRay is a ray with an arrow half way along it.
func sketchRay(c canvas.Canvas, a, b sketchAt, col color.Color) {
	cased(c, a, b, sketchBold, screens.Dashes{}, col)
}

// sketchWord writes the letter that something on a sketch is known by.
func sketchWord(c canvas.Canvas, word string, x, y, px int, st canvas.Style) {
	c.StyledText(word, x, y, px, st, theme.Black, canvas.Middle)
}

// sketchArc is a part of a circle, from one angle to another in degrees; 0 is to the right and 90 up.
func sketchArc(mid sketchAt, radius, from, to float64) (out points) {
	const parts = 40
	for i := range parts + 1 {
		sin, cos := math.Sincos((from + (to-from)*float64(i)/parts) * math.Pi / 180)
		out = append(out, sketchAt{mid[0] + radius*cos, mid[1] - radius*sin})
	}
	return out
}

// sketchWave is a wave from one place to another on the same height, in so many turns, smooth when
// the sketch is enlarged; it swings down first where the swing is more than nought.
func sketchWave(from, to, y, swing float64, turns int) points {
	return sketchCurve(from, to, func(x float64) float64 {
		return -y - swing*math.Sin(2*math.Pi*float64(turns)*(x-from)/(to-from))
	})
}

// sketchCurve is y as a function of x from one place to another; up is up.
func sketchCurve(from, to float64, of func(x float64) float64) (out points) {
	const parts = 120
	for i := range parts + 1 {
		x := from + (to-from)*float64(i)/parts
		out = append(out, sketchAt{x, -of(x)})
	}
	return out
}

// sketchSource gives light all round: a disc with rays.
func sketchSource(c canvas.Canvas, at sketchAt, radius float64, fill color.Color) {
	const rays, gap, long = 8, 7, 12
	for i := range rays {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / rays)
		c.Line(at[0]+(radius+gap)*cos, at[1]+(radius+gap)*sin, at[0]+(radius+gap+long)*cos, at[1]+(radius+gap+long)*sin, sketchThin, theme.Black)
	}
	sketchDot(c, at, radius, fill)
}

// sketchAxes are the two lines that a curve stands on.
func sketchAxes(c canvas.Canvas) {
	sketchLines(c, theme.Black, sketchThin, points{{-110, -62}, {-110, 62}, {116, 62}})
}
