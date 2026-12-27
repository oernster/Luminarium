package laboratory

import "math"

// Slits are one slit or two equal ones in a wall, with light of one wavelength that comes to them in
// step (FR-092). Width is that of a slit, Apart how far their middles are from each other, 0 for one
// slit alone.
type Slits struct{ Width, Apart, Wavelength Metres }

// Share is the light on a far screen at an angle against that straight ahead, which is 1:
// (sin β / β)², with β = π a sin θ / λ, times cos² δ with δ = π d sin θ / λ for two of them.
func (s Slits) Share(at Degrees) float64 {
	of := math.Pi * math.Sin(at.radians()) / float64(s.Wavelength)
	share := 1.0
	if beta := of * float64(s.Width); beta != 0 {
		share = math.Pow(math.Sin(beta)/beta, 2)
	}
	return share * math.Pow(math.Cos(of*float64(s.Apart)), 2)
}

// aside is the angle whose sine is a wavelength over a length.
func (s Slits) aside(over Metres) Degrees {
	return inDegrees(math.Asin(math.Min(float64(s.Wavelength/over), 1)))
}

// SlitDark is where the light of one slit alone first goes out.
func (s Slits) SlitDark() Degrees { return s.aside(s.Width) }

// Dark is the first dark place: that of two slits lies nearer than that of one.
func (s Slits) Dark() Degrees {
	const half = 2
	if s.Apart > 0 {
		return s.aside(half * s.Apart)
	}
	return s.SlitDark()
}

// Between is how far the first bright line of two slits is from straight ahead.
func (s Slits) Between() Degrees { return s.aside(s.Apart) }

// besideAt is β at the first bright line beside the middle one of a single slit: where tan β = β.
const besideAt = 4.493409457909064

// Beside is that line: where it stands and how bright it is.
func (s Slits) Beside() (at Degrees, share float64) {
	at = s.aside(s.Width * math.Pi / besideAt)
	return at, math.Pow(math.Sin(besideAt)/besideAt, 2)
}

// Far is the length that the screen has to be much beyond: a² / λ.
func (s Slits) Far() Metres { return s.Width * s.Width / s.Wavelength }

// Orders are the angles that a grating with so many lines to the millimetre sends a wavelength to
// when light comes to it straight on: sin θ = m λ / d for m = 1, 2 and on, as many as there are.
func Orders(lines int, wavelength Metres) (out []Degrees) {
	apart := Millimetre / Metres(lines)
	for m := 1; ; m++ {
		s := float64(Metres(m) * wavelength / apart)
		if s >= 1 {
			return out
		}
		out = append(out, inDegrees(math.Asin(s)))
	}
}
