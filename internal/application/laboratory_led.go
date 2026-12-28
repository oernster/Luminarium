package application

import (
	"strconv"

	"remarkablepro-common/domain/text"

	"luminarium/internal/domain/laboratory"
	"luminarium/internal/domain/spectrum"
)

// LEDDrawing is the two bands of a semiconductor with the gap between them, drawn to the scale of 0
// to Most electronvolts, with the photon that crosses it on an axis of wavelengths (FR-096). Hue is
// the name of the light, nil where eyes see none.
type LEDDrawing struct {
	Gap, Most float64
	At        laboratory.Metres
	Hue       *spectrum.Hue
	Hues      []spectrum.Hue

	GapSays, Says string
	Sees          string // what the eye sees of it
	Axis          spectrum.Axis
	Parts         []PhotonBand
	Figures       []Mark // in metres, the first and the last at the ends of the axis
	Materials     []Material
}

// Material is a real one with its band gap in electronvolts as its source prints it.
type Material struct{ Name, Gap, Kind, Gives string }

// What a part of the spectrum is called.
const (
	ultraviolet = "ultraviolet"
	infrared    = "infrared"
)

// ledAxis holds the light of every gap that can be set.
var ledAxis = spectrum.Axis{From: 200 * laboratory.Nanometre, To: 2500 * laboratory.Nanometre}

// ledFigures are the nanometres that the axis is marked at.
var ledFigures = []int{200, 380, 500, 780, 1000, 1500, 2500}

// materials are they as Wikipedia has them, the gap in electronvolts.
var materials = []struct {
	name, gap string
	direct    bool
}{{"Gallium nitride", "3.4", true}, {"Gallium phosphide", "2.24", false}, {"Gallium arsenide", "1.424", true}, {"Silicon", "1.14", false}}

// partOf is the part of the spectrum a wavelength lies in; hue is its name, nil for none.
func partOf(at laboratory.Metres, hue *spectrum.Hue) string {
	switch {
	case hue != nil:
		return visible
	case at < spectrum.Seen.From:
		return ultraviolet
	}
	return infrared
}

// gapped is the drawing of a gap without its words.
func (d *Desk) gapped(gap, most float64) LEDDrawing {
	at := laboratory.AcrossGap(laboratory.ElectronVolts(gap)).Wavelength
	return LEDDrawing{Gap: gap, Most: most, At: at, Hue: d.Spectrum.Hue(at), Hues: d.Spectrum.Hues}
}

// material is one with the light that goes with its gap, to the nanometre.
func (d *Desk) material(name, printed string, direct bool) Material {
	gap, _ := strconv.ParseFloat(printed, 64) // a test reads every one
	at, kind := laboratory.AcrossGap(laboratory.ElectronVolts(gap)).Wavelength, "indirect"
	if direct {
		kind = "direct"
	}
	hue := d.Spectrum.Hue(at)
	light := partOf(at, hue)
	if hue != nil {
		light = hue.Name
	}
	return Material{name, printed, kind, whole(int(inNanometres(at)+.5)) + " nm, " + light}
}

func (d *Desk) ledPage(of *LaboratoryPage) {
	led := d.gapped(d.in(KnobGap), laboratory.GapHundredths.In(laboratory.GapHundredths.Most))
	part, name := partOf(led.At, led.Hue), "none"
	led.GapSays, led.Says = d.read(KnobGap), five(inNanometres(led.At))+" nm"
	led.Sees = text.Capital(part) + ": the eye sees no colour."
	if led.Hue != nil {
		name = led.Hue.Name
		led.Sees = "The eye sees " + name + "."
	}
	led.Axis = ledAxis
	led.Parts = []PhotonBand{{ultraviolet, spectrum.Axis{From: ledAxis.From, To: spectrum.Seen.From}}, {visible, spectrum.Seen}, {infrared, spectrum.Axis{From: spectrum.Seen.To, To: ledAxis.To}}}
	for _, nm := range ledFigures {
		led.Figures = append(led.Figures, Mark{float64(laboratory.Metres(nm) * laboratory.Nanometre), whole(nm)})
	}
	for _, m := range materials {
		led.Materials = append(led.Materials, d.material(m.name, m.gap, m.direct))
	}
	of.LED = led
	of.add("Wavelength", "", led.Says)
	of.add("Frequency", "", power(float64(laboratory.Photon{Wavelength: led.At}.Frequency()))+" Hz")
	of.add("Part of the spectrum", "", part)
	of.add("Name of the colour", "", name)
	of.Remark = "A gap alone does not make a material shine: with an indirect gap, as in silicon, light comes far more slowly."
	of.Told = Explained{
		Formulas: []string{"λ = h c / E"},
		Letters:  "λ wavelength, h Planck constant, c speed of light, E band gap. 1,239.84 divided by the gap in eV gives nm.",
		Granted:  "A direct gap. All of its energy goes to one photon.",
		Leaves:   "A real LED lies a little off this wavelength, gives a band of them and shifts with the heat.",
		Panel:    panel,
	}
}
