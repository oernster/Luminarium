package application

import (
	"cmp"
	"math"
	"slices"
	"strconv"

	"remarkablepro-common/application/atlas"

	"luminarium/internal/domain/laboratory"
)

// Knob is one of the settings of the experiments.
type Knob int

const (
	KnobSeen Knob = iota // a wavelength that eyes see
	KnobAxis             // one anywhere on the axis
	KnobTemperature
	KnobLine // the wavelength read off the curve of a glowing body
	KnobAbove
	KnobBelow
	KnobComes
	KnobPrism // the wavelength read off the prism
	KnobIntensity
	KnobDistance
	KnobTilt
	KnobAcross
	KnobDown
	KnobDiagonal
	KnobAway
	KnobOpening
	KnobLens
	KnobSlit
	KnobApart // between the middles of two slits
	KnobSlitLight
	KnobTurn // of the second polariser
	KnobCore
	KnobCladding
	KnobOutside
	KnobGap
	KnobGapCoarse // the same gap, further at a tap
	KnobLength
	KnobLengthCoarse
	KnobGroup
	Knobs // how many there are
)

// Setting is a knob as a page shows it: its value with its unit between its arrows, its limits
// under them (FR-071, FR-072).
type Setting struct {
	atlas.Stepper
	Knob Knob
}

// knob is what is known of one. of is where its setting is kept; number how a setting reads
// without its unit; next the one a tap away, where the steps are not all alike; turned what else
// a tap changes; again says that another knob of the page turns the same setting.
type knob struct {
	label, unit string
	dial        laboratory.Dial
	of          func(at *LaboratoryAt) *int
	number      func(v int) string
	next        func(at LaboratoryAt, n int) int
	turned      func(at *LaboratoryAt)
	named       func(v int) string // the material of an index
	again       bool
}

// at is a knob's setting.
func (k knob) at(at LaboratoryAt) int { return *k.of(&at) }

// says is its value with its unit.
func (k knob) says(at LaboratoryAt) string {
	v := k.at(at)
	said := k.number(v) + k.unit
	if k.named != nil {
		said += k.named(v)
	}
	return said
}

// whole reads a setting counted in its unit; parts one counted in parts of it, so many to one.
func whole(v int) string { return five(float64(v)) }

func parts(many float64) func(int) string {
	return func(v int) string { return five(float64(v) / many) }
}

// toPlaces reads one counted in parts with so many places, so that its last step always shows.
func toPlaces(many float64, places int) func(int) string {
	return func(v int) string { return strconv.FormatFloat(float64(v)/many, 'f', places, 64) }
}

const hundredths = 100.0

func named(v int) string {
	switch v {
	case laboratory.IndexThousandths.Least:
		return ", air"
	case laboratory.Water:
		return ", water"
	}
	return ""
}

func nextIndex(of func(at *LaboratoryAt) *int) func(LaboratoryAt, int) int {
	return func(at LaboratoryAt, n int) int { return laboratory.NextIndex(*of(&at), n) }
}

func above(at *LaboratoryAt) *int { return &at.Border.From }
func below(at *LaboratoryAt) *int { return &at.Border.Beyond }

func gap(at *LaboratoryAt) *int  { return &at.LED.Gap }
func long(at *LaboratoryAt) *int { return &at.Modes.Length }

var knobs = [Knobs]knob{
	KnobSeen: {
		label: "Visible part", unit: " nm", dial: laboratory.SeenNanometres, number: whole, of: func(at *LaboratoryAt) *int { return &at.Photon.Seen },
		turned: func(at *LaboratoryAt) { at.Photon.Coarse = false },
	},
	KnobAxis: {
		label: "Whole axis", dial: laboratory.AxisQuarters, of: func(at *LaboratoryAt) *int { return &at.Photon.Axis },
		number: func(v int) string { return length(quarters(v)) }, next: nextQuarter, turned: func(at *LaboratoryAt) { at.Photon.Coarse = true },
	},
	KnobTemperature: {label: "Temperature", unit: " K", dial: laboratory.TemperatureKelvin, number: whole, of: func(at *LaboratoryAt) *int { return &at.Body.Temperature }},
	KnobLine:        {label: "Reading line", unit: " nm", dial: laboratory.LineNanometres, number: whole, of: func(at *LaboratoryAt) *int { return &at.Body.Line }},
	KnobAbove:       {label: "Index above", dial: laboratory.IndexThousandths, number: indexed, named: named, of: above, next: nextIndex(above)},
	KnobBelow:       {label: "Index below", dial: laboratory.IndexThousandths, number: indexed, named: named, of: below, next: nextIndex(below)},
	KnobComes:       {label: "Angle to the normal", unit: "°", dial: laboratory.ComesDegrees, number: whole, of: func(at *LaboratoryAt) *int { return &at.Border.Angle }},
	KnobPrism:       {label: "Wavelength", unit: " nm", dial: laboratory.PrismNanometres, number: whole, of: func(at *LaboratoryAt) *int { return &at.Border.Line }},
	KnobIntensity:   {label: "Intensity", unit: " cd", dial: laboratory.IntensityCandela, number: whole, of: func(at *LaboratoryAt) *int { return &at.Surface.Intensity }},
	KnobDistance:    {label: "Distance", unit: " m", dial: laboratory.DistanceHalves, number: parts(laboratory.DistanceHalves.Per), of: func(at *LaboratoryAt) *int { return &at.Surface.Distance }},
	KnobTilt:        {label: "Tilt", unit: "°", dial: laboratory.TiltDegrees, number: whole, of: func(at *LaboratoryAt) *int { return &at.Surface.Tilt }},
	KnobAcross:      {label: "Pixels across", dial: laboratory.AcrossPixels, number: whole, of: func(at *LaboratoryAt) *int { return &at.Size.Across }},
	KnobDown:        {label: "Pixels down", dial: laboratory.DownPixels, number: whole, of: func(at *LaboratoryAt) *int { return &at.Size.Down }},
	KnobDiagonal:    {label: "Diagonal", unit: " in", dial: laboratory.DiagonalTenths, number: parts(laboratory.DiagonalTenths.Per), of: func(at *LaboratoryAt) *int { return &at.Size.Diagonal }},
	KnobAway:        {label: "Distance", unit: " mm", dial: laboratory.AwayMillimetres, number: whole, of: func(at *LaboratoryAt) *int { return &at.Size.Away }},
	KnobOpening:     {label: "Opening", unit: " mm", dial: laboratory.OpeningMillimetres, number: whole, of: func(at *LaboratoryAt) *int { return &at.Size.Opening }},
	KnobLens:        {label: "Wavelength", unit: " nm", dial: laboratory.LensNanometres, number: whole, of: func(at *LaboratoryAt) *int { return &at.Size.Wavelength }},
	KnobSlit: {
		label: "Slit width", unit: " mm", dial: laboratory.SlitHundredths, number: toPlaces(hundredths, 2), of: func(at *LaboratoryAt) *int { return &at.Slits.Width },
		turned: func(at *LaboratoryAt) { at.Slits.Apart = laboratory.ApartFrom(at.Slits.Width).To(at.Slits.Apart) },
	},
	KnobApart:        {label: "Between middles", unit: " mm", dial: laboratory.ApartHundredths, number: toPlaces(hundredths, 2), of: func(at *LaboratoryAt) *int { return &at.Slits.Apart }},
	KnobSlitLight:    {label: "Wavelength", unit: " nm", dial: laboratory.SlitNanometres, number: whole, of: func(at *LaboratoryAt) *int { return &at.Slits.Wavelength }},
	KnobTurn:         {label: "Second polariser turned by", unit: "°", dial: laboratory.TurnDegrees, number: whole, of: func(at *LaboratoryAt) *int { return &at.Turned.Turn }},
	KnobCore:         {label: "Core", dial: laboratory.CoreThousandths, number: toPlaces(inThousandths, 3), of: func(at *LaboratoryAt) *int { return &at.Fibre.Core }},
	KnobCladding:     {label: "Cladding", dial: laboratory.CladdingThousandths, number: toPlaces(inThousandths, 3), of: func(at *LaboratoryAt) *int { return &at.Fibre.Cladding }},
	KnobOutside:      {label: "Outside", dial: laboratory.OutsideThousandths, number: toPlaces(inThousandths, 3), named: named, of: func(at *LaboratoryAt) *int { return &at.Fibre.Outside }},
	KnobGap:          {label: "Gap ±0.05 eV", unit: " eV", dial: laboratory.GapHundredths, number: toPlaces(hundredths, 2), of: gap},
	KnobGapCoarse:    {label: "Gap ±0.50 eV", unit: " eV", dial: laboratory.GapCoarse, number: toPlaces(hundredths, 2), of: gap, again: true},
	KnobLength:       {label: "Length ±1 mm", unit: " mm", dial: laboratory.LengthMillimetres, number: whole, of: long},
	KnobLengthCoarse: {label: "Length ±100 mm", unit: " mm", dial: laboratory.LengthCoarse, number: whole, of: long, again: true},
	KnobGroup:        {label: "Group index", dial: laboratory.GroupTenths, number: toPlaces(laboratory.GroupTenths.Per, 1), of: func(at *LaboratoryAt) *int { return &at.Modes.Group }},
}

// quarters is the wavelength at so many quarters of a power of ten.
func quarters(v int) laboratory.Metres {
	const ten = 10
	return laboratory.Metres(math.Pow(ten, laboratory.AxisQuarters.In(v)))
}

// nextQuarter is the stop of the whole axis after or before the wavelength that is worked with,
// which may lie between two of them.
func nextQuarter(at LaboratoryAt, n int) int {
	d := laboratory.AxisQuarters
	if at.Photon.Coarse {
		return d.Go(at.Photon.Axis, n)
	}
	now := math.Log10(float64(at.wavelength())) * d.Per
	if n > 0 {
		return d.To(int(math.Ceil(now)))
	}
	return d.To(int(math.Floor(now)))
}

// wavelength is that of the photon.
func (at LaboratoryAt) wavelength() laboratory.Metres {
	if at.Photon.Coarse {
		return quarters(at.Photon.Axis)
	}
	return laboratory.Metres(laboratory.SeenNanometres.In(at.Photon.Seen))
}

// dial is a knob's, that of the prism's wavelength within what the glass was measured over
// (FR-079) and that of two slits with none that overlap.
func (d *Desk) dial(k Knob) laboratory.Dial {
	if k == KnobPrism {
		return d.Glasses[d.page.Laboratory.Border.Glass].Offers(knobs[k].dial)
	}
	if k == KnobApart {
		return laboratory.ApartFrom(d.page.Laboratory.Slits.Width)
	}
	return knobs[k].dial
}

// setting is a knob as the page shows it. At a limit its lower line says so and the arrow past it
// does nothing (FR-072).
func (d *Desk) setting(k Knob) Setting {
	of, dial, at := knobs[k], d.dial(k), d.page.Laboratory
	v, said := of.at(at), of.says(at)
	least, most := of.number(dial.Least)+of.unit, of.number(dial.Most)+of.unit
	under := of.number(dial.Least) + " to " + most
	if of.unit == "" {
		under = least + " to " + most
	}
	s := Setting{Stepper: atlas.Stepper{Label: of.label, Value: said, Under: under, Less: v > dial.Least, More: v < dial.Most}, Knob: k}
	if k == KnobAxis && !at.Photon.Coarse {
		// It shows the wavelength worked with, wherever its own stop was left.
		s.Value, s.Less, s.More = length(at.wavelength()), true, true
	}
	if !s.Less {
		s.Under = least + " at least"
	}
	if !s.More {
		s.Under = most + " at most"
	}
	return s
}

// Change turns a knob by a tap: n is -1 or 1. It stops at the knob's limits (FR-072).
func (d *Desk) Change(k Knob, n int) {
	of, dial := knobs[k], d.dial(k)
	next := dial.Go(of.at(d.page.Laboratory), n)
	if of.next != nil {
		next = of.next(d.page.Laboratory, n)
	}
	d.Set(func(at *LaboratoryAt) {
		if *of.of(at) = next; of.turned != nil {
			of.turned(at)
		}
	})
}

// Reset gives the experiment showing its settings of the first start; the others keep theirs
// (FR-071).
func (d *Desk) Reset() {
	if again := ofLaboratories[d.page.Laboratory.View].again; again != nil {
		d.Set(again)
	}
}

// ChooseGlass takes another glass for the prism, by its place in the list; its wavelength is
// brought within what that glass was measured over (FR-079).
func (d *Desk) ChooseGlass(at int) {
	if at < 0 || at >= len(d.Glasses) || !d.Glasses[at].Shows() {
		return
	}
	offers := d.Glasses[at].Offers(laboratory.PrismNanometres)
	d.Set(func(of *LaboratoryAt) { of.Border.Glass, of.Border.Line = at, offers.To(of.Border.Line) })
}

// prisms are the places of the glasses that a prism is drawn of, in the order of how steeply light
// enters them.
func (d *Desk) prisms() (out []int) {
	for i, g := range d.Glasses {
		if g.Shows() {
			out = append(out, i)
		}
	}
	slices.SortFunc(out, func(a, b int) int { return cmp.Compare(d.Glasses[a].Enters, d.Glasses[b].Enters) })
	return out
}
