package paint

import (
	"image"
	"math"
	"slices"

	"remarkablepro-common/ui/canvas"
)

// labels keeps the words on a drawing clear of its lines and of one another, whatever the settings
// make of it.
type labels struct {
	s     *sheet
	in    image.Rectangle // where words may stand
	taken []image.Rectangle
	lines []points
}

// labelling starts the labels of a drawing in r.
func (s *sheet) labelling(r image.Rectangle) *labels {
	const inside = 8
	return &labels{s: s, in: r.Inset(inside)}
}

// keep holds words off a line; hold off a place.
func (l *labels) keep(lines ...points)       { l.lines = append(l.lines, lines...) }
func (l *labels) hold(of ...image.Rectangle) { l.taken = append(l.taken, of...) }

// round is a place about a point.
func about(at [2]float64, reach float64) image.Rectangle {
	return image.Rect(int(at[0]-reach), int(at[1]-reach), int(at[0]+reach), int(at[1]+reach))
}

// boxed is what a line of words takes up.
func (l *labels) boxed(words string, at image.Point, px int, st canvas.Style, a canvas.Anchor) image.Rectangle {
	const over, under, hundredths, air = 76, 24, 100, 4
	w := l.s.WidthOf(words, px, st)
	x := at.X
	switch a {
	case canvas.Middle:
		x -= w / 2
	case canvas.End:
		x -= w
	}
	return image.Rect(x-air, at.Y-px*over/hundredths-air, x+w+air, at.Y+px*under/hundredths+air)
}

// free says that nothing is in r's way.
func (l *labels) free(r image.Rectangle) bool {
	if !r.In(l.in) || slices.ContainsFunc(l.taken, r.Overlaps) {
		return false
	}
	return !slices.ContainsFunc(l.lines, func(of points) bool { return crosses(of, r) })
}

// crosses says that a line runs through r.
func crosses(of points, r image.Rectangle) bool {
	const half = 5 // of a line's own width
	x0, y0, x1, y1 := float64(r.Min.X-half), float64(r.Min.Y-half), float64(r.Max.X+half), float64(r.Max.Y+half)
	for i := 1; i < len(of); i++ {
		a, b := of[i-1], of[i]
		if math.Max(a[0], b[0]) < x0 || math.Min(a[0], b[0]) > x1 || math.Max(a[1], b[1]) < y0 || math.Min(a[1], b[1]) > y1 {
			continue
		}
		// The part of the piece that lies between each pair of sides.
		from, to := 0., 1.
		for k, side := range [2][2]float64{{x0, x1}, {y0, y1}} {
			d := b[k] - a[k]
			if d == 0 {
				continue
			}
			p, q := (side[0]-a[k])/d, (side[1]-a[k])/d
			from, to = math.Max(from, math.Min(p, q)), math.Min(to, math.Max(p, q))
		}
		if from <= to {
			return true
		}
	}
	return false
}

// put draws words where the drawing wants them. Where something is in the way they stand as near to
// that as there is room. It answers what they take up.
func (l *labels) put(words string, at image.Point, px int, st canvas.Style, a canvas.Anchor) image.Rectangle {
	r := l.boxed(words, at, px, st, a)
	if !l.free(r) {
		middle := [2]float64{float64(r.Min.X+r.Max.X) / 2, float64(r.Min.Y+r.Max.Y) / 2}
		return l.near(words, middle, px, st, 0)
	}
	return l.write(words, r, px, st)
}

// near draws words as close to a point as there is room, at least so far from it.
func (l *labels) near(words string, to [2]float64, px int, st canvas.Style, least float64) image.Rectangle {
	const step = 6
	r := l.boxed(words, image.Point{}, px, st, canvas.Start)
	r = r.Sub(r.Min)
	type place struct {
		at  image.Point
		far float64
	}
	var places []place
	for y := l.in.Min.Y; y+r.Dy() <= l.in.Max.Y; y += step {
		for x := l.in.Min.X; x+r.Dx() <= l.in.Max.X; x += step {
			at := image.Pt(x, y)
			if far := l.far(r.Add(at), to, least > 0); far >= least {
				places = append(places, place{at, far})
			}
		}
	}
	slices.SortStableFunc(places, func(p, q place) int { return int(math.Copysign(1, p.far-q.far)) })
	for _, p := range places {
		if l.free(r.Add(p.at)) {
			return l.write(words, r.Add(p.at), px, st)
		}
	}
	l.s.Cut = append(l.s.Cut, "no clear place for "+words)
	return image.Rectangle{}
}

// far is how far a place is from a point: from its edge, else from its middle. What stands to the
// left or lower counts as a little farther.
func (l *labels) far(r image.Rectangle, to [2]float64, edge bool) float64 {
	const lower = .2
	x, y := float64(r.Min.X+r.Max.X)/2, float64(r.Min.Y+r.Max.Y)/2
	dx, dy := x-to[0], y-to[1]
	if edge {
		dx = math.Max(0, math.Abs(dx)-float64(r.Dx())/2)
		dy = math.Max(0, math.Abs(dy)-float64(r.Dy())/2)
	}
	return math.Hypot(dx, dy) + lower*(math.Max(0, to[0]-x)+math.Max(0, y-to[1]))
}

// write draws words in the place they take up.
func (l *labels) write(words string, r image.Rectangle, px int, st canvas.Style) image.Rectangle {
	base := l.boxed(words, image.Point{}, px, st, canvas.Start)
	l.s.Haloed(words, r.Min.Sub(base.Min), px, st, canvas.Start)
	l.hold(r)
	return r
}
