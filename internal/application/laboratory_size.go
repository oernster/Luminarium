package application

import (
	"math"

	"luminarium/internal/domain/laboratory"
)

// SurfaceDrawing is a lamp over a surface, whose tilt is drawn true (FR-084).
type SurfaceDrawing struct {
	Tilt                         laboratory.Degrees
	Intensity, Distance, Tilted  string
	Whole, Brief, Facing, Normal string // what is drawn true, in more words and in fewer; what faces what
}

func (d *Desk) surfacePage(of *LaboratoryPage) {
	const (
		reach, headroom = 2.5, 4.8 // of the distance; of the light on a surface that faces the lamp
		across, up      = 5, 6     // steps of the scales at most
		near, far       = 1.12, 1.94
		closest         = 100 // a part of the chart: where the curve of no light starts
	)
	l := laboratory.Lamp{Intensity: laboratory.Candela(d.in(KnobIntensity)), Distance: laboratory.Metres(d.in(KnobDistance)), Tilt: laboratory.Degrees(d.in(KnobTilt))}
	falls := func(at float64, tilt laboratory.Degrees) float64 {
		return float64(laboratory.Lamp{Intensity: l.Intensity, Distance: laboratory.Metres(at), Tilt: tilt}.Falls())
	}
	r := float64(l.Distance)
	now, facing := falls(r, l.Tilt), falls(r, 0)
	of.add("Light on the surface", "", amount(now)+" lx")
	of.add("If it faced the lamp", "", amount(facing)+" lx")
	of.add("Twice as far away", "at this tilt", amount(falls(r+r, l.Tilt))+" lx")
	x, y := scaled(reach*r, across, ""), scaled(headroom*facing, up, "")
	curve := func(tilt laboratory.Degrees) [][2]float64 {
		// Nearer than where it starts the light is off the chart.
		from := math.Max(math.Sqrt(falls(1, tilt)/y.Most), x.Most/closest)
		return traced(from, x.Most, func(at float64) float64 { return falls(at, tilt) })
	}
	of.Chart = Chart{Title: "Light in lx, against distance in m", X: x, Y: y, Curves: []Curve{
		{Points: curve(0), Stroke: Dashed, Name: "facing the lamp", Named: [2]float64{near / 2 * r, falls(near/2*r, 0)}},
		{Points: curve(l.Tilt), Name: "solid: tilted " + d.read(KnobTilt), Named: [2]float64{far * r, falls(far*r, l.Tilt)}},
	}, Points: []Point{{At: [2]float64{r, facing}, Says: amount(facing)}, {At: [2]float64{r, now}, Says: amount(now), Own: true}}}
	if l.Tilt == 0 {
		// The two are the same.
		of.Chart.Points = of.Chart.Points[1:]
		of.Chart.Curves = of.Chart.Curves[:1]
		of.Chart.Curves[0].Stroke = Solid
	}
	of.Surface = SurfaceDrawing{
		Tilt: l.Tilt, Intensity: d.read(KnobIntensity), Distance: d.read(KnobDistance), Tilted: d.read(KnobTilt),
		Whole: "The angle is drawn true, the distance is not.", Brief: "Only the angle is drawn true.", Facing: "facing the lamp", Normal: "normal",
	}
	of.Told = Explained{
		Formulas: []string{"E = I cos θ / r²"},
		Letters:  "E light on the surface in lux (lx), I intensity in candela (cd), r distance, θ tilt from facing the lamp",
		Granted:  "A lamp that is small against its distance and as strong in every direction shown. No walls and nothing sent back.",
		Leaves:   "A point of light is no room: neither a real room nor any safe or proper level is told here.",
		Panel:    panel,
	}
}

// SizeDrawing is a display with one of its pixels and the angle it takes up, beside the smallest
// one that an ideal lens tells apart (FR-085).
type SizeDrawing struct {
	Across, Down                   int
	Diagonal, Wide, Broad          string // the diagonal; the pixels and the width across
	Tall, High                     string // those down
	Pixel, Away, Far, Angle        string // Far is Away with one word less
	Opening, Lens, Smallest, Scale string
}

// apart reads an angle in seconds of arc; one that many of them make is in degrees where small is
// false.
func apart(a laboratory.ArcSeconds, small bool) string {
	if small {
		return amount(float64(a)) + "″"
	}
	return angled(laboratory.Degrees(a / secondsIn))
}

const secondsIn = 3600 // of arc in a degree

func (d *Desk) sizePage(of *LaboratoryPage) {
	const (
		reach, closer = 2.5, 4 // of the distance: how far the chart goes and where its curve starts
		steps         = 5
		large         = secondsIn / 4 // from here on angles are told in degrees
	)
	p := laboratory.Panel{Across: int(d.in(KnobAcross)), Down: int(d.in(KnobDown)), Diagonal: laboratory.Inches(d.in(KnobDiagonal))}
	away, pitch := laboratory.Metres(d.in(KnobAway)), p.Pitch()
	inMillimetres := func(m laboratory.Metres) string { return amount(float64(m/laboratory.Millimetre)) + " mm" }
	one := laboratory.Seen(pitch, away)
	small := one < large
	least := laboratory.Apart(laboratory.Metres(d.in(KnobLens)), laboratory.Metres(d.in(KnobOpening)))
	of.add("Pixels to the inch", "", amount(p.PerInch()))
	of.add("From pixel to pixel", "", inMillimetres(pitch))
	of.add("Angle of one pixel", "at "+d.read(KnobAway), apart(one, small))
	of.add("Smallest angle", "an ideal lens tells apart", apart(least, true))
	of.Size = SizeDrawing{
		Across: p.Across, Down: p.Down, Diagonal: d.read(KnobDiagonal), Wide: d.read(KnobAcross) + " pixels", Broad: inMillimetres(pitch * laboratory.Metres(p.Across)),
		Tall: d.read(KnobDown) + " pixels", High: inMillimetres(pitch * laboratory.Metres(p.Down)), Pixel: "one pixel, " + inMillimetres(pitch), Away: d.read(KnobAway) + " away", Far: d.read(KnobAway),
		Angle: apart(one, small), Opening: "opening " + d.read(KnobOpening) + ", " + d.read(KnobLens), Lens: "ideal lens", Smallest: apart(least, true), Scale: "Not to scale",
	}
	mark, unit := "″", 1.
	if !small {
		mark, unit = "°", secondsIn
	}
	angle := func(mm float64) float64 {
		return float64(laboratory.Seen(pitch, laboratory.Metres(mm)*laboratory.Millimetre)) / unit
	}
	here := float64(away / laboratory.Millimetre)
	x := scaled(reach*here, steps, "")
	of.Chart = Chart{
		Title: "Angle of one pixel, by distance in mm", X: x, Y: scaled(angle(here/closer), steps, mark),
		Curves: []Curve{{Points: traced(here/closer, x.Most, angle)}}, Points: []Point{{At: [2]float64{here, angle(here)}, Says: apart(one, small), Own: true}},
	}
	of.Told = Explained{
		Formulas: []string{"ppi = √(w² + h²) / d", "s = 25.4 mm / ppi", "α = 2 arctan(s / 2D)", "sin β = 1.21967 λ / A"},
		Letters:  "w and h pixels across and down, d diagonal, s pitch, D distance, A opening, λ wavelength. A degree holds 3,600″.",
		Granted:  "Square pixels, a perfect round lens and points very far away.",
		Leaves:   "What an eye can see: a small angle does not tell that. Nor does it tell which display is better.",
	}
}
