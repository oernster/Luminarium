package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/domain/laboratory"
	"luminarium/internal/ui/theme"
)

// points are places on a drawing, one after another; hundred is all of a side, of which a part
// takes so many.
type points = [][2]float64

const hundred = 100

// closed is a line that comes back to where it starts.
func closed(of points) points { return append(of[:len(of):len(of)], of[0]) }

// framed is a line round a box, along its edge; what is in it stays.
func framed(c canvas.Canvas, r image.Rectangle, width float64) {
	x0, y0, x1, y1 := float64(r.Min.X), float64(r.Min.Y), float64(r.Max.X), float64(r.Max.Y)
	screens.Strokes(c, theme.Black, width, closed(points{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}))
}

// edged is a shape with a line round it.
func edged(c canvas.Canvas, of points, fill color.Color, width float64) {
	c.Polygon(of, fill)
	screens.Strokes(c, theme.Black, width, closed(of))
}

// along is the way from a to b: its direction and how long it is.
func along(a, b [2]float64) (cos, sin, long float64) {
	long = math.Hypot(b[0]-a[0], b[1]-a[1])
	return (b[0] - a[0]) / long, (b[1] - a[1]) / long, long
}

// headed is the head of an arrow whose point is at b, so long and broad times that to each side;
// base is where its line ends.
func headed(a, b [2]float64, long, broad float64) (head points, base [2]float64) {
	cos, sin, _ := along(a, b)
	base = [2]float64{b[0] - long*cos, b[1] - long*sin}
	return points{b, {base[0] - long*broad*sin, base[1] + long*broad*cos}, {base[0] + long*broad*sin, base[1] - long*broad*cos}}, base
}

// pointed is a line with a head at its end.
func pointed(c canvas.Canvas, a, b [2]float64, width, head float64, col color.Color) {
	const broad = .5
	shape, base := headed(a, b, head, broad)
	c.Line(a[0], a[1], base[0], base[1], width, col)
	c.Polygon(shape, col)
}

// waving is the way from a to b as a wave of so many turns that swings so far to each side.
func waving(a, b [2]float64, swing float64, turns int) (out points) {
	const each = 14 // points to a turn
	cos, sin, long := along(a, b)
	for i := range turns*each + 1 {
		gone := float64(i) / float64(turns*each)
		off := swing * math.Sin(2*math.Pi*float64(turns)*gone)
		out = append(out, [2]float64{a[0] + cos*long*gone - sin*off, a[1] + sin*long*gone + cos*off})
	}
	return out
}

// photon draws light on its way: a wave with the head of an arrow.
func photon(c canvas.Canvas, a, b [2]float64, width, swing float64, turns int, col color.Color) {
	const head, broad = 22, .55
	shape, base := headed(a, b, head, broad)
	screens.Strokes(c, col, width, waving(a, base, swing, turns))
	c.Polygon(shape, col)
}

// cased draws a ray in a black edge with the head of an arrow half way along it, in dashes where
// they have a length.
func cased(c canvas.Canvas, a, b [2]float64, width float64, d screens.Dashes, col color.Color) {
	const edge, size, turn, headEdge = 6, 24, 2.4, 4
	for _, v := range []struct {
		width float64
		col   color.Color
	}{{width + edge, theme.Black}, {width, col}} {
		if d.On > 0 {
			screens.Dashed(c, points{a, b}, v.width, d, v.col)
		} else {
			c.Line(a[0], a[1], b[0], b[1], v.width, v.col)
		}
	}
	way, mid := math.Atan2(b[1]-a[1], b[0]-a[0]), [2]float64{(a[0] + b[0]) / 2, (a[1] + b[1]) / 2}
	var head points
	for _, k := range []float64{0, turn, -turn} {
		sin, cos := math.Sincos(way + k)
		head = append(head, [2]float64{mid[0] + size*cos, mid[1] + size*sin})
	}
	edged(c, head, col, headEdge)
}

// scienceTile shows light that makes an excited atom send out more of the same.
func (s *sheet) scienceTile(r image.Rectangle) {
	stimulatedSketch(s.Within(math.Min(float64(r.Dx())/sketchWide, float64(r.Dy())/sketchTall), r.Min.Add(r.Size().Div(2))))
}

// stimulatedSketch is that drawing about its middle.
func stimulatedSketch(c canvas.Canvas) {
	const (
		level, long, line              = 48, 48, 6
		from, to, arrow, head          = -32, 40, 5, 20
		atom, edge                     = 14, 4
		width, swing, turns            = 6, 11, 3
		far, near, begins, ends, apart = -134, -22, 24, 136, 20
	)
	for _, y := range []float64{-level, level} {
		c.Line(-long, y, long, y, line, theme.Black)
	}
	pointed(c, [2]float64{0, from}, [2]float64{0, to}, arrow, head, theme.Black)
	screens.Dot(c, [2]float64{0, -level}, atom, edge, theme.Atom, theme.Black)
	photon(c, [2]float64{far, 0}, [2]float64{near, 0}, width, swing, turns, theme.Photon)
	for _, y := range []float64{-apart, apart} {
		photon(c, [2]float64{begins, y}, [2]float64{ends, y}, width, swing, turns, theme.Photon)
	}
}

// laboratoryTile shows a ray at a border at its true angles.
func (s *sheet) laboratoryTile(r image.Rectangle, of laboratory.Border) {
	const line, normal, on, off, inside = 5, 4, 16, 12, .99
	x, y := float64(r.Min.X+r.Max.X)/2, float64(r.Min.Y+r.Max.Y)/2
	s.Fill(image.Rect(r.Min.X, int(y), r.Max.X, r.Max.Y), theme.Glass)
	s.Line(float64(r.Min.X), y, float64(r.Max.X), y, line, theme.Black)
	screens.Dashed(s.Canvas, points{{x, float64(r.Min.Y)}, {x, float64(r.Max.Y)}}, normal, screens.Dashes{On: on, Off: off}, theme.Black)
	if bent, goes := of.Bent(); goes {
		_, cos := math.Sincos(inRadians(bent))
		s.rays([2]float64{x, y}, float64(r.Dy())/2/cos*inside, of)
	}
}

func inRadians(d laboratory.Degrees) float64 { return float64(d) * math.Pi / 180 }

// rays draws the three at a border, each so long from where they meet: the one that comes from the
// upper left, the one sent back and the one that goes on, where one does (FR-076, FR-077).
func (s *sheet) rays(at [2]float64, long float64, of laboratory.Border) {
	const width, on, off = 11, 26, 14
	to := func(d laboratory.Degrees, across, down float64) [2]float64 {
		sin, cos := math.Sincos(inRadians(d))
		return [2]float64{at[0] + across*long*sin, at[1] + down*long*cos}
	}
	cased(s.Canvas, to(of.Angle, -1, -1), at, width, screens.Dashes{}, theme.Comes)
	cased(s.Canvas, at, to(of.Angle, 1, -1), width, screens.Dashes{On: on, Off: off}, theme.Back)
	if bent, goes := of.Bent(); goes {
		cased(s.Canvas, at, to(bent, 1, 1), width, screens.Dashes{}, theme.GoesOn)
	}
}
