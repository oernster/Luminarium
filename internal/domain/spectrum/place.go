package spectrum

import (
	"math"

	"luminarium/internal/domain/laboratory"
)

// Place is a wavelength that a reader may go to, in femtometres: every one of the axis is a whole
// number of them.
type Place int64

const (
	femtometre laboratory.Metres = 1e-15
	// FirstPlace is where the axis opens: 550 nm (FR-034).
	FirstPlace Place = 550e6

	shortestPlace Place = 1e3
	longestPlace  Place = 1e18
	ten                 = 10
	// StepDigits is how many digits the places that a step goes to have.
	StepDigits = 2
)

// Metres is the wavelength; Holds says that it is on the axis.
func (p Place) Metres() laboratory.Metres { return laboratory.Metres(p) * femtometre }
func (p Place) Holds() bool               { return p >= shortestPlace && p <= longestPlace }

// on is p or the end of the axis that it has passed.
func (p Place) on() Place { return min(max(p, shortestPlace), longestPlace) }

// unit is what the last of so many digits of a place counts.
func (p Place) unit(digits int) Place {
	u := Place(1)
	for most := Place(math.Pow10(digits)); p/u >= most; {
		u *= ten
	}
	return u
}

// PlaceNear is the place of so many digits that is nearest to a wavelength on the axis.
func PlaceNear(at laboratory.Metres, digits int) Place {
	p := Place(math.Round(float64(min(max(at, Shortest), Longest) / femtometre)))
	u := p.unit(digits)
	return ((p + u/2) / u * u).on()
}

// Step is the next place of two digits, to the longer waves for 1 and to the shorter for -1. It
// stays at an end of the axis.
func (p Place) Step(way int) Place {
	if way > 0 {
		u := p.unit(StepDigits)
		return (p/u*u + u).on()
	}
	u := (p - 1).unit(StepDigits)
	return ((p - 1) / u * u).on()
}

// Of is a wavelength as the axis is marked: in metres, in hertz or in electronvolts.
func (m Marked) Of(at laboratory.Metres) float64 {
	switch p := (laboratory.Photon{Wavelength: at}); m {
	case Frequency:
		return float64(p.Frequency())
	case Energy:
		return float64(p.InElectronVolts())
	}
	return float64(at)
}

// Unit is what that is in.
func (m Marked) Unit() string { return [Marks]string{"m", "Hz", "eV"}[m] }

// Tick is a power of ten on an axis. Large is one of each thousandfold.
type Tick struct {
	At    laboratory.Metres
	Value float64
	Large bool
}

// Ticks are those of an axis marked so, from the smallest number to the largest (FR-031).
func (a Axis) Ticks(in Marked) (out []Tick) {
	const hair, every = 1e-9, 3
	from, to := in.Of(a.From), in.Of(a.To)
	if from > to {
		from, to = to, from
	}
	for i := int(math.Ceil(math.Log10(from) - hair)); float64(i) <= math.Log10(to)+hair; i++ {
		v := math.Pow10(i)
		at := laboratory.Metres(v)
		if in != Wavelength {
			at = laboratory.Metres(in.Of(1) / v) // both fall as the wave grows longer
		}
		out = append(out, Tick{At: at, Value: v, Large: i%every == 0})
	}
	return out
}

// Around is the axis in whole powers of ten that holds every end these sources give a band.
func Around(of []Called) Axis {
	const hair = 1e-9
	low, high := math.Inf(1), math.Inf(-1)
	for _, c := range of {
		for _, end := range []laboratory.Metres{c.Axis.From, c.Axis.To} {
			if end > 0 {
				low, high = min(low, math.Log10(float64(end))), max(high, math.Log10(float64(end)))
			}
		}
	}
	return Axis{laboratory.Metres(math.Pow10(int(math.Floor(low + hair)))), laboratory.Metres(math.Pow10(int(math.Ceil(high - hair))))}
}

// Differ is the stretch in which these sources begin a band and that in which they end it; one
// has no length where they agree or fewer than two of them give that end (FR-033).
func Differ(of []Called) (begin, end Axis) {
	for _, c := range of {
		begin, end = begin.with(c.Axis.From), end.with(c.Axis.To)
	}
	return begin, end
}

// with is a stretch made long enough to hold a place; 0 is none.
func (a Axis) with(at laboratory.Metres) Axis {
	switch {
	case at == 0:
		return a
	case a == Axis{}:
		return Axis{at, at}
	}
	return Axis{min(a.From, at), max(a.To, at)}
}
