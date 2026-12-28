package application

import (
	"fmt"
	"math"
	"strconv"

	"remarkablepro-common/domain/figures"

	"luminarium/internal/domain/laboratory"
)

// A result has so many digits (NFR-DIGITS-001). It is rounded once from held of them, so that a
// half is a half however the machine holds it.
const (
	shown = 5
	held  = 12
)

func rounded(v float64) figures.Decimal { return figures.Near(v, held).Round(shown) }

// five is a result as a plain number with no nought at its end.
func five(v float64) string { return figures.Plain(rounded(v).Float(), shown).String() }

// power is a result as a number times a power of ten.
func power(v float64) string {
	of := rounded(v)
	ten := of.Power()
	return five(of.Shift(-ten).Float()) + " × 10" + figures.Raise(strconv.Itoa(ten))
}

// amount is a result in whichever of the two ways reads best. One that is very small has its power
// of ten and is never 0 (FR-075).
func amount(v float64) string {
	const small, large = 1e-3, 1e5
	if v != 0 && (math.Abs(v) < small || math.Abs(v) >= large) {
		return power(v)
	}
	return five(v)
}

// indexed is a refractive index in thousandths, with two places but for water's.
func indexed(v int) string {
	const many, tenth = 1000, 10
	if v%tenth != 0 {
		return fmt.Sprintf("%.3f", float64(v)/many)
	}
	return fmt.Sprintf("%.2f", float64(v)/many)
}

// angled is an angle in degrees.
func angled(d laboratory.Degrees) string { return amount(float64(d)) + "°" }

// length is a wavelength in the unit that leaves the fewest digits before its point.
func length(m laboratory.Metres) string {
	return inUnits(float64(m), []unit{{1e3, "km"}, {1, "m"}, {1e-3, "mm"}, {1e-6, "µm"}, {1e-9, "nm"}, {1e-12, "pm"}})
}

// unit is one of a quantity: how much of it one is and what it is called.
type unit struct {
	of   float64
	name string
}

// inUnit is the largest of some units, the largest first, that v has one of; the last where it has
// none.
func inUnit(v float64, units []unit) unit {
	const hair = 1e-9 // a wavelength in metres is not always held to the digit
	i := 0
	for i < len(units)-1 && v < units[i].of*(1-hair) {
		i++
	}
	return units[i]
}

// inUnits is v in that unit.
func inUnits(v float64, units []unit) string {
	in := inUnit(v, units)
	return five(v/in.of) + " " + in.name
}

// watts is a power of a square metre in the unit that suits it.
func watts(w laboratory.WattsPerSquare) string {
	const kilo, mega = 1e3, 1e6
	switch {
	case w >= mega:
		return five(float64(w/mega)) + " MW"
	case w >= kilo:
		return five(float64(w/kilo)) + " kW"
	}
	return five(float64(w)) + " W"
}

// Mark is a place on a scale with what stands there.
type Mark struct {
	At   float64
	Says string
}

// Scale is one side of a chart: from Least, nothing on most of them, to Most.
type Scale struct {
	Least, Most float64
	Marks       []Mark
}

// Part is where v lies on it, from 0 at its start to 1.
func (s Scale) Part(v float64) float64 { return (v - s.Least) / (s.Most - s.Least) }

// scaled is a scale that reaches v at least in at most so many even steps, each a round number.
func scaled(v float64, steps int, unit string) Scale {
	const ten, hair = 10, 1e-9
	size := math.Pow(ten, math.Floor(math.Log10(v/float64(steps))))
	step := size
	for _, round := range []float64{1, 2, 2.5, 5, ten} {
		if step = size * round; step*float64(steps) >= v*(1-hair) {
			break
		}
	}
	var s Scale
	for i := 0; ; i++ {
		s.Most = step * float64(i)
		s.Marks = append(s.Marks, Mark{s.Most, five(s.Most) + unit})
		if s.Most >= v*(1-hair) {
			return s
		}
	}
}

// Stroke is how a curve is drawn, so that none is told by its colour.
type Stroke int

const (
	Solid Stroke = iota
	Dashed
	Dotted
	Faint // dashed in grey: what is only there to compare with
)

// Curve is a line on a chart. What it is called stands near one of its places.
type Curve struct {
	Points [][2]float64
	Stroke Stroke
	Name   string
	Named  [2]float64
}

// Point is a place on a chart with what is read there. A reading is the reader's own.
type Point struct {
	At   [2]float64
	Says string
	Own  bool
}

// Chart is one drawn from the settings.
type Chart struct {
	Title, Across string // Across is under it, empty where the title says it
	X, Y          Scale
	Curves        []Curve
	Points        []Point
}

// traced are the points of a curve between two places, the closer together the nearer to nothing,
// where such a curve bends most.
func traced(from, to float64, of func(float64) float64) (out [][2]float64) {
	const many = 200
	for i := range many + 1 {
		x := from * math.Pow(to/from, float64(i)/many)
		out = append(out, [2]float64{x, of(x)})
	}
	return out
}
