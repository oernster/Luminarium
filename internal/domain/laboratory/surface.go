package laboratory

import "math"

// Lamp is a point of light over a surface: how strong it is, how far off and how far the surface is
// tilted from facing it (FR-084).
type Lamp struct {
	Intensity Candela
	Distance  Metres
	Tilt      Degrees
}

// Falls is the light on the surface: I cos θ / r². Edge on it is exactly none.
func (l Lamp) Falls() Lux {
	const edgeOn = 90
	if l.Tilt == edgeOn {
		return 0
	}
	return Lux(float64(l.Intensity) * math.Cos(l.Tilt.radians()) / float64(l.Distance*l.Distance))
}

// Panel is a display with square pixels by how many it has each way and its diagonal (FR-085).
type Panel struct {
	Across, Down int
	Diagonal     Inches
}

// Inch is one in metres.
const Inch Metres = 0.0254

// PerInch is how many pixels go to an inch; Pitch how far it is from one to the next.
func (p Panel) PerInch() float64 {
	return math.Hypot(float64(p.Across), float64(p.Down)) / float64(p.Diagonal)
}

func (p Panel) Pitch() Metres { return Inch / Metres(p.PerInch()) }

const secondsOfArc = 3600 // in a degree

// Seen is the angle something takes up from a distance: 2 arctan(s / (2 D)).
func Seen(size, distance Metres) ArcSeconds {
	return ArcSeconds(inDegrees(2*math.Atan(float64(size/2/distance))) * secondsOfArc)
}

// firstDark is where the light of a round opening first falls to nothing: the first zero of the
// Bessel function J₁ over π. It is known as 1.22.
const firstDark = 1.2196698912665045

// Apart is the smallest angle a perfect round lens tells apart: sin θ = 1.21967 λ / A.
func Apart(wavelength, opening Metres) ArcSeconds {
	return ArcSeconds(inDegrees(math.Asin(firstDark*float64(wavelength/opening))) * secondsOfArc)
}
