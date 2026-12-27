package laboratory

import "math"

// Body is an ideal black one, all of it at one temperature (FR-074).
type Body struct{ Temperature Kelvin }

// The ends of what is seen, as the app draws it everywhere.
const (
	ShortestSeen = 380 * Nanometre
	LongestSeen  = 780 * Nanometre
)

// peakAt is x = h c / (λ k T) where the curve is highest: the answer of x = 5 (1 - e^-x).
var peakAt = func() float64 {
	const power, rounds = 5, 100 // each round comes nearer by the factor 5 e^-x, about 0.03
	x := float64(power)
	for range rounds {
		x = power * -math.Expm1(-x)
	}
	return x
}()

// stefan is the constant of Stefan and Boltzmann: 2 π⁵ k⁴ / (15 h³ c²).
var stefan = 2 * math.Pow(math.Pi, 5) * math.Pow(boltzmann, 4) / (15 * math.Pow(planck, 3) * lightSpeed * lightSpeed)

// Peak is the wavelength at which the body gives off most.
func (b Body) Peak() Metres {
	return Metres(planck * lightSpeed / (boltzmann * peakAt * float64(b.Temperature)))
}

// Power is what a square metre gives off over all wavelengths.
func (b Body) Power() WattsPerSquare {
	return WattsPerSquare(stefan * math.Pow(float64(b.Temperature), 4))
}

// Radiance is the height of the curve at a wavelength. It is written with a falling exponential:
// the other way of writing it overflows where the true value is only very small (FR-075).
func (b Body) Radiance(at Metres) Radiance {
	m := float64(at)
	x := planck * lightSpeed / (m * boltzmann * float64(b.Temperature))
	return Radiance(2 * planck * lightSpeed * lightSpeed / math.Pow(m, 5) * math.Exp(-x) / -math.Expm1(-x))
}

// Between is the share of all its power that lies between two wavelengths, by Simpson's rule.
func (b Body) Between(shortest, longest Metres) float64 {
	const steps = 2000 // even; more change nothing in the first ten digits
	wide := (longest - shortest) / steps
	sum := b.Radiance(shortest) + b.Radiance(longest)
	for i := 1; i < steps; i++ {
		weight := Radiance(4)
		if i%2 == 0 {
			weight = 2
		}
		sum += weight * b.Radiance(shortest+wide*Metres(i))
	}
	return math.Pi * float64(wide) / 3 * float64(sum) / float64(b.Power())
}

// Visible is the share of its power that lies within what is seen.
func (b Body) Visible() float64 { return b.Between(ShortestSeen, LongestSeen) }
