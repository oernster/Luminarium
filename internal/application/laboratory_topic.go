package application

import (
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"luminarium/internal/domain/laboratory"
)

// ofLaboratory is what is said of a page of this subject: its name on a button and in a search, its
// title, its line of credits, the pages its buttons lead to and the settings it has. again gives
// those of the first start back; onward leads to a page of another subject.
type ofLaboratory struct {
	name, title, credit string
	also                []string
	beside              []LaboratoryView
	knobs               []Knob
	again               func(at *LaboratoryAt)
	onward              onward
}

// onward is a button's name with where it leads.
type onward struct {
	name string
	see  func(d *Desk)
}

// The credits of the pages (FR-003).
const (
	photonCredit  = "Constants: CODATA 2022, NIST. Bands: NASA, Imagine the Universe. Colours: K. L. Kelly, 1943."
	bodyCredit    = "Formulas: NBS Technical Note 910-8. Constants: CODATA 2022, NIST."
	borderCredit  = "Formulas: US Navy, NEETS Module 24, 1998; NBS Handbook 140."
	prismCredit   = "Glass: SCHOTT, refractiveindex.info, CC0. Formula: Southall, Mirrors, Prisms and Lenses, 1918."
	surfaceCredit = "Formula: NIST SP 250-37, Photometric Calibrations."
	sizeCredit    = "Geometry; an inch is 25.4 mm: NIST SP 811. Ideal lens: B. Crowell, Light and Matter, CC BY-SA."
	slitsCredit   = "Formulas: Wikipedia, CC BY-SA 4.0; B. Crowell, Light and Matter, CC BY-SA."
	turnedCredit  = "Formula: US National Bureau of Standards, Technical Note 910-3."
	fibreCredit   = "Formulas: US NBS, Handbook 140; US Navy, NEETS Module 24."
	ledCredit     = "Constants: CODATA 2022, NIST. Gaps: Wikipedia, CC BY-SA 4.0. Colours: K. L. Kelly, 1943."
	modesCredit   = "Constant: CODATA 2022, NIST. Group index: NBS Handbook 140. Words: Wikipedia, CC BY-SA 4.0."
)

// theSlitsAgain and theBorderAgain are Reset of two pages that share their settings.
func theSlitsAgain(at *LaboratoryAt)  { at.Slits = laboratory.FirstSlits }
func theBorderAgain(at *LaboratoryAt) { at.Border = laboratory.FirstBorder }

// ofLaboratories are all of them, the four of the matrix with what a search needs alone.
var ofLaboratories = [laboratoryViews]ofLaboratory{
	AllExperiments: {name: "Laboratory", title: "Laboratory", credit: drawnHere + " " + panel, also: []string{"experiments"}},
	OnePhoton: {
		name: "Photon", title: "One photon", credit: photonCredit, also: []string{"wavelength", "frequency", "energy of a photon", "electronvolt"},
		beside: []LaboratoryView{GlowingBody, Refraction}, knobs: []Knob{KnobSeen, KnobAxis},
		again: func(at *LaboratoryAt) { at.Photon = laboratory.FirstPhoton },
	},
	GlowingBody: {
		name: "Glowing body", title: "A glowing body", credit: bodyCredit, also: []string{"black body", "thermal radiation", "colour temperature"},
		beside: []LaboratoryView{OnePhoton, Refraction}, knobs: []Knob{KnobTemperature, KnobLine},
		again: func(at *LaboratoryAt) { at.Body = laboratory.FirstBody },
	},
	Refraction: {
		name: "Refraction", title: "Refraction", credit: borderCredit, also: []string{"border", "refractive index", "total reflection", "critical angle"},
		beside: []LaboratoryView{Refraction, ThePrism}, knobs: []Knob{KnobAbove, KnobBelow, KnobComes}, again: theBorderAgain,
	},
	ThePrism: {
		name: "Prism", title: "The prism", credit: prismCredit, also: []string{"dispersion", "glass", "rainbow"},
		beside: []LaboratoryView{Refraction, ThePrism}, knobs: []Knob{KnobPrism}, again: theBorderAgain,
	},
	Mixing:    {name: "Mixing light", title: "Mixing light", also: []string{"RGB", "red, green and blue", "additive mixing", "channels"}},
	TheMatrix: {name: "RGB matrix", title: "The matrix", also: []string{"LED matrix", "lamps", "glyphs"}},
	RowByRow:  {name: "Row by row", title: "Row by row", also: []string{"scanning", "duty", "matrix scan"}},
	RealBoard: {name: "Real board", title: "A real board", also: []string{"Galactic Unicorn", "Pimoroni", "driver"}},
	OnASurface: {
		name: "Light on a surface", title: "Light on a surface", credit: surfaceCredit, also: []string{"illuminance", "lux", "candela", "inverse square"},
		beside: []LaboratoryView{TheMatrix, DisplaySize}, knobs: []Knob{KnobIntensity, KnobDistance, KnobTilt},
		again: func(at *LaboratoryAt) { at.Surface = laboratory.FirstSurface },
	},
	DisplaySize: {
		name: "Size of a display", title: "The size of a display", credit: sizeCredit, also: []string{"pixels to the inch", "ppi", "pitch", "resolution"},
		beside: []LaboratoryView{OnASurface, OnePhoton}, knobs: []Knob{KnobAcross, KnobDown, KnobDiagonal, KnobAway, KnobOpening, KnobLens},
		again: func(at *LaboratoryAt) { at.Size = laboratory.FirstSize },
	},
	OneSlit: {
		name: "Slits", title: "One slit", credit: slitsCredit, also: []string{"diffraction", "single slit"},
		beside: []LaboratoryView{OneSlit, TwoSlits}, knobs: []Knob{KnobSlit, KnobSlitLight}, again: theSlitsAgain,
	},
	TwoSlits: {
		name: "Two slits", title: "Two slits", credit: slitsCredit, also: []string{"interference", "double slit", "Young's slits"},
		beside: []LaboratoryView{OneSlit, TwoSlits}, knobs: []Knob{KnobSlit, KnobApart, KnobSlitLight}, again: theSlitsAgain,
	},
	Polarisers: {
		name: "Polarisers", title: "Polarisers", credit: turnedCredit, also: []string{"polarisation", "Malus's law", "crossed polarisers"},
		knobs: []Knob{KnobTurn}, again: func(at *LaboratoryAt) { at.Turned = laboratory.FirstPolariser },
	},
	Fibre: {
		name: "Optical fibre", title: "Optical fibre", credit: fibreCredit, also: []string{"numerical aperture", "acceptance angle", "core and cladding"},
		knobs: []Knob{KnobCore, KnobCladding, KnobOutside}, again: func(at *LaboratoryAt) { at.Fibre = laboratory.FirstFibre },
	},
	LEDColour: {
		name: "Colour of an LED", title: "Colour of an LED", credit: ledCredit, also: []string{"band gap", "light-emitting diode", "semiconductor", "electronvolt"},
		beside: []LaboratoryView{OnePhoton}, knobs: []Knob{KnobGap, KnobGapCoarse}, again: func(at *LaboratoryAt) { at.LED = laboratory.FirstLED },
		onward: onward{"How an LED works", func(d *Desk) { d.SeeMechanism("led") }},
	},
	Modes: {
		name: "Resonator", title: "Modes of a resonator", credit: modesCredit, also: []string{"longitudinal modes", "optical cavity", "free spectral range", "group index"},
		knobs: []Knob{KnobLength, KnobLengthCoarse, KnobGroup}, again: func(at *LaboratoryAt) { at.Modes = laboratory.FirstResonator },
		onward: onward{Lasers.String(), func(d *Desk) { d.Show(Lasers) }},
	},
}

// String is what a button to the page says.
func (v LaboratoryView) String() string { return ofLaboratories[v].name }

// laboratoryTopic is the desk as this subject uses it. It answers for the pages of the matrix too
// where they have no word of their own.
type laboratoryTopic struct{ ofSubject }

func (t laboratoryTopic) here() ofLaboratory { return ofLaboratories[t.page.Laboratory.View] }

func (t laboratoryTopic) Heading() string { return t.here().title }
func (t laboratoryTopic) Basis() string   { return worked }
func (t laboratoryTopic) Credits() string { return or(t.here().credit, drawnHere+" "+panel) }

func (t laboratoryTopic) Mend(p *Page) { p.Laboratory = p.Laboratory.mended(t.Glasses) }

// Enter goes to the experiments; so does Lead, since that page leads to each of them.
func (t laboratoryTopic) Enter() { t.page.Laboratory.View = AllExperiments }
func (t laboratoryTopic) Lead()  { t.Enter() }

// Called tells an experiment from the same one with other settings by what the reader changed: the
// first two of them, since a list has a line for each.
func (t laboratoryTopic) Called() string {
	const most = 2
	at, first := t.page.Laboratory, t.page.Laboratory
	if t.here().again == nil {
		return t.here().title
	}
	t.here().again(&first)
	var changed []string
	for _, k := range t.here().knobs {
		if of := knobs[k]; !of.again && of.at(at) != of.at(first) && len(changed) < most {
			plain, _, _ := strings.Cut(of.says(at), ", ") // 1.333 for "1.333, water"
			changed = append(changed, plain)
		}
	}
	if len(changed) == 0 {
		return t.here().title
	}
	return t.here().title + ": " + strings.Join(changed, ", ")
}

// Entries are every page of the subject, those of the matrix too; one that is found shows its
// experiment as it was left.
func (t laboratoryTopic) Entries() (out []atlas.Findable[Page]) {
	for v := OnePhoton; v < laboratoryViews; v++ {
		of := ofLaboratories[v]
		out = append(out, atlas.Findable[Page]{Name: of.name, Under: Laboratory.String(), Also: of.also, Page: Page{Subject: Laboratory, Laboratory: LaboratoryAt{View: v}}})
	}
	return out
}

// How the sources of the formulas may be used.
const (
	ofTheBureau = "a work of the National Bureau of Standards, now NIST, not subject to copyright in the United States"
	ofTheNavy   = "approved for public release"
	ofCrowell   = "CC BY-SA"
	ofSouthall  = "published in the United States in 1918"
	figuresOnly = "figures only"
	byTheW3C    = "W3C Software License"
	byPimoroni  = "MIT"
	ofWikipedia = "CC BY-SA 4.0"
)

// atRevision is the address of an article of Wikipedia as it stood at a revision.
const atRevision = "https://en.wikipedia.org/w/index.php?oldid="

// laboratorySources are those of the formulas, the constants and the rules of every experiment
// (FR-004). Those of the glasses and the bands are with the data.
var laboratorySources = []cited.Source{
	{Name: "Constants: NIST, CODATA 2022 values", Licence: ofTheBureau, Address: "https://physics.nist.gov/cuu/Constants/Table/allascii.txt"},
	{Name: "Names of colours: K. L. Kelly, Color designations for lights, 1943, figure 1", Licence: ofTheBureau, Address: "https://nvlpubs.nist.gov/nistpubs/jres/31/jresv31n5p271_A1b.pdf"},
	{Name: "A glowing body: NBS Technical Note 910-8", Licence: ofTheBureau, Address: "https://nvlpubs.nist.gov/nistpubs/Legacy/TN/nbstechnicalnote910-8.pdf"},
	{Name: "Refraction and the optical fibre: US Navy, NEETS Module 24, Introduction to Fiber Optics, 1998", Licence: ofTheNavy, Address: "https://ia600608.us.archive.org/35/items/NEETSModules/NEETS%20Module%2024%20-%20Introduction%20to%20Fiber%20Optics.pdf"},
	{Name: "The critical angle and the optical fibre: NBS Handbook 140, Optical Waveguide Communications Glossary", Licence: ofTheBureau, Address: "https://nvlpubs.nist.gov/nistpubs/Legacy/hb/nbshandbook140.pdf"},
	{Name: "The prism: J. P. C. Southall, Mirrors, Prisms and Lenses, 1918", Licence: ofSouthall, Address: "https://archive.org/details/mirrorsprismslen00sout"},
	{Name: "Red, green and blue: W3C, CSS Color Module Level 4, sample code", Licence: byTheW3C, Address: "https://www.w3.org/TR/css-color-4/#color-conversion-code"},
	{Name: "The real board: Pimoroni, the driver of its Galactic Unicorn", Licence: byPimoroni, Address: "https://github.com/pimoroni/pimoroni-pico/tree/main/libraries/galactic_unicorn"},
	{Name: "Light on a surface: NIST SP 250-37, Photometric Calibrations", Licence: ofTheBureau, Address: "https://nvlpubs.nist.gov/nistpubs/Legacy/SP/nistspecialpublication250-37.pdf"},
	{Name: "The inch: NIST SP 811", Licence: ofTheBureau, Address: "https://www.nist.gov/pml/special-publication-811/nist-guide-si-appendix-b-conversion-factors/nist-guide-si-appendix-b9"},
	{Name: "The ideal lens: B. Crowell, Light and Matter", Licence: ofCrowell, Address: "https://www.lightandmatter.com/"},
	{Name: "One slit: " + cited.FromWiki + "Diffraction", Licence: ofWikipedia, Address: atRevision + "1388589684"},
	{Name: "Two slits: " + cited.FromWiki + "Double-slit experiment", Licence: ofWikipedia, Address: atRevision + "1393604763"},
	{Name: "Polarisers: NBS Technical Note 910-3", Licence: ofTheBureau, Address: "https://nvlpubs.nist.gov/nistpubs/Legacy/TN/nbstechnicalnote910-3.pdf"},
	{Name: "The photon of an LED: " + cited.FromWiki + "Light-emitting diode", Licence: ofWikipedia, Address: atRevision + "1393398829"},
	{Name: "Direct and indirect gaps: " + cited.FromWiki + "Direct and indirect band gaps", Licence: ofWikipedia, Address: atRevision + "1321770910"},
	{Name: "The gap of silicon: " + cited.FromWiki + "Band gap", Licence: ofWikipedia, Address: atRevision + "1392651299"},
	{Name: "The gap of gallium nitride: " + cited.FromWiki + "Gallium nitride", Licence: ofWikipedia, Address: atRevision + "1393165106"},
	{Name: "The gap of gallium phosphide: " + cited.FromWiki + "Gallium phosphide", Licence: ofWikipedia, Address: atRevision + "1302582287"},
	{Name: "The gap of gallium arsenide: " + cited.FromWiki + "Gallium arsenide", Licence: ofWikipedia, Address: atRevision + "1392066399"},
	{Name: "The modes of a resonator: " + cited.FromWiki + "Longitudinal mode", Licence: ofWikipedia, Address: atRevision + "1188400375"},
	{Name: "Waves between two ends: " + cited.FromWiki + "Optical cavity", Licence: ofWikipedia, Address: atRevision + "1388513544"},
	{Name: "The group index in a resonator: " + cited.FromWiki + "Free spectral range", Licence: ofWikipedia, Address: atRevision + "1311458060"},
}

const behindTheLaboratory = "Every result is worked out on the tablet from the settings, by formulas and constants that stand in these sources. A result has five digits at most. The drawings are Luminarium's own."

func (t laboratoryTopic) Behind() (heading string, words []string) {
	var of []cited.Words
	for _, s := range laboratorySources {
		of = append(of, cited.Words{From: s})
	}
	for _, b := range t.Spectrum.Borders[:1] { // the axis is drawn by the first of them
		of = append(of, cited.Words{From: cited.Source{Name: "The bands: " + b.Name, Licence: figuresOnly, Address: b.Address}})
	}
	for _, g := range t.Glasses {
		if g.Shows() {
			of = append(of, cited.Words{From: cited.Source{Name: "Glass " + g.Name + ": " + g.Source + ", from refractiveindex.info", Licence: "CC0", Address: g.Address}})
		}
	}
	return Laboratory.String(), append([]string{behindTheLaboratory, panel}, credits.Sources(of)...)
}
