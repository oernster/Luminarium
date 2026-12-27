package application

import (
	"fmt"
	"math"

	"luminarium/internal/domain/laboratory"
	"luminarium/internal/domain/spectrum"
)

// PhotonBand is a part of the axis under its name.
type PhotonBand struct {
	Name string
	Axis spectrum.Axis
}

// PhotonDrawing is the place of a photon on the axis (FR-073). Seen says that its wavelength is one
// that eyes see. Larger is how many times as wide the visible part is drawn beneath; Note says so
// and Brief says it with fewer words.
type PhotonDrawing struct {
	Bands       []PhotonBand // from the shortest waves on, the visible one with no name
	Hues        []spectrum.Hue
	At          laboratory.Metres
	Says        string
	Seen        bool
	Larger      int
	Note, Brief string
	Others      []OtherPhoton
}

// OtherPhoton is one to hold the reader's against.
type OtherPhoton struct{ Wavelength, Band, Frequency, Energy string }

const visibleLarger = 40

// photonBands are the bands as the first of the sources sets their borders. The visible part has
// those it has everywhere in the app, which its neighbours give way to.
func (d *Desk) photonBands() (out []PhotonBand) {
	for _, b := range d.Spectrum.Borders[0].Of {
		at := b.Axis
		if at.From == 0 {
			at.From = spectrum.Shortest
		}
		if at.To == 0 {
			at.To = spectrum.Longest
		}
		name := d.Spectrum.One(b.Band).Name
		switch {
		case b.Band == visible:
			at, name = spectrum.Seen, ""
		case at.To > spectrum.Seen.From && at.From < spectrum.Seen.From:
			at.To = spectrum.Seen.From
		case at.From < spectrum.Seen.To && at.To > spectrum.Seen.To:
			at.From = spectrum.Seen.To
		}
		out = append([]PhotonBand{{name, at}}, out...) // the source starts from the longest
	}
	return out
}

const visible = "visible"

// others are the photons in the table: of an X-ray, a microwave and a radio wave.
func (d *Desk) others(bands []PhotonBand) (out []OtherPhoton) {
	for _, at := range []laboratory.Metres{10e-12, laboratory.Millimetre, spectrum.Longest} {
		p, name := laboratory.Photon{Wavelength: at}, ""
		for _, b := range bands {
			if at >= b.Axis.From {
				name = b.Name
			}
		}
		out = append(out, OtherPhoton{length(at), name, power(float64(p.Frequency())) + " Hz", power(float64(p.InElectronVolts())) + " eV"})
	}
	return out
}

func (d *Desk) photonPage(of *LaboratoryPage) {
	const lit, unlit = "from %d to %d nm", "nobody sees it"
	at := d.page.Laboratory.wavelength()
	p, bands := laboratory.Photon{Wavelength: at}, d.photonBands()
	colour, note := "none", unlit
	hue := d.Spectrum.Hue(at)
	if hue != nil {
		colour, note = hue.Name, fmt.Sprintf(lit, hue.From, hue.To)
	}
	of.add("Frequency", "", power(float64(p.Frequency()))+" Hz")
	of.add("Energy of one photon", "", power(float64(p.Energy()))+" J")
	of.add("The same energy", "in electronvolts", amount(float64(p.InElectronVolts()))+" eV")
	of.add("Name of the colour", note, colour)
	drawn := fmt.Sprintf("The visible part, drawn %d times as wide. ", visibleLarger)
	of.Photon = PhotonDrawing{
		Bands: bands, Hues: d.Spectrum.Hues, At: at, Says: length(at), Seen: hue != nil, Larger: visibleLarger, Others: d.others(bands),
		Note: drawn + "These are not the colours of the light.", Brief: drawn + "Not the colours of the light.",
	}
	of.Told = Explained{
		Formulas: []string{"f = c / λ", "E = h f = h c / λ"},
		Letters:  "λ wavelength, f frequency, c speed of light, E energy, h Planck constant. An electronvolt is 1.6022 × 10⁻¹⁹ J.",
		Granted:  "Empty space. In glass or water the wave is shorter; the frequency and the energy stay as they are.",
		Leaves:   "How many photons there are, how bright they look, what makes them and what detects them.",
		Panel:    panel,
	}
}

func (p *LaboratoryPage) add(label, note, value string) {
	p.Rows = append(p.Rows, row(label, note, value))
}

// BodyDrawing is what lies under the curve of a glowing body where eyes see it: a part for each
// name of a colour. Peak is where the curve is highest.
type BodyDrawing struct {
	Parts      []BodyPart
	From, To   float64 // the visible part, in nanometres
	Names      string
	Peak, Line Point
}

// BodyPart is one under its colour of the panel.
type BodyPart struct {
	Colour string
	Points [][2]float64
}

// each is the height of the curve for a nanometre of wavelength, in units of so many watts.
func each(b laboratory.Body, nm, unit float64) float64 {
	at := laboratory.Metres(nm) * laboratory.Nanometre
	return float64(b.Radiance(at)) * float64(laboratory.Nanometre) / unit
}

func inNanometres(m laboratory.Metres) float64 { return float64(m / laboratory.Nanometre) }

// glowing is the curve of a body up to a wavelength, named at its peak.
func glowing(b laboratory.Body, reach, unit float64) Curve {
	const early = 8 // so many times before its peak the curve is still flat on the ground
	peak, height := inNanometres(b.Peak()), func(nm float64) float64 { return each(b, nm, unit) }
	return Curve{Points: traced(min(peak, reach)/early, reach, height), Name: whole(int(b.Temperature)) + " K", Named: [2]float64{peak, height(peak)}}
}

func (d *Desk) underTheCurve(b laboratory.Body, unit float64) BodyDrawing {
	of := BodyDrawing{From: inNanometres(spectrum.Seen.From), To: inNanometres(spectrum.Seen.To)}
	of.Names = "visible, " + five(of.From) + " to " + five(of.To) + " nm"
	for _, h := range d.Spectrum.Hues {
		of.Parts = append(of.Parts, BodyPart{h.Colour, traced(float64(h.From), float64(h.To), func(nm float64) float64 { return each(b, nm, unit) })})
	}
	return of
}

// cooler is a body that glows at a part of another's temperature, to the nearest ten kelvin.
func cooler(b laboratory.Body, part float64) laboratory.Body {
	const ten = 10
	return laboratory.Body{Temperature: laboratory.Kelvin(ten * math.Round(part*float64(b.Temperature)/ten))}
}

func (d *Desk) bodyPage(of *LaboratoryPage) {
	const (
		reach, headroom    = 4, 1.2 // of the peak's wavelength and of its height
		across, up         = 5, 6   // steps of the scales at most
		many, kilo         = 5e4, 1e3
		less, least, named = 5. / 6, 2. / 3, 1.81 // of the temperature; of the peak's wavelength
		percent            = 100
	)
	b := laboratory.Body{Temperature: laboratory.Kelvin(d.in(KnobTemperature))}
	line := inNanometres(laboratory.Metres(d.in(KnobLine)))
	peak, unit, said := inNanometres(b.Peak()), 1., "Watts"
	if each(b, peak, 1)*headroom >= many {
		unit, said = kilo, "Kilowatts"
	}
	x, y := scaled(math.Max(reach*peak, line), across, ""), scaled(each(b, peak, unit)*headroom, up, "")
	hot := glowing(b, x.Most, unit)
	hot.Named = [2]float64{named * peak, each(b, named*peak, unit)}
	some, few := glowing(cooler(b, less), x.Most, unit), glowing(cooler(b, least), x.Most, unit)
	some.Stroke, few.Stroke = Dashed, Dotted
	of.Chart = Chart{Title: said + " for each square metre, steradian and nanometre of wavelength", Across: "Wavelength in nm", X: x, Y: y, Curves: []Curve{hot, some, few}}
	of.Body = d.underTheCurve(b, unit)
	of.Body.Peak = Point{At: [2]float64{peak, each(b, peak, unit)}, Says: "peak at " + five(peak) + " nm"}
	of.Body.Line = Point{At: [2]float64{line, each(b, line, unit)}, Says: amount(each(b, line, unit)), Own: true}
	of.add("The curve peaks", "", "at "+five(peak)+" nm")
	of.add("Power given off", "by a square metre", watts(b.Power()))
	of.add("Of that, visible", five(of.Body.From)+" to "+five(of.Body.To)+" nm", amount(b.Visible()*percent)+"%")
	of.add("At "+d.read(KnobLine), "W for each m², sr and nm", amount(each(b, line, 1)))
	of.Told = Explained{
		Formulas: []string{"B = (2 h c² / λ⁵) · e⁻ˣ / (1 − e⁻ˣ)", "x = h c / (λ k T)", "λₘ = b / T", "M = σ T⁴"},
		Letters:  "B what is charted, λ wavelength, T temperature, λₘ wavelength of the peak, M power of a square metre, h Planck constant, c speed of light; k, b and σ the constants of Boltzmann, Wien and Stefan-Boltzmann",
		Granted:  "An ideal black surface in empty space, all of it at one temperature.",
		Leaves:   "A glowing body is no lamp: this tells neither lumens nor the temperature of a lamp that is not a black body.",
		Panel:    panel,
	}
}
