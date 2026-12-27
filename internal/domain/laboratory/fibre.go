package laboratory

import "math"

// Passes is the share of polarised light that an ideal polariser lets through, its lines at an angle
// to the light's vibration: cos² θ (FR-093). Crossed, none does, however the machine holds it.
func Passes(at Degrees) float64 {
	const hair = 1e-15
	if share := math.Pow(math.Cos(at.radians()), 2); share > hair {
		return share
	}
	return 0
}

// PassesBoth is the share of light with no direction of its own that two of them let through: the
// first passes half of it, however it is turned.
func PassesBoth(at Degrees) float64 { return Passes(at) / 2 }

// Fibre is an optical fibre by the refractive indices of its core, its cladding and what is outside
// its end (FR-094).
type Fibre struct{ Core, Cladding, Outside float64 }

// Aperture is its numerical aperture: √(n₁² - n₂²). It is false where the core's index is not above
// the cladding's, so that no light is kept in (FR-095).
func (f Fibre) Aperture() (float64, bool) {
	if f.Core <= f.Cladding {
		return 0, false
	}
	return math.Sqrt(f.Core*f.Core - f.Cladding*f.Cladding), true
}

// Widest is the widest angle to its middle line at which light that comes in is kept in: its sine is
// the aperture over the index outside. A right angle is the most there is.
func (f Fibre) Widest() (Degrees, bool) {
	na, ok := f.Aperture()
	if !ok {
		return 0, false
	}
	return inDegrees(math.Asin(math.Min(na/f.Outside, 1))), true
}

// Wall is the border of the core with the cladding for light that came in at an angle to the middle
// line. Enters is the angle it goes on at inside.
func (f Fibre) Wall(comes Degrees) (wall Border, enters Degrees) {
	const right = half / 2
	enters, _ = Border{From: f.Outside, Beyond: f.Core, Angle: comes}.Bent()
	return Border{From: f.Core, Beyond: f.Cladding, Angle: right - enters}, enters
}
