package application

import (
	"math"

	"remarkablepro-common/domain/figures"

	"luminarium/internal/domain/laboratory"
)

// ResonatorDrawing is a few waves that fit between two ends, then the modes on a scale of frequency
// (FR-097). Long is the length in words; Scale counts in the unit that Across names; Modes lie on it
// from its start.
type ResonatorDrawing struct {
	Long, Apart   string
	Halves        []int // how many half waves each of the waves has
	Scale         Scale
	Across, Brief string // under the scale; Brief leaves out that each line is a mode
	Modes         []float64
	Waves         []FittedWave
}

// FittedWave is a wave of a known length with how many of the spacings its frequency holds.
type FittedWave struct{ Name, Long, Frequency, Spacings string }

// hertz is a frequency from megahertz to terahertz; seconds a time of nanoseconds or less.
func hertz(f laboratory.Hertz) string { return inUnits(float64(f), hertzUnits) }

func seconds(t laboratory.Seconds) string {
	return inUnits(float64(t), []unit{{1e-9, "ns"}, {1e-12, "ps"}})
}

var hertzUnits = []unit{{1e12, "THz"}, {1e9, "GHz"}, {1e6, "MHz"}}

// spanned is the least of 1, 2 and 5 times a power of ten that holds so many of v.
func spanned(v float64, many int) float64 {
	const ten, hair = 10, 1e-9
	for size := math.Pow(ten, math.Floor(math.Log10(v*float64(many)))); ; size *= ten {
		for _, round := range []float64{1, 2, 5} {
			if most := size * round; most >= v*float64(many)*(1-hair) {
				return most
			}
		}
	}
}

// counted is how many spacings a wave holds: as many digits as any result where there are many, else
// three.
func counted(v float64) string {
	const many, few = 100, 3
	if v >= many {
		return five(v)
	}
	return figures.Plain(figures.Near(v, held).Round(few).Float(), few).String()
}

func (d *Desk) resonatorPage(of *LaboratoryPage) {
	const (
		spacings, steps = 5, 5 // the scale holds so many of the first; it is marked in so many steps
		hair            = 1e-9
	)
	r := laboratory.Resonator{Length: laboratory.Metres(d.in(KnobLength)), Group: d.in(KnobGroup)}
	apart := float64(r.Spacing())
	most := spanned(apart, spacings)
	in := inUnit(most, hertzUnits)
	drawn := ResonatorDrawing{Long: d.read(KnobLength), Apart: hertz(r.Spacing()), Halves: []int{4, 5, 6}, Scale: Scale{Most: most / in.of}}
	for i := range steps + 1 {
		at := drawn.Scale.Most * float64(i) / steps
		drawn.Scale.Marks = append(drawn.Scale.Marks, Mark{at, five(at)})
	}
	for i := range int(most/apart*(1+hair)) + 1 {
		drawn.Modes = append(drawn.Modes, float64(i)*apart/in.of)
	}
	drawn.Brief = in.name + " above one of the modes"
	drawn.Across = drawn.Brief + "; each line is a mode"
	of.Remark = "The same rule holds for a maser and a laser. Microwaves are so long that few of them fit; of light a great many do."
	for _, w := range []struct {
		name, long string
		at         laboratory.Metres
	}{{"Green light", "500 nm", 500 * laboratory.Nanometre}, {"Microwaves", "1 cm", 10 * laboratory.Millimetre}} {
		p := laboratory.Photon{Wavelength: w.at}
		if r.Spacings(p) < 1 {
			of.Remark = "The same rule holds for a maser and a laser. Below one spacing a wave is too long for the box."
		}
		drawn.Waves = append(drawn.Waves, FittedWave{w.name, w.long, hertz(p.Frequency()), counted(r.Spacings(p))})
	}
	of.Resonator = drawn
	of.add("Mode to mode", "", drawn.Apart)
	of.add("Once there and back", "", seconds(r.ThereAndBack()))
	of.Told = Explained{
		Formulas: []string{"Δf = c / (2 n L)", "n = N − λ dN/dλ"},
		Letters:  "Δf from one mode to the next, c speed of light, L length, n group index (1 in empty space), N refractive index, λ wavelength.",
		Granted:  "Two flat ideal ends, one material between them and one line of travel.",
		Leaves:   "Whether anything lases; on purpose, how to build one.",
	}
}
